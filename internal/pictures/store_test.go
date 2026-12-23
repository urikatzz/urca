package pictures

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var png = "\x89PNG\r\n\x1a\n" + strings.Repeat("x", 2000)

func TestSaveAndPath(t *testing.T) {
	s := NewStore(filepath.Join(t.TempDir(), "new"))
	name, err := s.Save(strings.NewReader(png))
	if err != nil || !strings.HasSuffix(name, ".png") {
		t.Fatal(name, err)
	}
	path, err := s.Path(name)
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != png {
		t.Errorf("%d bytes", len(data))
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
		t.Error(info.Mode())
	}
}

func TestSaveRefusesOtherFiles(t *testing.T) {
	s := NewStore(t.TempDir())
	for _, content := range []string{"", "#!/bin/sh\n", "<svg xmlns='http://www.w3.org/2000/svg'/>"} {
		if _, err := s.Save(strings.NewReader(content)); !errors.Is(err, ErrUnsupported) {
			t.Errorf("%q: %v", content, err)
		}
	}
}

func TestPathStaysInTheFolder(t *testing.T) {
	s := NewStore(t.TempDir())
	for _, name := range []string{"", "../x.png", "/etc/hosts", "picture-A.png", "picture-A/../b.png", "picture-A.png\n/x"} {
		if path, err := s.Path(name); !errors.Is(err, ErrNotFound) {
			t.Errorf("%q: %q", name, path)
		}
	}
}

func TestOldPicturesGo(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	old, _ := s.Save(strings.NewReader(png))
	other := filepath.Join(dir, "mine.txt")
	if err := os.WriteFile(other, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{other, filepath.Join(dir, old)} {
		if err := os.Chtimes(path, time.Time{}, time.Now().Add(-keepFor-time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	recent, _ := s.Save(strings.NewReader(png))
	if _, err := s.Path(old); err == nil {
		t.Error("the old picture is still there")
	}
	if _, err := s.Path(recent); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Error("removed a file that is not a picture")
	}
}
