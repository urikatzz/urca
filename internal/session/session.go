// Package session manages long-running interactive CLIs.
package session

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"slices"
	"time"

	"urca/internal/config"
	"urca/internal/harness"
)

// ErrNotFound means that Urca has no session with the given name.
var ErrNotFound = errors.New("session not found")

// ErrUnknownProject means that the folder is not in the config.
var ErrUnknownProject = errors.New("this folder is not one of the configured projects")

// Session is one CLI running on the Mac.
type Session struct {
	Name      string `json:"name"`
	HarnessID string `json:"harness"`
	Project   string `json:"project"`
	// Worktree is the folder of the worktree it runs in, or empty.
	Worktree  string    `json:"worktree"`
	StartedAt time.Time `json:"startedAt"`
	// Ended is true when the CLI exited and only its last screen remains.
	Ended bool `json:"ended"`
	// Title says what the CLI is working on, if that is known.
	Title string `json:"title"`
	// Working is true while the CLI is busy.
	Working bool    `json:"working"`
	Signals Signals `json:"-"`
}

// Folder is where the CLI runs.
func (s Session) Folder() string { return cmp.Or(s.Worktree, s.Project) }

// Order asks for a new session.
type Order struct {
	HarnessID string
	Project   string
	// Worktree is an existing worktree to work in.
	Worktree string
	// NewWorktree makes one for this session.
	NewWorktree bool
	// Message is what the CLI starts on. Without one it waits for the owner.
	Message string
	harness.Choices
}

// Spec is what a Host needs to start a session.
type Spec struct {
	Name      string
	HarnessID string
	Project   string
	Worktree  string
	Command   []string
	// Env are more variables for the command, written as NAME=value.
	Env []string
	// Task names the work, if that is known already.
	Task string
	// RepaintsScreen is explained at harness.Harness.
	RepaintsScreen bool
}

// Attachment is a file that goes with a message.
type Attachment struct {
	Path string
	// Picture is true for a kind of picture that agents can see.
	Picture bool
}

// Terminal is one viewer of a session. Closing it leaves the session running.
type Terminal interface {
	io.ReadWriteCloser
	Resize(cols, rows int) error
	// Use makes the session fit this viewer, because the owner turned to it.
	Use(ctx context.Context) error
	// History returns the lines that scrolled off before this viewer attached.
	History(ctx context.Context) ([]byte, error)
	// Submit enters a whole message and presses Enter.
	Submit(ctx context.Context, text string, attached ...Attachment) error
	// Scroll moves inside a full-screen CLI. Negative lines scroll up.
	Scroll(ctx context.Context, lines int) error
	// OwnsScroll reports whether the CLI, not the viewer, has to scroll.
	OwnsScroll(ctx context.Context) (bool, error)
}

// Host keeps sessions alive independently of any viewer.
type Host interface {
	Start(ctx context.Context, spec Spec) error
	List(ctx context.Context) ([]Session, error)
	Stop(ctx context.Context, name string) error
	Attach(ctx context.Context, name string, cols, rows int) (Terminal, error)
	// Submit enters a whole message and presses Enter, with or without a viewer.
	Submit(ctx context.Context, name, text string, attached ...Attachment) error
}

// Harnesses finds installed CLIs.
type Harnesses interface {
	Find(id string) (harness.Harness, error)
}

// Rules says which sessions may be started.
type Rules struct {
	harnesses Harnesses
	projects  func() []config.Project
}

// NewRules wires Rules.
func NewRules(harnesses Harnesses, projects func() []config.Project) Rules {
	return Rules{harnesses: harnesses, projects: projects}
}

// Check reports why an order cannot be carried out, as far as that is known
// before trying.
func (r Rules) Check(o Order) error {
	_, err := r.harnessFor(o)
	return err
}

func (r Rules) harnessFor(o Order) (harness.Harness, error) {
	h, err := r.harnesses.Find(o.HarnessID)
	if err != nil {
		return h, err
	}
	if o.Message != "" && !h.CanStartOn() {
		return h, Refusal(h.Name + " cannot start on a message, so it can only be used by hand.")
	}
	if err := h.Allows(o.Choices); err != nil {
		return h, Refusal(err.Error())
	}
	known := func(p config.Project) bool { return p.Path == o.Project }
	if !slices.ContainsFunc(r.projects(), known) {
		return h, ErrUnknownProject
	}
	return h, nil
}

// Briefs says what an agent that starts now should know about its project.
type Briefs interface {
	Brief(project string) (harness.Brief, error)
}

// Runs remembers when sessions were started.
type Runs interface {
	Started(project string, at time.Time) error
}

// Manager applies Urca's rules on top of a Host.
type Manager struct {
	Rules
	host      Host
	worktrees Worktrees
	briefs    Briefs
	runs      Runs
}

// NewManager wires a Manager.
func NewManager(host Host, harnesses Harnesses, projects func() []config.Project, worktrees Worktrees, briefs Briefs, runs Runs) *Manager {
	return &Manager{Rules: NewRules(harnesses, projects), host: host, worktrees: worktrees, briefs: briefs, runs: runs}
}

// Launch starts a harness in a configured project or in one of its worktrees.
func (m *Manager) Launch(ctx context.Context, o Order) (Session, error) {
	h, err := m.harnessFor(o)
	if err != nil {
		return Session{}, err
	}
	var brief harness.Brief
	if h.Context != nil {
		if brief, err = m.briefs.Brief(o.Project); err != nil {
			return Session{}, fmt.Errorf("read the project's context: %w", err)
		}
	}
	var tree Worktree
	switch {
	case o.NewWorktree:
		tree, err = m.worktrees.Create(ctx, o.Project, h.ID)
	case o.Worktree != "":
		tree, err = m.findWorktree(o.Worktree)
		if err == nil && tree.Project != o.Project {
			err = errNoWorktree
		}
	}
	if err != nil {
		return Session{}, err
	}
	s := Session{Name: "urca-" + h.ID + "-" + randomID(), HarnessID: h.ID, Project: o.Project, Worktree: tree.Path, StartedAt: time.Now()}
	command, env := h.StartOn(o.Message, o.Choices, brief)
	spec := Spec{Name: s.Name, HarnessID: h.ID, Project: s.Project, Worktree: s.Worktree, Command: command, Env: env, Task: TaskFrom(o.Message), RepaintsScreen: h.RepaintsScreen}
	if err := m.host.Start(ctx, spec); err != nil {
		if o.NewWorktree {
			_, cleanup := m.worktrees.Remove(ctx, tree)
			err = errors.Join(err, cleanup)
		}
		return Session{}, err
	}
	// This only orders the project list, so the session is fine without it.
	if err := m.runs.Started(s.Project, s.StartedAt); err != nil {
		log.Printf("remember the last run: %v", err)
	}
	return s, nil
}

// List returns running and ended sessions, newest first.
func (m *Manager) List(ctx context.Context) ([]Session, error) {
	sessions, err := m.host.List(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	for i := range sessions {
		s := &sessions[i]
		name := s.HarnessID
		if h, err := m.harnesses.Find(s.HarnessID); err == nil {
			name = h.Name
		}
		s.Title = s.title(name)
		s.Working = !s.Ended && s.Signals.working(now)
	}
	slices.SortFunc(sessions, func(a, b Session) int { return b.StartedAt.Compare(a.StartedAt) })
	return sessions, nil
}

const errNoWorktree = Refusal("This worktree does not exist any more.")

// Worktrees lists the worktrees of all projects.
func (m *Manager) Worktrees() ([]Worktree, error) {
	var paths []string
	for _, p := range m.projects() {
		paths = append(paths, p.Path)
	}
	return m.worktrees.List(paths)
}

func (m *Manager) findWorktree(path string) (Worktree, error) {
	all, err := m.Worktrees()
	if err != nil {
		return Worktree{}, err
	}
	i := slices.IndexFunc(all, func(w Worktree) bool { return w.Path == path })
	if i < 0 {
		return Worktree{}, errNoWorktree
	}
	return all[i], nil
}

// RemoveWorktree deletes a worktree that no session uses. It returns the branch
// if that was kept.
func (m *Manager) RemoveWorktree(ctx context.Context, path string) (string, error) {
	tree, err := m.findWorktree(path)
	if err != nil {
		return "", err
	}
	sessions, err := m.host.List(ctx)
	if err != nil {
		return "", err
	}
	if slices.ContainsFunc(sessions, func(s Session) bool { return s.Worktree == path }) {
		return "", Refusal("A session is still open in " + tree.Name + ". Stop it first.")
	}
	return m.worktrees.Remove(ctx, tree)
}

// Find returns one session.
func (m *Manager) Find(ctx context.Context, name string) (Session, error) {
	sessions, err := m.host.List(ctx)
	if err != nil {
		return Session{}, err
	}
	i := slices.IndexFunc(sessions, func(s Session) bool { return s.Name == name })
	if i < 0 {
		return Session{}, ErrNotFound
	}
	return sessions[i], nil
}

// Stop ends a session and the CLI in it.
func (m *Manager) Stop(ctx context.Context, name string) error {
	if err := m.requireOwn(ctx, name); err != nil {
		return err
	}
	return m.host.Stop(ctx, name)
}

// Attach opens a viewer on a session.
func (m *Manager) Attach(ctx context.Context, name string, cols, rows int) (Terminal, error) {
	if err := m.requireOwn(ctx, name); err != nil {
		return nil, err
	}
	return m.host.Attach(ctx, name, cols, rows)
}

// Tell gives an agent a message. A shell would run it as a command, so it gets none.
func (m *Manager) Tell(ctx context.Context, name, message string) error {
	found, err := m.Find(ctx, name)
	switch {
	case err != nil:
		return err
	case found.HarnessID == shellID:
		return Refusal("This is a terminal, not an agent.")
	case found.Ended:
		return Refusal("This agent has finished.")
	}
	return m.host.Submit(ctx, name, message)
}

func (m *Manager) requireOwn(ctx context.Context, name string) error {
	_, err := m.Find(ctx, name)
	return err
}

func randomID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b) // crypto/rand.Read never fails on supported systems.
	return hex.EncodeToString(b)
}
