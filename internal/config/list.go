package config

import (
	"log"
	"sync"
)

// ProjectList is the live project list in the config file. It reads the file
// each time, so a change made by a urca command shows up without a restart.
type ProjectList struct {
	path string
	mu   sync.Mutex
	// last is used when somebody has left a mistake in the file.
	last Config
}

// NewProjectList returns the list stored in the config file at path.
func NewProjectList(path string, current Config) *ProjectList {
	return &ProjectList{path: path, last: current}
}

// All returns the projects.
func (l *ProjectList) All() []Project {
	l.mu.Lock()
	defer l.mu.Unlock()
	c, err := Load(l.path)
	if err != nil {
		log.Printf("using the previous project list: %v", err)
		c = l.last
	}
	l.last = c
	return c.ExpandProjects()
}

// Add stores a folder. It reports false if it was there already.
func (l *ProjectList) Add(folder string) (added bool, err error) {
	err = l.change(func(c *Config) error {
		added, err = c.AddProject(folder)
		return err
	})
	return added, err
}

// Remove takes a folder off the list. The folder itself is not touched.
func (l *ProjectList) Remove(folder string) error {
	return l.change(func(c *Config) error { return c.RemoveProject(folder) })
}

func (l *ProjectList) change(edit func(*Config) error) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	c, err := Load(l.path) // Never write over a file that could not be read.
	if err != nil {
		return err
	}
	if err := edit(&c); err != nil {
		return err
	}
	return Save(l.path, c)
}
