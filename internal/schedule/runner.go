package schedule

import (
	"context"
	"fmt"
	"log"
	"slices"
	"time"

	"urca/internal/session"
)

const (
	// Looking at the clock often, instead of waiting for the next run, also works
	// after the Mac was asleep and when a urca command changes the schedules.
	interval = 5 * time.Second
	// grace is how late a run may start, for example because the Mac was asleep.
	grace = 12 * time.Hour
	// Checking out a big project into a new worktree takes a while.
	launchTimeout = 5 * time.Minute
	// maxOpen stops a schedule from filling the Mac's memory with agents.
	maxOpen = 5
)

// Sessions starts agents and tells which still run.
type Sessions interface {
	Launch(ctx context.Context, order session.Order) (session.Session, error)
	List(ctx context.Context) ([]session.Session, error)
}

// Runner starts what is due. Only the server has one.
type Runner struct {
	store    Store
	sessions Sessions
	// reported is the last problem in the log, which would else fill up with it.
	reported string
}

// NewRunner wires a Runner.
func NewRunner(store Store, sessions Sessions) *Runner {
	return &Runner{store: store, sessions: sessions}
}

// Run starts what is due until ctx ends.
func (r *Runner) Run(ctx context.Context) {
	r.report(r.closeInterrupted())
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		r.report(r.tick(ctx, time.Now()))
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (r *Runner) report(err error) {
	text := ""
	if err != nil {
		text = err.Error()
	}
	if text != "" && text != r.reported {
		log.Printf("schedules: %v", err)
	}
	r.reported = text
}

// closeInterrupted ends the runs that were starting when the last server stopped.
func (r *Runner) closeInterrupted() error {
	isStarting := func(run Run) bool { return run.State == Starting }
	all, err := r.store.Load()
	if err != nil || !slices.ContainsFunc(all, func(s Schedule) bool { return slices.ContainsFunc(s.Runs, isStarting) }) {
		return err
	}
	return r.store.Change(func(all []Schedule) ([]Schedule, error) {
		for _, s := range all {
			for i := range s.Runs {
				if isStarting(s.Runs[i]) {
					s.Runs[i].State, s.Runs[i].Note = Failed, "Urca stopped before the agent had started."
				}
			}
		}
		return all, nil
	})
}

func (s Schedule) isDue(now time.Time) bool {
	return s.Requested || !s.Paused && !s.Due.IsZero() && !now.Before(s.Due)
}

func (r *Runner) tick(ctx context.Context, now time.Time) error {
	all, err := r.store.Load()
	if err != nil || !slices.ContainsFunc(all, func(s Schedule) bool { return s.isDue(now) }) {
		return err
	}
	claimed, err := r.claim(now)
	if err != nil {
		return err
	}
	for _, s := range claimed {
		result := r.start(ctx, s)
		if ctx.Err() != nil && result.State != Started {
			return nil // The server is stopping. The next one closes this run.
		}
		result.At = now
		if err := r.finish(s.ID, result); err != nil {
			return err
		}
	}
	return nil
}

// claim writes the runs down before they start, so that none can start twice.
func (r *Runner) claim(now time.Time) (claimed []Schedule, err error) {
	err = r.store.Change(func(all []Schedule) ([]Schedule, error) {
		claimed = nil
		for i := range all {
			s := &all[i]
			if !s.isDue(now) {
				continue
			}
			late := !s.Requested && now.Sub(s.Due) > grace
			if s.Requested {
				s.Requested = false
			} else if err := s.plan(now); err != nil {
				// Only a mistake made by hand in the file gets here.
				s.Paused = true
				s.record(Run{At: now, State: Failed, Note: err.Error()})
				continue
			}
			if late {
				s.record(Run{At: now, State: Skipped, Note: "The Mac was asleep or Urca was not running, and it was too late to catch up."})
				continue
			}
			s.record(Run{At: now, State: Starting})
			claimed = append(claimed, *s) // After record, which moves the runs that both share.
		}
		return all, nil
	})
	return claimed, err
}

func (r *Runner) start(ctx context.Context, s Schedule) Run {
	ctx, cancel := context.WithTimeout(ctx, launchTimeout)
	defer cancel()
	reason, err := r.reasonToSkip(ctx, s)
	if err != nil {
		return Run{State: Failed, Note: err.Error()}
	}
	if reason != "" {
		return Run{State: Skipped, Note: reason}
	}
	created, err := r.sessions.Launch(ctx, s.order())
	if err != nil {
		return Run{State: Failed, Note: err.Error()}
	}
	return Run{State: Started, Session: created.Name}
}

func (r *Runner) reasonToSkip(ctx context.Context, s Schedule) (string, error) {
	sessions, err := r.sessions.List(ctx)
	if err != nil {
		return "", err
	}
	open := 0
	for _, other := range sessions {
		if !slices.ContainsFunc(s.Runs, func(run Run) bool { return run.Session == other.Name }) {
			continue
		}
		if other.Working {
			return "An earlier run was still working.", nil
		}
		open++
	}
	if open >= maxOpen {
		return fmt.Sprintf("%d earlier runs are still open. Close some of them.", open), nil
	}
	return "", nil
}

// finish replaces the claimed run with its result.
func (r *Runner) finish(id string, result Run) error {
	err := changeOne(r.store, id, func(s *Schedule) error {
		s.Runs = slices.DeleteFunc(s.Runs, func(run Run) bool { return run.State == Starting && run.At.Equal(result.At) })
		s.record(result)
		return nil
	})
	if err == errNotFound {
		return nil // It was deleted while the agent started.
	}
	return err
}
