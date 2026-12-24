package tmux

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"urca/internal/session"
)

func testHost(t *testing.T) *Host {
	t.Helper()
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux is not installed")
	}
	h, err := NewHost(t.TempDir(), fmt.Sprintf("urca-test-%d-%s", os.Getpid(), strings.ToLower(t.Name())))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = h.run(context.Background(), nil, "kill-server") })
	return h
}

func start(t *testing.T, h *Host, script string) (project string) {
	t.Helper()
	return startIn(t, h, "with | and space", script)
}

func startIn(t *testing.T, h *Host, folder, script string) (project string) {
	t.Helper()
	project = filepath.Join(t.TempDir(), folder)
	if err := os.Mkdir(project, 0o755); err != nil {
		t.Fatal(err)
	}
	spec := session.Spec{Name: "urca-x-1", HarnessID: "x", Project: project, Command: []string{"/bin/sh", "-c", script}}
	if err := h.Start(t.Context(), spec); err != nil {
		t.Fatal(err)
	}
	return project
}

type screen struct {
	mu   sync.Mutex
	text strings.Builder
}

func watch(term session.Terminal) *screen {
	s := &screen{}
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := term.Read(buf)
			s.mu.Lock()
			s.text.Write(buf[:n])
			s.mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	return s
}

func (s *screen) waitFor(t *testing.T, want string) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		s.mu.Lock()
		found := strings.Contains(s.text.String(), want)
		s.mu.Unlock()
		if found {
			return
		}
	}
	t.Fatalf("never saw %q in:\n%q", want, s.text.String())
}

func attach(t *testing.T, h *Host) (session.Terminal, *screen) {
	t.Helper()
	term, err := h.Attach(t.Context(), "urca-x-1", 80, 24)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = term.Close() })
	return term, watch(term)
}

func TestSessionSurvivesItsViewer(t *testing.T) {
	h := testHost(t)
	project := start(t, h, `while read -r line; do echo "got[$line]"; done`)
	first, seen := attach(t, h)
	if _, err := first.Write([]byte("one\r")); err != nil {
		t.Fatal(err)
	}
	seen.waitFor(t, "got[one]")
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	sessions, err := h.List(t.Context())
	if err != nil || len(sessions) != 1 || sessions[0].Ended || sessions[0].Project != project || sessions[0].HarnessID != "x" {
		t.Fatalf("%+v %v", sessions, err)
	}
	second, again := attach(t, h)
	again.waitFor(t, "got[one]")
	if err := second.Submit(t.Context(), "typed; $(on) a \"phone\""); err != nil {
		t.Fatal(err)
	}
	again.waitFor(t, `got[typed; $(on) a "phone"]`)
	// Also without a viewer that sends it.
	if err := h.Submit(t.Context(), "urca-x-1", "from the panel"); err != nil {
		t.Fatal(err)
	}
	again.waitFor(t, "got[from the panel]")
	if err := h.Stop(t.Context(), "urca-x-1"); err != nil {
		t.Fatal(err)
	}
	if left, err := h.List(t.Context()); err != nil || len(left) != 0 {
		t.Fatalf("%v %v", left, err)
	}
}

func TestUnusualFolderNames(t *testing.T) {
	h := testHost(t)
	project := startIn(t, h, "a|b #{session_name} #H;", `echo "in[$(basename "$PWD")]"; cat;`)
	_, seen := attach(t, h)
	seen.waitFor(t, "in[a|b #{session_name} #H;]")
	sessions, err := h.List(t.Context())
	if err != nil || len(sessions) != 1 || sessions[0].Project != project {
		t.Fatalf("%+v %v", sessions, err)
	}
	if err := h.Start(t.Context(), session.Spec{Name: "urca-x-2", HarnessID: "x", Project: "/a\nb", Command: []string{"true"}}); err == nil {
		t.Fatal("accepted a line break")
	}
}

func TestEndedSessionKeepsItsScreen(t *testing.T) {
	h := testHost(t)
	start(t, h, `echo "login needed"; exit 3`)
	_, seen := attach(t, h)
	seen.waitFor(t, "login needed")
	sessions, err := h.List(t.Context())
	if err != nil || len(sessions) != 1 || !sessions[0].Ended {
		t.Fatalf("%+v %v", sessions, err)
	}
}

func TestHistoryIsReadBack(t *testing.T) {
	h := testHost(t)
	start(t, h, `seq -f 'line-%g' 1 200; cat`)
	term, seen := attach(t, h)
	seen.waitFor(t, "line-200")
	history, err := term.History(t.Context())
	if err != nil || !strings.Contains(string(history), "line-1\r\n") {
		t.Fatalf("%v %q", err, history)
	}
}

func TestHistoryDoesNotRepeatTheScreen(t *testing.T) {
	h := testHost(t)
	start(t, h, `seq -f 'line-%g' 1 200; cat`) // In a window of 24 rows.
	time.Sleep(300 * time.Millisecond)
	term, err := h.Attach(t.Context(), "urca-x-1", 80, 50)
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	watch(term)
	history, err := term.History(t.Context())
	if err != nil || !strings.Contains(string(history), "line-140\r\n") || strings.Contains(string(history), "line-160\r\n") {
		t.Fatalf("%v, history ends with %q", err, history[max(0, len(history)-60):])
	}
}

func TestFullScreenAppGetsWheelEvents(t *testing.T) {
	h := testHost(t)
	start(t, h, `stty raw -echo; printf '\033[?1049h\033[?1000h\033[?1006hready'; dd bs=1 count=9 2>/dev/null | od -c | head -1; sleep 9`)
	term, seen := attach(t, h)
	seen.waitFor(t, "ready")
	if owns, err := term.OwnsScroll(t.Context()); err != nil || !owns {
		t.Fatalf("owns=%v err=%v", owns, err)
	}
	if err := term.Scroll(t.Context(), -3); err != nil {
		t.Fatal(err)
	}
	seen.waitFor(t, "033   [   <   6   4   ;   2   ;   2")
}

func TestSignals(t *testing.T) {
	h := testHost(t)
	start(t, h, `printf '\033]2;Fix a | b\033\\'; while read -r line; do echo "got[$line]"; done`)
	term, seen := attach(t, h)
	for _, message := range []string{"yes", "-first task; now;", "second task"} {
		if err := term.Submit(t.Context(), message); err != nil {
			t.Fatal(err)
		}
		seen.waitFor(t, "got["+message+"]")
	}
	all, err := h.List(t.Context())
	if err != nil || len(all) != 1 {
		t.Fatalf("%+v %v", all, err)
	}
	s := all[0].Signals
	if s.Title != "Fix a | b" || s.Task != "-first task; now;" || s.Program == "" || time.Since(s.LastOutput) > 5*time.Second {
		t.Fatalf("%+v", s)
	}
}

func TestSizeFollowsTheViewerInUse(t *testing.T) {
	for _, repaints := range []bool{true, false} {
		h := testHost(t)
		spec := session.Spec{Name: "urca-x-1", HarnessID: "x", Project: t.TempDir(), RepaintsScreen: repaints,
			Command: []string{"/bin/sh", "-c", `echo old; exec cat`}}
		if err := h.Start(t.Context(), spec); err != nil {
			t.Fatal(err)
		}
		mac, seen := attach(t, h)
		seen.waitFor(t, "old")
		phone, err := h.Attach(t.Context(), "urca-x-1", 40, 30)
		if err != nil {
			t.Fatal(err)
		}
		look := func() string {
			out, err := h.run(t.Context(), nil, "display-message", "-p", "-t", paneOf("urca-x-1"), "#{window_width}x#{window_height}",
				";", "capture-pane", "-p", "-t", paneOf("urca-x-1"))
			if err != nil {
				t.Fatal(err)
			}
			return out
		}
		now := look()
		if !strings.HasPrefix(now, "40x30") || strings.Contains(now, "old") == repaints {
			t.Fatalf("repaints=%v, on the phone: %q", repaints, now)
		}
		if err := mac.Resize(90, 25); err != nil || !strings.HasPrefix(look(), "40x30") {
			t.Fatalf("a viewer in the background changed the size: %v", err)
		}
		if err := mac.Use(t.Context()); err != nil || !strings.HasPrefix(look(), "90x25") {
			t.Fatalf("back on the Mac: %v %q", err, look())
		}
		_ = phone.Close()
		_ = h.Stop(t.Context(), "urca-x-1")
	}
}

func TestStartsOnALongMessage(t *testing.T) {
	h := testHost(t)
	message := "-fix #{pane_id} \"$HOME\" 'now'\nשלום " + strings.Repeat("x", 7900) + ";"
	spec := session.Spec{Name: "urca-x-1", HarnessID: "x", Project: t.TempDir(), Task: "-fix; it;",
		Command: []string{"/bin/sh", "-c", `printf '%s' "$1" > message; sleep 60`, "sh", message}}
	if err := h.Start(t.Context(), spec); err != nil {
		t.Fatal(err)
	}
	var got []byte
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline) && string(got) != message; time.Sleep(20 * time.Millisecond) {
		got, _ = os.ReadFile(filepath.Join(spec.Project, "message"))
	}
	if string(got) != message {
		t.Errorf("got %.80q, %d bytes", got, len(got))
	}
	if all, err := h.List(t.Context()); err != nil || all[0].Signals.Task != spec.Task {
		t.Errorf("%+v %v", all, err)
	}
}

func TestStartsALongCommand(t *testing.T) {
	h := testHost(t)
	out := filepath.Join(t.TempDir(), "out")
	long := strings.Repeat("it's $HOME \"x\"\n", 2000)
	spec := session.Spec{Name: "urca-x-1", HarnessID: "x", Project: t.TempDir(), Env: []string{"TOLD=" + long},
		Command: []string{"/bin/sh", "-c", `printf %s "$TOLD$1" > "$0.new"; mv "$0.new" "$0"; exec sleep 60`, out, long}}
	if err := h.Start(t.Context(), spec); err != nil {
		t.Fatal(err)
	}
	var got []byte
	for range 100 {
		if got, _ = os.ReadFile(out); got != nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if string(got) != long+long {
		t.Errorf("got %d bytes, want %d", len(got), 2*len(long))
	}
	if left, _ := filepath.Glob(filepath.Join(h.stateDir, "start-*")); len(left) != 0 {
		t.Errorf("left %q", left)
	}
}
