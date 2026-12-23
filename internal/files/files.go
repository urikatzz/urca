// Package files lets the owner look at the files of a project, without changing them.
package files

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"urca/internal/git"
)

const (
	mostText    = 512 << 10
	mostMatches = 200
	// mostVisited limits a search in a folder without git, which can be huge.
	mostVisited = 50_000
	// sniffed is how much of a file git also checks to tell text from other data.
	sniffed = 8000
)

// ErrNotText means that the file cannot be shown.
var ErrNotText = errors.New("this file is not text, so it cannot be shown here")

// ErrNotFile means that the path is a folder or something special.
var ErrNotFile = errors.New("this is not an ordinary file")

// Entry is a file or folder.
type Entry struct {
	Name string `json:"name"`
	// Path is relative to the project.
	Path   string `json:"path"`
	Folder bool   `json:"folder"`
	// Ignored is true when git leaves it out.
	Ignored bool `json:"ignored"`
}

// Text is the content of a file.
type Text struct {
	Content string `json:"content"`
	// Cut is true when the file is longer than Content.
	Cut bool `json:"cut"`
}

// Reader implements the explorer. An os.Root keeps every path, and every link
// in it, inside the project.
type Reader struct{}

// List returns what is in a folder, folders first.
func (Reader) List(ctx context.Context, project, folder string) ([]Entry, error) {
	root, err := os.OpenRoot(project)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	opened, err := root.Open(cleanPath(folder))
	if err != nil {
		return nil, err
	}
	defer opened.Close()
	children, err := opened.ReadDir(-1)
	if err != nil {
		return nil, err
	}
	entries := []Entry{}
	for _, c := range children {
		if c.Name() == ".git" {
			continue
		}
		e := Entry{Name: c.Name(), Path: path.Join(folder, c.Name()), Folder: c.IsDir()}
		if c.Type()&fs.ModeSymlink != 0 {
			info, err := root.Stat(e.Path)
			e.Folder = err == nil && info.IsDir()
		}
		entries = append(entries, e)
	}
	markIgnored(ctx, project, entries)
	slices.SortFunc(entries, func(a, b Entry) int {
		if a.Folder != b.Folder {
			if a.Folder {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return entries, nil
}

// markIgnored only affects how entries look, so a failure, such as a project
// without git, is not reported.
func markIgnored(ctx context.Context, project string, entries []Entry) {
	if len(entries) == 0 {
		return
	}
	var names strings.Builder
	for _, e := range entries {
		names.WriteString(e.Path + "\x00")
	}
	out, _ := git.Output(ctx, project, names.String(), "check-ignore", "-z", "--stdin")
	ignored := map[string]bool{}
	for name := range strings.SplitSeq(out, "\x00") {
		ignored[name] = true
	}
	for i := range entries {
		entries[i].Ignored = ignored[entries[i].Path]
	}
}

// Read returns the text of a file, up to a limit.
func (Reader) Read(project, file string) (Text, error) {
	root, err := os.OpenRoot(project)
	if err != nil {
		return Text{}, err
	}
	defer root.Close()
	name := cleanPath(file)
	// Checked before opening, because opening a pipe waits for its other end.
	info, err := root.Stat(name)
	if err != nil {
		return Text{}, err
	}
	if !info.Mode().IsRegular() {
		return Text{}, ErrNotFile
	}
	f, err := root.Open(name)
	if err != nil {
		return Text{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, mostText+1))
	if err != nil {
		return Text{}, err
	}
	if bytes.IndexByte(data[:min(len(data), sniffed)], 0) >= 0 {
		return Text{}, ErrNotText
	}
	cut := len(data) > mostText
	if cut {
		data = data[:mostText]
	}
	return Text{Content: strings.ToValidUTF8(string(data), "\uFFFD"), Cut: cut}, nil
}

// Search finds files with the query in their path. Files that git ignores are left out.
func (Reader) Search(ctx context.Context, project, query string) ([]Entry, error) {
	query = strings.ToLower(strings.TrimSpace(query))
	found := []Entry{}
	if query == "" {
		return found, nil
	}
	all, err := allFiles(ctx, project)
	if err != nil {
		return nil, err
	}
	for _, p := range all {
		if p != "" && strings.Contains(strings.ToLower(p), query) {
			found = append(found, Entry{Name: path.Base(p), Path: p})
		}
	}
	// A match in the name itself is most likely the one that is meant.
	rank := func(e Entry) int {
		if strings.Contains(strings.ToLower(e.Name), query) {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(found, func(a, b Entry) int { return rank(a) - rank(b) })
	return found[:min(len(found), mostMatches)], nil
}

func allFiles(ctx context.Context, project string) ([]string, error) {
	out, err := git.Output(ctx, project, "", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--deduplicate")
	if err == nil {
		return strings.Split(out, "\x00"), nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var all []string
	visited := 0
	err = filepath.WalkDir(project, func(p string, d fs.DirEntry, err error) error {
		if visited++; visited > mostVisited {
			return fs.SkipAll
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return nil // One unreadable folder does not stop the search.
		}
		if d.IsDir() {
			if d.Name() == "node_modules" || d.Name() == ".git" {
				return fs.SkipDir
			}
			return nil
		}
		relative, err := filepath.Rel(project, p)
		all = append(all, relative)
		return err
	})
	return all, err
}

func cleanPath(p string) string { return filepath.Clean(filepath.FromSlash(p)) }
