package background

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"urca/internal/harness"
	"urca/internal/session"
)

const (
	instructionsFile = "instructions.md"
	briefFile        = "brief.md"
	filesFolder      = "files"
)

// Store keeps each project's background in a folder of its own. The owner may also
// change the files there by hand.
type Store struct {
	folder string
}

// NewStore returns a Store. Folders are created when they are first needed.
func NewStore(folder string) Store { return Store{folder} }

var unsafe = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

// folderOf is readable for the owner, and different for projects of the same name.
// Its characters mean nothing special in the agents' permission rules.
func (s Store) folderOf(project string) string {
	sum := sha256.Sum256([]byte(project))
	return filepath.Join(s.folder, unsafe.ReplaceAllString(filepath.Base(project), "-")+"-"+hex.EncodeToString(sum[:4]))
}

// Read returns a project's background, which is empty until the owner adds some.
func (s Store) Read(project string) (Background, error) {
	b := Background{Files: []File{}}
	folder := s.folderOf(project)
	text, err := os.ReadFile(filepath.Join(folder, instructionsFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return b, err
	}
	b.Instructions = strings.TrimSpace(string(text))
	entries, err := os.ReadDir(filepath.Join(folder, filesFolder))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return b, err
	}
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() || checkName(e.Name()) != nil {
			continue
		}
		b.Files = append(b.Files, File{Name: e.Name(), Size: info.Size()})
	}
	return b, nil
}

// Write replaces the instructions.
func (s Store) Write(project, instructions string) error {
	instructions = strings.TrimSpace(instructions)
	if err := checkInstructions(instructions); err != nil {
		return err
	}
	path := filepath.Join(s.folderOf(project), instructionsFile)
	if instructions == "" {
		return withoutMissing(os.Remove(path))
	}
	return save(path, strings.NewReader(instructions+"\n"))
}

// AddFile saves a reference file. It replaces one with the same name.
func (s Store) AddFile(project, name string, content io.Reader) error {
	if err := checkName(name); err != nil {
		return err
	}
	return save(filepath.Join(s.folderOf(project), filesFolder, name), content)
}

// RemoveFile deletes a reference file.
func (s Store) RemoveFile(project, name string) error {
	if err := checkName(name); err != nil {
		return err
	}
	return withoutMissing(os.Remove(filepath.Join(s.folderOf(project), filesFolder, name)))
}

// Brief returns what an agent that starts now is told.
func (s Store) Brief(project string) (harness.Brief, error) {
	b, err := s.Read(project)
	if err != nil {
		return harness.Brief{}, err
	}
	folder := s.folderOf(project)
	brief := harness.Brief{
		Text:   b.brief(filepath.Join(folder, filesFolder)),
		File:   filepath.Join(folder, briefFile), // Some CLIs can only be given a file.
		Folder: filepath.Join(folder, filesFolder),
	}
	if brief.Text == "" {
		return harness.Brief{}, nil
	}
	// A CLI may refuse to start with a folder that does not exist.
	if err := os.MkdirAll(brief.Folder, 0o700); err != nil {
		return harness.Brief{}, err
	}
	return brief, save(brief.File, strings.NewReader(brief.Text+"\n"))
}

// save goes through a second file, so that nobody sees half of the content.
func save(path string, content io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".new-*") // Only the owner can read it.
	if err != nil {
		return err
	}
	_, err = io.Copy(tmp, content)
	if err = errors.Join(err, tmp.Close()); err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
	}
	return err
}

func withoutMissing(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

var _ session.Briefs = Store{}
