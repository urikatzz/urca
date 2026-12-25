// Package config loads the owner's local settings. Nothing here leaves the Mac.
package config

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"urca/internal/harness"
)

// Config is the content of ~/.config/urca/config.json.
type Config struct {
	// Owner is the Tailscale login allowed to connect through PublicOrigin.
	Owner        string `json:"owner"`
	PublicOrigin string `json:"publicOrigin"`
	// Projects are folders. An entry ending in "/*" stands for each folder inside it.
	Projects  []string          `json:"projects"`
	Harnesses []harness.Harness `json:"harnesses"`
}

// Project is a folder in which sessions may be started.
type Project struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// Paths locates Urca's private files, all outside any repository.
type Paths struct {
	Config, Token, Context, Jobs, Schedules, Runs, State string
}

// DefaultPaths returns the per-user file locations.
func DefaultPaths() (Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, err
	}
	conf := filepath.Join(home, ".config", "urca")
	state := filepath.Join(home, ".local", "state", "urca")
	return Paths{
		Config:    filepath.Join(conf, "config.json"),
		Token:     filepath.Join(conf, "key"),
		Context:   filepath.Join(conf, "context"),
		Jobs:      filepath.Join(state, "jobs"),
		Schedules: filepath.Join(state, "schedules.json"),
		Runs:      filepath.Join(state, "runs.json"),
		State:     state,
	}, nil
}

// Load reads the config. A missing file gives an empty config.
func Load(path string) (Config, error) {
	var c Config
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	c.PublicOrigin = strings.TrimSuffix(c.PublicOrigin, "/")
	return c, nil
}

// Save writes the config so that only the owner can read it.
func Save(path string, c Config) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return writePrivate(path, append(data, '\n'))
}

// LoadOrCreateToken returns the access key, creating it on first use.
func LoadOrCreateToken(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err == nil {
		if token := strings.TrimSpace(string(data)); len(token) >= 32 {
			return token, nil
		}
		return "", fmt.Errorf("%s does not hold a valid key; delete it to create a new one", path)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	return token, writePrivate(path, []byte(token+"\n"))
}

func writePrivate(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	// Rename so that a running server never reads half a file.
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// ExpandProjects resolves the configured entries, most recently changed first.
func (c Config) ExpandProjects() []Project {
	type dated struct {
		Project
		changed int64
	}
	var found []dated
	seen := map[string]bool{}
	add := func(path string) {
		info, err := os.Stat(path)
		if err != nil || !info.IsDir() || seen[path] {
			return
		}
		seen[path] = true
		found = append(found, dated{Project{filepath.Base(path), path}, info.ModTime().UnixNano()})
	}
	for _, entry := range c.Projects {
		entry = expandHome(entry)
		parent, isParent := strings.CutSuffix(entry, "/*")
		if !isParent {
			add(filepath.Clean(entry))
			continue
		}
		children, _ := os.ReadDir(parent) // A folder that is gone simply has no projects.
		for _, child := range children {
			if !strings.HasPrefix(child.Name(), ".") {
				add(filepath.Join(parent, child.Name()))
			}
		}
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].changed > found[j].changed })
	projects := make([]Project, len(found))
	for i, f := range found {
		projects[i] = f.Project
	}
	return projects
}

func expandHome(path string) string {
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, rest)
		}
	}
	return path
}
