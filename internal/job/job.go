// Package job runs coding CLIs as one-off workers and keeps their results.
package job

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"urca/internal/harness"
)

// State is where a job stands.
type State string

const (
	Running   State = "running"
	Completed State = "completed"
	Failed    State = "failed"
)

// Limit stops a worker that hangs, for example on a login prompt.
const Limit = 30 * time.Minute

const workerRules = `You are a worker for another coding agent, who will read your answer.
Inspect and report only: do not edit files, and do not delegate to other agents.
Finish with a clear, self-contained answer.

Task:
`

var (
	// ErrNested stops workers from starting workers.
	ErrNested = errors.New("this agent is itself a worker, and workers must not delegate")
	// ErrNotFound means there is no job with that id.
	ErrNotFound = errors.New("job not found")
)

// Job is a task given to one worker.
type Job struct {
	ID        string          `json:"id"`
	Harness   harness.Harness `json:"harness"`
	Project   string          `json:"project"`
	StartedAt time.Time       `json:"startedAt"`
}

// Outcome is written once, when the worker ends.
type Outcome struct {
	ExitCode   int       `json:"exitCode"`
	Error      string    `json:"error,omitempty"`
	FinishedAt time.Time `json:"finishedAt"`
}

// Result is what a coordinator reads back.
type Result struct {
	Job     Job
	State   State
	Outcome *Outcome
	Output  string
	Errors  string
}

// Store keeps jobs on disk.
type Store interface {
	Create(job Job, prompt string) error
	Result(id string) (Result, error)
}

// Launcher starts a stored job in the background and returns at once.
type Launcher interface {
	Launch(id string) error
}

// Service is the delegate/result use case.
type Service struct {
	store    Store
	launcher Launcher
}

// NewService wires a Service.
func NewService(store Store, launcher Launcher) *Service {
	return &Service{store: store, launcher: launcher}
}

// Delegate starts a worker in the project and returns its job id.
func (s *Service) Delegate(h harness.Harness, project, task string, callerIsWorker bool) (string, error) {
	if callerIsWorker {
		return "", ErrNested
	}
	if h.Worker == nil {
		return "", errors.New(h.Name + " has no verified background mode in Urca, so it can only be used by hand")
	}
	j := Job{ID: h.ID + "-" + randomID(), Harness: h, Project: project, StartedAt: time.Now()}
	if err := s.store.Create(j, workerRules+task); err != nil {
		return "", err
	}
	return j.ID, s.launcher.Launch(j.ID)
}

// Result reads a job, waiting until it ends or ctx does.
func (s *Service) Result(ctx context.Context, id string) (Result, error) {
	for {
		r, err := s.store.Result(id)
		if err != nil || r.State != Running {
			return r, err
		}
		select {
		case <-ctx.Done():
			return r, nil
		case <-time.After(300 * time.Millisecond):
		}
	}
}

func randomID() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b) // crypto/rand.Read never fails on supported systems.
	return hex.EncodeToString(b)
}
