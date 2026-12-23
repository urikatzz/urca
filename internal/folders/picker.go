// Package folders lets the owner choose a folder in the Mac's own window.
package folders

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

var (
	// ErrCancelled means that the owner closed the window without choosing.
	ErrCancelled = errors.New("no folder was chosen")
	// ErrOpen means that the window is on the screen already.
	ErrOpen = errors.New("the window to choose a folder is already open on your Mac")
)

// cancelled is the number AppleScript gives to the Cancel button.
const cancelled = "(-128)"

// Without activate the window can open behind the browser.
var script = []string{
	"-e", "activate",
	"-e", `POSIX path of (choose folder with prompt "Choose a project folder for Urca")`,
}

// Picker opens the window, one at a time.
type Picker struct {
	open sync.Mutex
	run  func(ctx context.Context) (stdout string, err error)
}

// NewPicker returns a Picker that uses the screen of this Mac.
func NewPicker() *Picker { return &Picker{run: chooseFolder} }

// Choose waits for the owner and returns the folder. Ending ctx closes the window.
func (p *Picker) Choose(ctx context.Context) (string, error) {
	if !p.open.TryLock() {
		return "", ErrOpen
	}
	defer p.open.Unlock()
	out, err := p.run(ctx)
	if err != nil {
		return "", err
	}
	path := strings.TrimSuffix(out, "\n")
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("choose a folder: unexpected answer %q", out)
	}
	return filepath.Clean(path), nil
}

func chooseFolder(ctx context.Context) (string, error) {
	out, err := exec.CommandContext(ctx, "/usr/bin/osascript", script...).Output()
	if err == nil {
		return string(out), nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		reason := strings.TrimSpace(string(exit.Stderr))
		if strings.Contains(reason, cancelled) {
			return "", ErrCancelled
		}
		if reason != "" {
			return "", fmt.Errorf("choose a folder: %s", reason)
		}
	}
	return "", fmt.Errorf("choose a folder: %w", err)
}
