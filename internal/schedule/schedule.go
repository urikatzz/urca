// Package schedule starts agents on a message at set times.
package schedule

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"time"

	"urca/internal/harness"
	"urca/internal/session"
)

const (
	// maxMessage keeps the start command below what tmux accepts, which is 16 KB.
	maxMessage = 8000
	keptRuns   = 20

	errNotFound = session.Refusal("This schedule does not exist any more.")
)

// State is where a run stands.
type State string

const (
	Starting State = "starting"
	Started  State = "started"
	// Skipped means that Urca chose not to start it. The note says why.
	Skipped State = "skipped"
	Failed  State = "failed"
)

// Plan is what the owner decides.
type Plan struct {
	HarnessID string `json:"harness"`
	harness.Choices
	Project string `json:"project"`
	// NewWorktree gives each run a worktree of its own.
	NewWorktree bool `json:"newWorktree"`
	// Message is what the agent is told.
	Message string `json:"message"`
	// When is a rule that parseWhen understands.
	When string `json:"when"`
}

func (p Plan) order() session.Order {
	return session.Order{HarnessID: p.HarnessID, Project: p.Project, NewWorktree: p.NewWorktree, Message: p.Message, Choices: p.Choices}
}

// Schedule is a plan with its state.
type Schedule struct {
	ID string `json:"id"`
	Plan
	Paused bool `json:"paused"`
	// Due is the next run. It is zero while paused.
	Due time.Time `json:"due,omitzero"`
	// Requested asks the server for a run right away.
	Requested bool `json:"requested"`
	// Runs are the last ones, newest first.
	Runs []Run `json:"runs"`
}

// Run is one time that a schedule was due or asked for.
type Run struct {
	At    time.Time `json:"at"`
	State State     `json:"state"`
	// Session is the name of the session it started.
	Session string `json:"session,omitempty"`
	Note    string `json:"note,omitempty"`
}

// record adds a run. A skip for the same reason as the last one replaces it, so
// that a long row of them does not push out the runs that did something.
func (s *Schedule) record(r Run) {
	if len(s.Runs) > 0 && r.State == Skipped && s.Runs[0].State == Skipped && s.Runs[0].Note == r.Note {
		s.Runs = s.Runs[1:]
	}
	s.Runs = slices.Insert(s.Runs, 0, r)
	s.Runs = s.Runs[:min(len(s.Runs), keptRuns)]
}

// plan sets the next run after now.
func (s *Schedule) plan(now time.Time) error {
	s.Due = time.Time{}
	if s.Paused {
		return nil
	}
	rule, err := parseWhen(s.When)
	if err != nil {
		return err
	}
	s.Due = rule.next(now)
	if s.Due.IsZero() {
		return session.Refusal("That date never comes.")
	}
	return nil
}

// Store keeps the schedules. The server and the urca command share it.
type Store interface {
	Load() ([]Schedule, error)
	// Change saves what edit returns, unless that is an error. Nobody else can
	// change the schedules in the meantime.
	Change(edit func([]Schedule) ([]Schedule, error)) error
}

// Rules says whether a session could be started.
type Rules interface {
	Check(session.Order) error
}

// Book is where the owner and the agents write schedules down. Runner starts them.
type Book struct {
	store Store
	rules Rules
}

// NewBook wires a Book.
func NewBook(store Store, rules Rules) *Book { return &Book{store: store, rules: rules} }

// List returns all schedules, oldest first.
func (b *Book) List() ([]Schedule, error) { return b.store.Load() }

// Add makes a new schedule.
func (b *Book) Add(p Plan) (Schedule, error) {
	p, err := b.checked(p)
	if err != nil {
		return Schedule{}, err
	}
	s := Schedule{ID: randomID(), Plan: p, Runs: []Run{}}
	if err := s.plan(time.Now()); err != nil {
		return Schedule{}, err
	}
	return s, b.store.Change(func(all []Schedule) ([]Schedule, error) { return append(all, s), nil })
}

// Edit replaces the plan of a schedule. Its runs stay.
func (b *Book) Edit(id string, p Plan) error {
	p, err := b.checked(p)
	if err != nil {
		return err
	}
	// A paused schedule gets no next run, but its rule must be right too.
	if err := (&Schedule{Plan: p}).plan(time.Now()); err != nil {
		return err
	}
	return b.change(id, func(s *Schedule) error {
		s.Plan = p
		return s.plan(time.Now())
	})
}

// Pause stops the runs, or lets them go on from now.
func (b *Book) Pause(id string, paused bool) error {
	return b.change(id, func(s *Schedule) error {
		s.Paused = paused
		return s.plan(time.Now())
	})
}

// Request asks for a run right away, also of a paused schedule.
func (b *Book) Request(id string) error {
	return b.change(id, func(s *Schedule) error {
		s.Requested = true
		return nil
	})
}

// Remove deletes a schedule. Sessions that it started stay.
func (b *Book) Remove(id string) error {
	return b.store.Change(func(all []Schedule) ([]Schedule, error) {
		kept := slices.DeleteFunc(slices.Clone(all), func(s Schedule) bool { return s.ID == id })
		if len(kept) == len(all) {
			return nil, errNotFound
		}
		return kept, nil
	})
}

func (b *Book) change(id string, edit func(*Schedule) error) error {
	return changeOne(b.store, id, edit)
}

func changeOne(store Store, id string, edit func(*Schedule) error) error {
	return store.Change(func(all []Schedule) ([]Schedule, error) {
		i := slices.IndexFunc(all, func(s Schedule) bool { return s.ID == id })
		if i < 0 {
			return nil, errNotFound
		}
		return all, edit(&all[i])
	})
}

func (b *Book) checked(p Plan) (Plan, error) {
	p.Message = strings.TrimSpace(p.Message)
	p.Model = strings.TrimSpace(p.Model)
	p.Effort = strings.ToLower(strings.TrimSpace(p.Effort))
	p.When = strings.ToLower(strings.Join(strings.Fields(p.When), " "))
	switch {
	case p.Message == "":
		return p, session.Refusal("Write what the agent should do.")
	case strings.ContainsRune(p.Message, 0):
		return p, session.Refusal("The message has a character that cannot be sent.")
	case len(p.Message) > maxMessage:
		return p, session.Refusal(fmt.Sprintf("The message is too long: %d bytes, and at most %d fit. Put the details in a file of the project and name it here.", len(p.Message), maxMessage))
	}
	if err := b.rules.Check(p.order()); err != nil {
		return p, session.Refusal(err.Error())
	}
	return p, nil
}

func randomID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b) // crypto/rand.Read never fails on supported systems.
	return hex.EncodeToString(b)
}
