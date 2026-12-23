package config

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// AddProject adds a folder to the list. It reports false if it was there already.
func (c *Config) AddProject(folder string) (bool, error) {
	path, err := absolute(folder)
	if err != nil {
		return false, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	if !info.IsDir() {
		return false, fmt.Errorf("%s is not a folder", path)
	}
	if slices.ContainsFunc(c.ExpandProjects(), func(p Project) bool { return p.Path == path }) {
		return false, nil
	}
	c.Projects = append(c.Projects, path)
	return true, nil
}

// RemoveProject takes a folder off the list. The folder itself is not touched.
func (c *Config) RemoveProject(folder string) error {
	path, err := absolute(folder)
	if err != nil {
		return err
	}
	kept := slices.DeleteFunc(slices.Clone(c.Projects), func(entry string) bool {
		return filepath.Clean(expandHome(entry)) == path
	})
	if len(kept) == len(c.Projects) {
		return fmt.Errorf("%s is not in the project list", path)
	}
	c.Projects = kept
	return nil
}

func absolute(folder string) (string, error) { return filepath.Abs(expandHome(folder)) }
