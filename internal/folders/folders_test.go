package folders

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestBrowse(t *testing.T) {
	top, _ := filepath.EvalSymlinks(t.TempDir())
	root := filepath.Join(top, "home")
	for _, d := range []string{"home/game/.git", "home/notes", "home/.secret", "home-other"} {
		if err := os.MkdirAll(filepath.Join(top, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(top, "home-other"), filepath.Join(root, "way-out")); err != nil {
		t.Fatal(err)
	}
	b, err := NewBrowser(root)
	if err != nil {
		t.Fatal(err)
	}
	l, err := b.List("")
	if err != nil || l.Parent != "" || len(l.Folders) != 2 || !l.Folders[0].Git || l.Folders[1].Git {
		t.Fatalf("%+v %v", l, err)
	}
	if l, err = b.List(filepath.Join(root, "game")); err != nil || l.Parent != root {
		t.Fatalf("%+v %v", l, err)
	}
	for _, out := range []string{top, "/", filepath.Join(top, "home-other"), filepath.Join(root, "way-out"), root + "/../home-other"} {
		if _, err := b.List(out); !errors.Is(err, ErrOutside) {
			t.Errorf("%s: %v", out, err)
		}
	}
	made, err := b.Create(root, " new game ")
	if err != nil || made != filepath.Join(root, "new game") {
		t.Fatalf("%q %v", made, err)
	}
	for _, bad := range []string{"", "..", ".x", "a/b"} {
		if _, err := b.Create(root, bad); !errors.Is(err, ErrName) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	if _, err := b.Create(top, "x"); !errors.Is(err, ErrOutside) {
		t.Errorf("created outside: %v", err)
	}
}
