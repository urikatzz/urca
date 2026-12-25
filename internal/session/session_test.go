package session

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"urca/internal/config"
	"urca/internal/harness"
)

func TestTitle(t *testing.T) {
	t.Setenv("SHELL", "/bin/zsh")
	for _, c := range []struct{ harness, title, program, task, want string }{
		{"claude", "✳ Claude Code", "", "", ""},
		{"claude", "✳ Fix the login page", "", "older", "Fix the login page"},
		{"codex", "game", "", "", ""},
		{"codex", "⠙ Write a | b | game", "", "", "Write a | b"},
		{"pi", "π - game", "", "", ""},
		{"omp", "π > 🐋 URCA: Write a story", "", "", "URCA: Write a story"},
		{"hermes", "", "", "Draft a plan", "Draft a plan"},
		{"terminal", "me@mac:~/game", "zsh", "ls -la x", ""},
		{"terminal", "me@mac:~/game", "npm", "", "npm"},
	} {
		names := map[string]string{"claude": "Claude Code", "codex": "Codex", "pi": "Pi", "omp": "OMP", "hermes": "Hermes"}
		s := Session{HarnessID: c.harness, Project: "/code/game", Signals: Signals{Title: c.title, Program: c.program, Task: c.task}}
		if got := s.title(names[c.harness]); got != c.want {
			t.Errorf("%+v: got %q", c, got)
		}
	}
}

func TestTaskFrom(t *testing.T) {
	for in, want := range map[string]string{"yes": "", "/model opus": "", "\n fix the bug \nplease": "fix the bug", "": ""} {
		if got := TaskFrom(in); got != want {
			t.Errorf("%q: got %q", in, got)
		}
	}
}

type fakeHost struct {
	Host
	sessions []Session
	err      error
	started  []Spec
}

func (f *fakeHost) Start(_ context.Context, s Spec) error {
	f.started = append(f.started, s)
	return f.err
}
func (f *fakeHost) List(context.Context) ([]Session, error) { return f.sessions, nil }

type fakeTrees struct {
	trees   []Worktree
	removed []string
}

func (f *fakeTrees) Create(_ context.Context, project, label string) (Worktree, error) {
	w := Worktree{Name: label + "-1", Path: "/trees/" + label + "-1", Project: project}
	f.trees = append(f.trees, w)
	return w, nil
}
func (f *fakeTrees) List([]string) ([]Worktree, error) { return f.trees, nil }
func (f *fakeTrees) Remove(_ context.Context, w Worktree) (string, error) {
	f.removed = append(f.removed, w.Path)
	return "", nil
}

type anyHarness struct{}

func (anyHarness) Find(id string) (harness.Harness, error) {
	return harness.Harness{ID: id, Command: id}, nil
}

func TestWorktreeRules(t *testing.T) {
	host, trees, runs := &fakeHost{}, &fakeTrees{}, fakeRuns{}
	projects := func() []config.Project { return []config.Project{{Path: "/a"}, {Path: "/b"}} }
	m := NewManager(host, anyHarness{}, projects, trees, noBriefs{}, runs)

	s, err := m.Launch(t.Context(), Order{HarnessID: "x", Project: "/a", NewWorktree: true})
	if err != nil || s.Worktree != "/trees/x-1" || host.started[0].Worktree != s.Worktree {
		t.Fatalf("%+v %v", s, err)
	}
	var refusal Refusal
	for _, o := range []Order{{HarnessID: "x", Project: "/b", Worktree: "/trees/x-1"}, {HarnessID: "x", Project: "/a", Worktree: "/etc"}} {
		if _, err := m.Launch(t.Context(), o); !errors.As(err, &refusal) {
			t.Errorf("%+v: %v", o, err)
		}
	}
	if len(runs) != 1 || !runs["/a"].Equal(s.StartedAt) {
		t.Errorf("only the session that started counts as a run: %v", runs)
	}
	host.sessions = []Session{{Name: "s", Worktree: "/trees/x-1", Signals: Signals{LastOutput: time.Now()}}}
	if _, err := m.RemoveWorktree(t.Context(), "/trees/x-1"); !errors.As(err, &refusal) || len(trees.removed) != 0 {
		t.Fatalf("removed a worktree in use: %v", err)
	}
	if all, _ := m.List(t.Context()); !all[0].Working {
		t.Error("a session with fresh output is working")
	}
	host.sessions = nil
	if _, err := m.RemoveWorktree(t.Context(), "/trees/x-1"); err != nil || len(trees.removed) != 1 {
		t.Fatal(err)
	}
	host.err = errors.New("no tmux")
	if _, err := m.Launch(t.Context(), Order{HarnessID: "y", Project: "/a", NewWorktree: true}); err == nil || len(trees.removed) != 2 {
		t.Fatalf("left a worktree behind: %v %v", err, trees.removed)
	}
}

type listener struct {
	Host
	sessions []Session
	heard    []string
}

func (l *listener) List(context.Context) ([]Session, error) { return l.sessions, nil }
func (l *listener) Submit(_ context.Context, name, text string, _ ...Attachment) error {
	l.heard = append(l.heard, name+": "+text)
	return nil
}

func TestOnlyARunningAgentGetsMessages(t *testing.T) {
	host := &listener{sessions: []Session{
		{Name: "agent", HarnessID: "claude"}, {Name: "shell", HarnessID: shellID}, {Name: "over", HarnessID: "claude", Ended: true},
	}}
	m := NewManager(host, anyHarness{}, nil, nil, noBriefs{}, fakeRuns{})
	for name, ok := range map[string]bool{"agent": true, "shell": false, "over": false, "unknown": false} {
		if err := m.Tell(t.Context(), name, "fix"); (err == nil) != ok {
			t.Errorf("%s: %v", name, err)
		}
	}
	if len(host.heard) != 1 || host.heard[0] != "agent: fix" {
		t.Errorf("heard %q", host.heard)
	}
}

type noBriefs struct{}

func (noBriefs) Brief(string) (harness.Brief, error) { return harness.Brief{}, nil }

type messageHarness struct{}

func (messageHarness) Find(id string) (harness.Harness, error) {
	h := harness.Harness{ID: id, Name: id, Command: id, Args: []string{"-a"}}
	if id == "starts" {
		h.FirstMessage = []string{"--say={}"}
		h.Model = []string{"--model", "{}"}
	}
	return h, nil
}

func TestStartsOnAMessage(t *testing.T) {
	host := &fakeHost{}
	m := NewManager(host, messageHarness{}, func() []config.Project { return []config.Project{{Path: "/a"}} }, &fakeTrees{}, noBriefs{}, fakeRuns{})
	if _, err := m.Launch(t.Context(), Order{HarnessID: "starts", Project: "/a", Message: "fix the {} bug\nplease", Choices: harness.Choices{Model: "m"}}); err != nil {
		t.Fatal(err)
	}
	got := host.started[0]
	if want := []string{"starts", "-a", "--model", "m", "--say=fix the {} bug\nplease"}; !slices.Equal(got.Command, want) || got.Task != "fix the {} bug" {
		t.Errorf("%q %q", got.Command, got.Task)
	}
	var refusal Refusal
	if err := m.Check(Order{HarnessID: "other", Project: "/a", Message: "fix"}); !errors.As(err, &refusal) {
		t.Error(err)
	}
	if err := m.Check(Order{HarnessID: "other", Project: "/a", Choices: harness.Choices{Model: "m"}}); !errors.As(err, &refusal) {
		t.Error(err)
	}
	if err := m.Check(Order{HarnessID: "other", Project: "/a"}); err != nil {
		t.Error(err)
	}
}

type fakeRuns map[string]time.Time

func (f fakeRuns) Started(project string, at time.Time) error {
	f[project] = at
	return nil
}
