// Package usage reports how much of a plan's limits the owner has used.
package usage

import (
	"context"
	"log"
	"sync"
	"time"

	"urca/internal/cli"
	"urca/internal/harness"
)

// keepFor limits how often a CLI asks its provider.
const keepFor = 2 * time.Minute

// Window is one limit, such as the one for five hours.
type Window struct {
	Minutes int `json:"minutes"`
	// Model is set when the limit is for one model only.
	Model       string    `json:"model,omitempty"`
	UsedPercent float64   `json:"usedPercent"`
	ResetsAt    time.Time `json:"resetsAt,omitzero"`
}

// Account is the plan that one CLI is signed in to.
type Account struct {
	Harness string `json:"harness"`
	// Windows is empty when the CLI did not say.
	Windows []Window `json:"windows"`
}

// source is a CLI that can tell its limits.
type source struct {
	harness   string
	args      []string
	questions []string
	// answer reports whether the line is the answer. Without a plan there are no windows.
	answer func(line []byte) ([]Window, bool)
}

// Harnesses finds installed CLIs.
type Harnesses interface {
	Installed() []harness.Harness
}

// Meter reads the limits and keeps them for a short time.
type Meter struct {
	harnesses Harnesses
	folder    string
	sources   []source

	mu       sync.Mutex
	accounts []Account
	readAt   time.Time
}

// NewMeter returns a Meter that starts the CLIs in folder.
func NewMeter(harnesses Harnesses, folder string) *Meter {
	return &Meter{harnesses: harnesses, folder: folder, sources: []source{claude, codex}}
}

// Read returns the accounts that have limits.
func (m *Meter) Read(ctx context.Context) []Account {
	m.mu.Lock()
	defer m.mu.Unlock()
	if time.Since(m.readAt) < keepFor {
		return m.accounts
	}
	// The answer is kept for the next viewer, so finish even if this one leaves.
	ctx = context.WithoutCancel(ctx)
	commands := map[string]string{}
	for _, h := range m.harnesses.Installed() {
		commands[h.ID] = h.Command
	}
	found := make([]*Account, len(m.sources))
	var tasks sync.WaitGroup
	for i, s := range m.sources {
		if command := commands[s.harness]; command != "" {
			tasks.Go(func() { found[i] = s.read(ctx, command, m.folder) })
		}
	}
	tasks.Wait()
	m.accounts = []Account{}
	for _, a := range found {
		if a != nil {
			m.accounts = append(m.accounts, *a)
		}
	}
	m.readAt = time.Now()
	return m.accounts
}

// read returns nil when the CLI works without a plan, for example with an API key.
func (s source) read(ctx context.Context, command, folder string) *Account {
	var windows []Window
	err := cli.Ask(ctx, cli.Program{Command: command, Args: s.args, Folder: folder}, s.questions, func(line []byte) bool {
		found, ok := s.answer(line)
		windows = found
		return ok
	})
	if err != nil {
		log.Printf("read the limits of %s: %v", s.harness, err)
		return &Account{Harness: s.harness, Windows: []Window{}}
	}
	if len(windows) == 0 {
		return nil
	}
	return &Account{Harness: s.harness, Windows: windows}
}
