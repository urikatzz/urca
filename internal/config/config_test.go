package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExpandProjects(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"a", "b", ".hidden"} {
		if err := os.Mkdir(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "file"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	c := Config{Projects: []string{root + "/*", filepath.Join(root, "a"), filepath.Join(root, "missing")}}
	names := map[string]int{}
	for _, p := range c.ExpandProjects() {
		names[p.Name]++
	}
	if len(names) != 2 || names["a"] != 1 || names["b"] != 1 {
		t.Fatalf("unexpected projects: %v", names)
	}
}

func TestTokenIsPrivateAndStable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "urca", "key")
	first, err := LoadOrCreateToken(path)
	if err != nil {
		t.Fatal(err)
	}
	second, err := LoadOrCreateToken(path)
	if err != nil || first != second {
		t.Fatalf("token changed: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v, error %v", info.Mode(), err)
	}
}
