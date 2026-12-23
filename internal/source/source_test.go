package source

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"urca/internal/git"
)

var repo Repository

func run(t *testing.T, folder string, args ...string) string {
	t.Helper()
	out, err := git.Run(t.Context(), folder, args...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func write(t *testing.T, folder, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func status(t *testing.T, folder string) Status {
	t.Helper()
	s, err := repo.Status(t.Context(), folder)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func setup(t *testing.T) string {
	t.Helper()
	folder := t.TempDir()
	run(t, folder, "init", "-q", "-b", "main")
	run(t, folder, "config", "user.name", "t")
	run(t, folder, "config", "user.email", "t@example.com")
	run(t, folder, "config", "commit.gpgsign", "false")
	return folder
}

func TestFromFirstFileToPush(t *testing.T) {
	folder := setup(t)
	write(t, folder, "-a b*.txt", "one\ntwo\n")
	write(t, folder, "-a bc.txt", "other\n")
	s := status(t, folder)
	if s.Branch != "main" || len(s.Unstaged) != 2 || s.Unstaged[0].Kind != Untracked {
		t.Fatalf("%+v", s)
	}
	patch, _, err := repo.Diff(t.Context(), folder, s.Unstaged[0], false)
	if err != nil || !strings.Contains(patch, "+two") {
		t.Fatalf("%q %v", patch, err)
	}
	// Also before the first commit. The star is not a pattern.
	must(t, repo.Stage(t.Context(), folder, []string{"-a b*.txt"}))
	if s = status(t, folder); len(s.Staged) != 1 || len(s.Unstaged) != 1 {
		t.Fatalf("%+v", s)
	}
	must(t, repo.Unstage(t.Context(), folder, nil))
	if s = status(t, folder); len(s.Staged) != 0 {
		t.Fatalf("%+v", s)
	}
	must(t, repo.Stage(t.Context(), folder, nil))
	if err := repo.Commit(t.Context(), folder, " \n"); !errors.Is(err, ErrNoMessage) {
		t.Fatal(err)
	}
	must(t, repo.Commit(t.Context(), folder, "--amend is only text"))
	if err := repo.Commit(t.Context(), folder, "again"); err == nil || !strings.Contains(err.Error(), "nothing to commit") {
		t.Fatal(err)
	}
	if err := repo.Push(t.Context(), folder); !errors.Is(err, ErrNoRemote) {
		t.Fatal(err)
	}
	remote := t.TempDir()
	run(t, remote, "init", "-q", "--bare", "-b", "main")
	run(t, folder, "remote", "add", "origin", remote)
	must(t, repo.Push(t.Context(), folder))
	write(t, folder, "-a bc.txt", "changed\n")
	must(t, repo.Stage(t.Context(), folder, nil))
	must(t, repo.Commit(t.Context(), folder, "two"))
	if s = status(t, folder); s.Upstream != "origin/main" || s.Ahead != 1 {
		t.Fatalf("%+v", s)
	}
	must(t, repo.Push(t.Context(), folder))
	run(t, folder, "reset", "-q", "--hard", "HEAD~1")
	must(t, repo.Pull(t.Context(), folder))
	if s = status(t, folder); s.Ahead != 0 || s.Behind != 0 {
		t.Fatalf("%+v", s)
	}
}

func TestRenameFromASubfolder(t *testing.T) {
	folder := setup(t)
	write(t, folder, "old", "a\nb\nc\nd\n")
	must(t, repo.Stage(t.Context(), folder, nil))
	must(t, repo.Commit(t.Context(), folder, "one"))
	run(t, folder, "mv", "old", "new")
	sub := filepath.Join(folder, "sub")
	must(t, os.Mkdir(sub, 0o755))
	want := []Change{{Path: "new", From: "old", Kind: "R"}}
	s := status(t, sub)
	if !reflect.DeepEqual(s.Staged, want) {
		t.Fatalf("%+v", s)
	}
	patch, _, err := repo.Diff(t.Context(), sub, want[0], true)
	if err != nil || !strings.Contains(patch, "rename from old") {
		t.Fatalf("%q %v", patch, err)
	}
	must(t, repo.Unstage(t.Context(), sub, want[0].paths()))
	if s = status(t, sub); len(s.Staged) != 0 || len(s.Unstaged) != 2 {
		t.Fatalf("%+v", s)
	}
}

func TestUnstagingKeepsAMergeGoing(t *testing.T) {
	folder := setup(t)
	commit := func(content string) {
		write(t, folder, "a", content)
		must(t, repo.Stage(t.Context(), folder, nil))
		must(t, repo.Commit(t.Context(), folder, content))
	}
	commit("one")
	run(t, folder, "switch", "-qc", "side")
	commit("two")
	run(t, folder, "switch", "-q", "main")
	commit("three")
	if _, err := git.Run(t.Context(), folder, "merge", "side"); err == nil {
		t.Fatal("expected a conflict")
	}
	if s := status(t, folder); len(s.Unstaged) != 1 || s.Unstaged[0].Kind != Conflict {
		t.Fatalf("%+v", s)
	}
	must(t, repo.Unstage(t.Context(), folder, nil))
	run(t, folder, "rev-parse", "--verify", "MERGE_HEAD")
}

func TestOutside(t *testing.T) {
	if s := status(t, t.TempDir()); s.Repository {
		t.Fatalf("%+v", s)
	}
	_, _, err := repo.Diff(t.Context(), setup(t), Change{Path: "../secret", Kind: Untracked}, false)
	if !errors.Is(err, ErrPath) {
		t.Fatal(err)
	}
}
