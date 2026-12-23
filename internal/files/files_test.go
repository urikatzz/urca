package files

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"urca/internal/git"
)

func write(t *testing.T, project, name, content string) {
	t.Helper()
	file := filepath.Join(project, name)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func names(entries []Entry) string {
	var all []string
	for _, e := range entries {
		name := e.Path
		if e.Folder {
			name += "/"
		}
		if e.Ignored {
			name += "(ignored)"
		}
		all = append(all, name)
	}
	return strings.Join(all, " ")
}

func TestExplorer(t *testing.T) {
	project := t.TempDir()
	write(t, project, "b.txt", "text")
	write(t, project, "Sub/deep.txt", "deep")
	write(t, project, "bin/deep.txt", "built")
	write(t, project, ".gitignore", "bin\n")
	var r Reader
	search := func() string {
		found, err := r.Search(t.Context(), project, "DEEP")
		if err != nil {
			t.Fatal(err)
		}
		return names(found)
	}
	if got := search(); got != "Sub/deep.txt bin/deep.txt" {
		t.Errorf("without git: %q", got)
	}
	if _, err := git.Run(t.Context(), project, "init", "-q"); err != nil {
		t.Fatal(err)
	}
	if got := search(); got != "Sub/deep.txt" {
		t.Errorf("with git: %q", got)
	}
	top, err := r.List(t.Context(), project, "")
	if got := names(top); err != nil || got != "bin/(ignored) Sub/ .gitignore b.txt" {
		t.Errorf("%q %v", got, err)
	}
	sub, err := r.List(t.Context(), project, "Sub")
	if got := names(sub); err != nil || got != "Sub/deep.txt" {
		t.Errorf("%q %v", got, err)
	}
}

func TestReadStaysInTheProject(t *testing.T) {
	outside, project := t.TempDir(), t.TempDir()
	write(t, outside, "secret", "secret")
	write(t, project, "a", "text")
	write(t, project, "data", "a\x00b")
	write(t, project, "long", strings.Repeat("x", mostText+1))
	if err := os.Symlink(filepath.Join(outside, "secret"), filepath.Join(project, "link")); err != nil {
		t.Fatal(err)
	}
	var r Reader
	if text, err := r.Read(project, "a"); err != nil || text.Content != "text" || text.Cut {
		t.Errorf("%+v %v", text, err)
	}
	if text, err := r.Read(project, "long"); err != nil || len(text.Content) != mostText || !text.Cut {
		t.Errorf("long: %v %v", text.Cut, err)
	}
	if _, err := r.Read(project, "data"); !errors.Is(err, ErrNotText) {
		t.Error(err)
	}
	if _, err := r.Read(project, "."); !errors.Is(err, ErrNotFile) {
		t.Error(err)
	}
	for _, path := range []string{"link", "../" + filepath.Base(outside) + "/secret", filepath.Join(outside, "secret")} {
		if text, err := r.Read(project, path); err == nil {
			t.Errorf("%s gave %q", path, text.Content)
		}
	}
}
