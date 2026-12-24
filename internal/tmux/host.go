// Package tmux keeps sessions alive in a private tmux server.
package tmux

import (
	"bytes"
	"cmp"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"urca/internal/env"
	"urca/internal/session"
)

//go:embed urca.conf
var configFile []byte

// One field per line, because titles and paths may contain any other separator.
var listFields = []string{
	"#{session_name}", "#{session_created}", "#{pane_dead}", "#{@urca_harness}", "#{@urca_project}",
	"#{@urca_worktree}", "#{@urca_task}", "#{pane_title}", "#{pane_current_command}", "#{window_activity}",
}

// Host implements session.Host.
type Host struct {
	socket     string
	stateDir   string
	configPath string

	mu sync.Mutex
	// viewers holds the terminal that was used last in each session. The session
	// has its size.
	viewers map[string]*terminal
}

// NewHost writes the tmux config and returns a Host using the named socket.
func NewHost(stateDir, socket string) (*Host, error) {
	if _, err := exec.LookPath("tmux"); err != nil {
		return nil, errors.New("tmux is not installed; run: brew install tmux")
	}
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return nil, err
	}
	// Something else may have made it earlier, and the log in it is private too.
	if err := os.Chmod(stateDir, 0o700); err != nil {
		return nil, err
	}
	path := filepath.Join(stateDir, "tmux.conf")
	if err := os.WriteFile(path, configFile, 0o600); err != nil {
		return nil, err
	}
	return &Host{socket: socket, stateDir: stateDir, configPath: path, viewers: map[string]*terminal{}}, nil
}

func (h *Host) command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "tmux", append([]string{"-L", h.socket, "-f", h.configPath}, args...)...)
	cmd.Env = append(env.Clean(), "TERM=xterm-256color")
	return cmd
}

func (h *Host) run(ctx context.Context, stdin []byte, args ...string) (string, error) {
	cmd := h.command(ctx, args...)
	cmd.Stdin = bytes.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("tmux %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

// Start creates a detached session running the command.
func (h *Host) Start(ctx context.Context, s session.Spec) error {
	if strings.ContainsAny(s.Project+s.Worktree, "\r\n") {
		return errors.New("folders with a line break in their name are not supported")
	}
	// tmux expands #{...} in the start folder.
	folder := strings.ReplaceAll(cmp.Or(s.Worktree, s.Project), "#", "##")
	args := []string{
		"new-session", "-d", "-s", s.Name, "-c", literal(folder), "-x", "80", "-y", "24",
		"-e", env.SessionMarker + "=" + s.Name,
		"-e", "PATH=" + env.PathWithUrca(),
		// Going through env gives tmux several arguments, so it never uses a shell.
		"--", "/usr/bin/env",
	}
	command, err := h.shorten(s)
	if err != nil {
		return err
	}
	for _, arg := range command {
		args = append(args, literal(arg))
	}
	args = append(args,
		";", "set-option", "-t", paneOf(s.Name), "@urca_harness", s.HarnessID,
		";", "set-option", "-t", paneOf(s.Name), "@urca_project", literal(s.Project),
		";", "set-option", "-t", paneOf(s.Name), "@urca_worktree", literal(s.Worktree),
		";", "set-option", "-t", paneOf(s.Name), "@urca_repaints", flag(s.RepaintsScreen))
	if s.Task != "" {
		args = append(args, ";", "set-option", "-t", paneOf(s.Name), "--", "@urca_task", literal(s.Task))
	}
	_, err = h.run(ctx, nil, args...)
	return err
}

// maxCommand stays well below the 16 KB that tmux accepts for everything together.
const maxCommand = 12 << 10

// shorten returns the arguments for env. A command that is too long for tmux goes into
// a script, which deletes itself.
func (h *Host) shorten(s session.Spec) ([]string, error) {
	command := slices.Concat(s.Env, s.Command)
	script := `rm -f "$0"; exec /usr/bin/env`
	for _, arg := range command {
		script += " '" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
	}
	if len(script) <= maxCommand {
		return command, nil
	}
	path := filepath.Join(h.stateDir, "start-"+s.Name+".sh")
	return []string{"/bin/sh", path}, os.WriteFile(path, []byte(script+"\n"), 0o600)
}

func flag(on bool) string {
	if on {
		return "1"
	}
	return "0"
}

// literal stops tmux from reading a final ";" as the end of the command.
func literal(arg string) string {
	if rest, ok := strings.CutSuffix(arg, ";"); ok {
		return rest + `\;`
	}
	return arg
}

// paneOf targets a session's pane by exact name. Without "=" tmux would also
// match a prefix.
func paneOf(name string) string { return "=" + name + ":" }

// List returns the sessions of the private server, which only Urca uses.
func (h *Host) List(ctx context.Context) ([]session.Session, error) {
	out, err := h.run(ctx, nil, "list-sessions", "-F", strings.Join(listFields, "\n"))
	if err != nil {
		if serverIsDown(err) {
			return nil, nil
		}
		return nil, err
	}
	return parseSessions(out), nil
}

func serverIsDown(err error) bool {
	text := err.Error()
	return strings.Contains(text, "no server running") || strings.Contains(text, "error connecting to") ||
		strings.Contains(text, "no sessions")
}

func parseSessions(out string) []session.Session {
	var sessions []session.Session
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	for f := range slices.Chunk(lines, len(listFields)) {
		if len(f) != len(listFields) || f[3] == "" {
			continue
		}
		sessions = append(sessions, session.Session{
			Name: f[0], StartedAt: unixTime(f[1]), Ended: f[2] == "1", HarnessID: f[3], Project: f[4], Worktree: f[5],
			Signals: session.Signals{Task: f[6], Title: f[7], Program: f[8], LastOutput: unixTime(f[9])},
		})
	}
	return sessions
}

func unixTime(seconds string) time.Time {
	n, _ := strconv.ParseInt(seconds, 10, 64) // tmux only prints numbers here.
	return time.Unix(n, 0)
}

// Stop kills the session.
func (h *Host) Stop(ctx context.Context, name string) error {
	_, err := h.run(ctx, nil, "kill-session", "-t", "="+name)
	return err
}
