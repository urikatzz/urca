// Package recent remembers when a session was last started in each project, also
// after that session is gone.
package recent

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"urca/internal/session"
)

// File keeps the times in one private JSON file. Only urca serve writes it.
type File struct {
	path string
	mu   sync.Mutex
}

// NewFile returns the store at path. The file is created when it is first needed.
func NewFile(path string) *File { return &File{path: path} }

// LastRuns returns the time of the last start by project folder.
func (f *File) LastRuns() (map[string]time.Time, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.load()
}

// Started notes that a session was started in a project.
func (f *File) Started(project string, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	runs, err := f.load() // Never write over a file that could not be read.
	if err != nil {
		return err
	}
	runs[project] = at
	data, err := json.MarshalIndent(runs, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return err
	}
	// Rename so that a crash never leaves half a file.
	tmp := f.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, f.path)
}

func (f *File) load() (map[string]time.Time, error) {
	runs := map[string]time.Time{}
	data, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return runs, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &runs); err != nil {
		return nil, fmt.Errorf("%s: %w", f.path, err)
	}
	if runs == nil { // The file says null.
		runs = map[string]time.Time{}
	}
	return runs, nil
}

var _ session.Runs = (*File)(nil)
