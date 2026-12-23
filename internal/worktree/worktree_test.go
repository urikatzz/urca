package worktree

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"urca/internal/git"
	"urca/internal/session"
)

func run(t *testing.T, folder string, args ...string) string {
	t.Helper()
	out, err := git.Run(t.Context(), folder, append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func write(t *testing.T, folder, name string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(folder, name), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func isRefusal(err error) bool {
	var r session.Refusal
	return errors.As(err, &r)
}

// setup returns a project with one commit, reached through a symlink.
func setup(t *testing.T) (*Store, string) {
	t.Helper()
	real := filepath.Join(t.TempDir(), "real")
	if err := os.Mkdir(real, 0o755); err != nil {
		t.Fatal(err)
	}
	run(t, real, "init", "-q", "-b", "main")
	write(t, real, "a")
	run(t, real, "add", "a")
	run(t, real, "commit", "-qm", "one")
	project := filepath.Join(t.TempDir(), "my game")
	if err := os.Symlink(real, project); err != nil {
		t.Fatal(err)
	}
	return NewStore(filepath.Join(t.TempDir(), "worktrees")), project
}

func create(t *testing.T, s *Store, project string) session.Worktree {
	t.Helper()
	w, err := s.Create(t.Context(), project, "claude")
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestCreateListAndRemove(t *testing.T) {
	s, project := setup(t)
	first, second := create(t, s, project), create(t, s, project)
	if first.Name != "claude-1" || second.Name != "claude-2" {
		t.Fatalf("%+v %+v", first, second)
	}
	if got := run(t, first.Path, "branch", "--show-current"); got != "urca/claude-1" {
		t.Fatal(got)
	}
	if all, err := s.List([]string{project, "/other"}); err != nil || len(all) != 2 || all[0] != first {
		t.Fatalf("%+v %v", all, err)
	}
	if all, _ := s.List([]string{"/other"}); len(all) != 0 {
		t.Fatalf("listed for another project: %+v", all)
	}
	if kept, err := s.Remove(t.Context(), first); err != nil || kept != "" {
		t.Fatalf("%q %v", kept, err)
	}
	if out := run(t, project, "branch", "--list", "urca/claude-1"); out != "" {
		t.Fatalf("merged branch was kept: %s", out)
	}
	if all, _ := s.List([]string{project}); len(all) != 1 {
		t.Fatalf("%+v", all)
	}
}

func TestRemoveNeverLosesWork(t *testing.T) {
	s, project := setup(t)
	w := create(t, s, project)
	write(t, w.Path, "new")
	if _, err := s.Remove(t.Context(), w); !isRefusal(err) {
		t.Fatalf("removed an untracked file: %v", err)
	}
	run(t, w.Path, "add", "new")
	run(t, w.Path, "checkout", "-q", "--detach")
	run(t, w.Path, "commit", "-qm", "two")
	if _, err := s.Remove(t.Context(), w); !isRefusal(err) {
		t.Fatalf("removed commits without a branch: %v", err)
	}
	commit := run(t, w.Path, "rev-parse", "HEAD")
	run(t, w.Path, "checkout", "-q", "-B", "urca/claude-1")
	kept, err := s.Remove(t.Context(), w)
	if err != nil || kept != "urca/claude-1" || run(t, project, "rev-parse", kept) != commit {
		t.Fatalf("%q %v", kept, err)
	}
	// The name stays taken while the branch exists.
	if next := create(t, s, project); next.Name != "claude-2" {
		t.Fatal(next.Name)
	}
}

func TestCreateExplainsWhatIsMissing(t *testing.T) {
	s, plain := NewStore(t.TempDir()), t.TempDir()
	if _, err := s.Create(t.Context(), plain, "x"); !isRefusal(err) || !strings.Contains(err.Error(), "git") {
		t.Fatal(err)
	}
	run(t, plain, "init", "-q")
	if _, err := s.Create(t.Context(), plain, "x"); !isRefusal(err) || !strings.Contains(err.Error(), "commit") {
		t.Fatal(err)
	}
}
