package tmux

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/creack/pty"

	"urca/internal/session"
)

const (
	maxScrollLines = 200
	// CLIs treat an Enter that arrives together with a paste as part of it.
	enterDelay = 60 * time.Millisecond
	// A CLI reads a picture after its path is pasted. Text that comes too soon
	// could end up in front of it.
	pictureDelay  = 400 * time.Millisecond
	attachTimeout = 3 * time.Second
	// tmux reads the clear and the resize from different places. This keeps them in order.
	clearDelay = 50 * time.Millisecond
)

// terminal is a tmux client on its own PTY.
type terminal struct {
	host  *Host
	name  string
	pty   *os.File
	cmd   *exec.Cmd
	close sync.Once
	// cols and rows are guarded by host.mu.
	cols, rows int
}

// Attach starts a tmux client for the session.
func (h *Host) Attach(ctx context.Context, name string, cols, rows int) (session.Terminal, error) {
	t := &terminal{host: h, name: name}
	t.cols, t.rows = clamp(cols, rows)
	if err := h.use(ctx, t); err != nil {
		return nil, err
	}
	// The client must outlive the request that opened it; Close ends it.
	cmd := h.command(context.Background(), "attach-session", "-t", "="+name)
	file, err := pty.StartWithSize(cmd, size(t.cols, t.rows))
	if err != nil {
		return nil, err
	}
	t.pty, t.cmd = file, cmd
	return t, nil
}

func clamp(cols, rows int) (int, int) { return min(max(cols, 20), 500), min(max(rows, 5), 300) }

func size(cols, rows int) *pty.Winsize { return &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)} }

// use gives the session the size of the viewer that is being used now. A phone
// and a Mac can show the same session, but it has only one size.
func (h *Host) use(ctx context.Context, t *terminal) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.viewers[t.name] == t {
		return nil
	}
	if err := h.fit(ctx, t.name, t.cols, t.rows); err != nil {
		return err
	}
	h.viewers[t.name] = t
	return nil
}

func (h *Host) fit(ctx context.Context, name string, cols, rows int) error {
	out, err := h.run(ctx, nil, "display-message", "-p", "-t", paneOf(name),
		"#{window_width} #{window_height} #{@urca_repaints}#{pane_dead}#{alternate_on}#{?history_size,1,0} #{pane_tty}")
	if err != nil {
		return err
	}
	f := strings.Fields(out)
	if len(f) < 3 {
		return fmt.Errorf("unexpected answer from tmux: %q", out)
	}
	if f[0] == itoa(cols) && f[1] == itoa(rows) {
		return nil
	}
	// tmux wraps old lines again when the width changes. A CLI that repaints then
	// erases too few lines and leaves a second copy, so clear the screen for it.
	// Once lines have scrolled off, it no longer repaints all of them, and
	// clearing would lose text.
	if f[0] != itoa(cols) && f[2] == "1000" && len(f) == 4 {
		if err := clearScreen(f[3]); err != nil {
			return err
		}
	}
	_, err = h.run(ctx, nil, "resize-window", "-t", paneOf(name), "-x", itoa(cols), "-y", itoa(rows))
	return err
}

// clearScreen writes to the pane's terminal as if the CLI had done it. Deleting
// the lines, unlike erasing them, keeps tmux from saving them as history.
func clearScreen(tty string) error {
	file, err := os.OpenFile(tty, os.O_WRONLY|syscall.O_NOCTTY, 0)
	if err != nil {
		return err
	}
	defer file.Close()
	if _, err := file.WriteString("\x1b[H\x1b[999M"); err != nil {
		return err
	}
	time.Sleep(clearDelay)
	return nil
}

func (t *terminal) pane() string { return paneOf(t.name) }

func (t *terminal) Read(p []byte) (int, error) { return t.pty.Read(p) }
func (t *terminal) Write(p []byte) (int, error) {
	if err := t.host.use(context.Background(), t); err != nil {
		return 0, err
	}
	return t.pty.Write(p)
}

func (t *terminal) Use(ctx context.Context) error { return t.host.use(ctx, t) }

func (t *terminal) Resize(cols, rows int) error {
	cols, rows = clamp(cols, rows)
	t.host.mu.Lock()
	defer t.host.mu.Unlock()
	t.cols, t.rows = cols, rows
	if t.host.viewers[t.name] == t {
		if err := t.host.fit(context.Background(), t.name, cols, rows); err != nil {
			return err
		}
	}
	return pty.Setsize(t.pty, size(cols, rows))
}

// Close detaches this viewer. The session keeps running.
func (t *terminal) Close() error {
	var err error
	t.close.Do(func() {
		t.host.mu.Lock()
		if t.host.viewers[t.name] == t {
			delete(t.host.viewers, t.name)
		}
		t.host.mu.Unlock()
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

type paste struct {
	text string
	wait time.Duration
}

// pastes splits a message into what is pasted one after the other. A CLI attaches
// a picture when a paste is only its path, as when a file is dragged into it. The
// paths of other files are part of the text, and the agent opens them itself.
func pastes(text string, attached []session.Attachment) []paste {
	var pictures []paste
	var files []string
	for _, a := range attached {
		if a.Picture {
			pictures = append(pictures, paste{a.Path, pictureDelay}, paste{" ", enterDelay})
		} else {
			files = append(files, a.Path)
		}
	}
	isCommand := strings.HasPrefix(text, "/")
	if len(files) > 0 {
		paths := strings.Join(files, " ")
		if isCommand {
			text += " " + paths
		} else {
			// The words in front keep a CLI from taking the first path for a command.
			text = strings.TrimLeft(text+"\n\nAttached files: "+paths, "\n")
		}
	}
	switch {
	case text == "":
		return pictures
	case isCommand && len(pictures) > 0:
		// A command works only at the start.
		return append([]paste{{text + " ", enterDelay}}, pictures...)
	default:
		return append(pictures, paste{text, enterDelay})
	}
}

// paste marks the text as a paste (-p), so that line breaks do not submit early.
func (h *Host) paste(ctx context.Context, name, text string) error {
	_, err := h.run(ctx, []byte(text),
		"load-buffer", "-b", name, "-", ";", "paste-buffer", "-p", "-r", "-d", "-b", name, "-t", paneOf(name))
	return err
}

func (t *terminal) Submit(ctx context.Context, text string, attached ...session.Attachment) error {
	if err := t.host.use(ctx, t); err != nil {
		return err
	}
	return t.host.Submit(ctx, t.name, text, attached...)
}

// Submit enters a whole message, also when nobody is viewing the session.
func (h *Host) Submit(ctx context.Context, name, text string, attached ...session.Attachment) error {
	for _, p := range pastes(text, attached) {
		if err := h.paste(ctx, name, p.text); err != nil {
			return err
		}
		time.Sleep(p.wait)
	}
	args := []string{"send-keys", "-t", paneOf(name), "Enter"}
	if task := session.TaskFrom(text); task != "" {
		// -o keeps the first task, and -q makes that no error.
		args = append(args, ";", "set-option", "-o", "-q", "-t", paneOf(name), "--", "@urca_task", literal(task))
	}
	_, err := h.run(ctx, nil, args...)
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
