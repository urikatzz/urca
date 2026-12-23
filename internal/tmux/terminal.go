package tmux

import (
	"context"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/creack/pty"

	"urca/internal/session"
)

const (
	maxScrollLines = 200
	// CLIs treat an Enter that arrives together with a paste as part of it.
	enterDelay    = 60 * time.Millisecond
	attachTimeout = 3 * time.Second
)

// terminal is a tmux client on its own PTY.
type terminal struct {
	host  *Host
	name  string
	pty   *os.File
	cmd   *exec.Cmd
	close sync.Once
}

// Attach starts a tmux client for the session.
func (h *Host) Attach(_ context.Context, name string, cols, rows int) (session.Terminal, error) {
	// The client must outlive the request that opened it; Close ends it.
	cmd := h.command(context.Background(), "attach-session", "-t", "="+name)
	file, err := pty.StartWithSize(cmd, size(cols, rows))
	if err != nil {
		return nil, err
	}
	return &terminal{host: h, name: name, pty: file, cmd: cmd}, nil
}

func size(cols, rows int) *pty.Winsize {
	return &pty.Winsize{Cols: uint16(min(max(cols, 20), 500)), Rows: uint16(min(max(rows, 5), 300))}
}

func (t *terminal) pane() string { return paneOf(t.name) }

func (t *terminal) Read(p []byte) (int, error)  { return t.pty.Read(p) }
func (t *terminal) Write(p []byte) (int, error) { return t.pty.Write(p) }

func (t *terminal) Resize(cols, rows int) error { return pty.Setsize(t.pty, size(cols, rows)) }

// Close detaches this viewer. The session keeps running.
func (t *terminal) Close() error {
	var err error
	t.close.Do(func() {
		_ = t.cmd.Process.Kill() // The client may already have exited.
		err = t.pty.Close()
		_ = t.cmd.Wait()
	})
	return err
}

func (t *terminal) History(ctx context.Context) ([]byte, error) {
	// Attaching may resize the window, which moves lines between the history and
	// the screen. Reading before that would show those lines twice.
	if err := t.waitUntilAttached(ctx); err != nil {
		return nil, err
	}
	flags, err := t.query(ctx, "#{alternate_on}#{?history_size,1,0}")
	if err != nil || flags != "01" {
		return nil, err
	}
	out, err := t.host.run(ctx, nil, "capture-pane", "-p", "-e", "-t", t.pane(), "-S", "-", "-E", "-1")
	return []byte(strings.ReplaceAll(out, "\n", "\r\n")), err
}

func (t *terminal) waitUntilAttached(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, attachTimeout)
	defer cancel()
	want := itoa(t.cmd.Process.Pid)
	for {
		out, err := t.host.run(ctx, nil, "list-clients", "-F", "#{client_pid}")
		if err != nil {
			return err
		}
		if slices.Contains(strings.Fields(out), want) {
			return nil
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (t *terminal) Submit(ctx context.Context, text string) error {
	if text != "" {
		// -p marks it as a paste, so line breaks do not submit early.
		_, err := t.host.run(ctx, []byte(text),
			"load-buffer", "-b", t.name, "-", ";", "paste-buffer", "-p", "-r", "-d", "-b", t.name, "-t", t.pane())
		if err != nil {
			return err
		}
		time.Sleep(enterDelay)
	}
	args := []string{"send-keys", "-t", t.pane(), "Enter"}
	if task := session.TaskFrom(text); task != "" {
		// -o keeps the first task, and -q makes that no error.
		args = append(args, ";", "set-option", "-o", "-q", "-t", t.pane(), "--", "@urca_task", literal(task))
	}
	_, err := t.host.run(ctx, nil, args...)
	return err
}

func (t *terminal) OwnsScroll(ctx context.Context) (bool, error) {
	flags, err := t.query(ctx, "#{alternate_on}#{mouse_any_flag}")
	return strings.Contains(flags, "1"), err
}

func (t *terminal) Scroll(ctx context.Context, lines int) error {
	mouse, err := t.query(ctx, "#{mouse_any_flag}")
	if err != nil {
		return err
	}
	up := lines < 0
	count := min(max(lines, -lines), maxScrollLines)
	if mouse != "1" {
		key := "Down"
		if up {
			key = "Up"
		}
		_, err = t.host.run(ctx, nil, "send-keys", "-t", t.pane(), "-N", itoa(count), key)
		return err
	}
	// Mouse wheel events, sent as hex so tmux passes the bytes on unchanged.
	event := "\x1b[<65;2;2M"
	if up {
		event = "\x1b[<64;2;2M"
	}
	// CLIs move about three lines for each wheel step.
	args := append([]string{"send-keys", "-t", t.pane(), "-H"}, hexBytes(strings.Repeat(event, max(1, count/3)))...)
	_, err = t.host.run(ctx, nil, args...)
	return err
}

func (t *terminal) query(ctx context.Context, format string) (string, error) {
	out, err := t.host.run(ctx, nil, "display-message", "-p", "-t", t.pane(), format)
	return strings.TrimSpace(out), err
}
