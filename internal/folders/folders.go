// Package folders lets the owner look through the home folder to pick projects.
package folders

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ErrOutside means that the path is not inside the folder that may be browsed.
var ErrOutside = errors.New("only folders inside your home folder can be used here")

// ErrName means that a new folder cannot have this name.
var ErrName = errors.New("a folder name cannot be empty, start with a dot or contain a slash")

// Folder is one entry of a listing.
type Folder struct {
	Name string `json:"name"`
	Path string `json:"path"`
	// Git is true for the top folder of a repository.
	Git bool `json:"git"`
}

// Listing is the content of one folder.
type Listing struct {
	Path string `json:"path"`
	// Root is the top folder that may be browsed.
	Root string `json:"root"`
	// Parent is empty at the top.
	Parent  string   `json:"parent"`
	Folders []Folder `json:"folders"`
}

// Browser shows the folders below root.
type Browser struct{ root string }

// NewBrowser returns a Browser limited to root.
func NewBrowser(root string) (*Browser, error) {
	real, err := filepath.EvalSymlinks(root)
	return &Browser{root: real}, err
}

// Resolve returns the real path of a folder below root. Links are followed
// first, so that they cannot lead outside.
func (b *Browser) Resolve(path string) (string, error) {
	if path == "" {
		return b.root, nil
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	if real != b.root && !strings.HasPrefix(real, b.root+string(filepath.Separator)) {
		return "", ErrOutside
	}
	return real, nil
}

// List returns the visible folders in path. An empty path means the root.
func (b *Browser) List(path string) (Listing, error) {
	real, err := b.Resolve(path)
	if err != nil {
		return Listing{}, err
	}
	entries, err := os.ReadDir(real)
	if err != nil {
		return Listing{}, err
	}
	l := Listing{Path: real, Root: b.root, Folders: []Folder{}}
	if real != b.root {
		l.Parent = filepath.Dir(real)
	}
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		child := filepath.Join(real, e.Name())
		_, err := os.Stat(filepath.Join(child, ".git"))
		l.Folders = append(l.Folders, Folder{Name: e.Name(), Path: child, Git: err == nil})
	}
	slices.SortFunc(l.Folders, func(a, b Folder) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return l, nil
}

// Create makes a new folder in parent and returns its path.
func (b *Browser) Create(parent, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.HasPrefix(name, ".") || strings.ContainsAny(name, "/\r\n\x00") {
		return "", ErrName
	}
	real, err := b.Resolve(parent)
	if err != nil {
		return "", err
	}
	path := filepath.Join(real, name)
	return path, os.Mkdir(path, 0o755)
}
