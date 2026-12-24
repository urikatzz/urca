package schedule

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"urca/internal/harness"
	"urca/internal/session"
)

type fakeSessions struct {
	open     []session.Session
	launched []session.Order
	err      error
}

func (f *fakeSessions) List(context.Context) ([]session.Session, error) { return f.open, nil }
func (f *fakeSessions) Launch(_ context.Context, o session.Order) (session.Session, error) {
	if f.err != nil {
		return session.Session{}, f.err
	}
	f.launched = append(f.launched, o)
	s := session.Session{Name: fmt.Sprintf("s%d", len(f.launched))}
	f.open = append(f.open, s)
	return s, nil
}

type anyOrder struct{}

func (anyOrder) Check(session.Order) error { return nil }

type fixture struct {
	*testing.T
	book     *Book
	runner   *Runner
	sessions *fakeSessions
	id       string
	due      time.Time
}

func setUp(t *testing.T) *fixture {
	t.Helper()
	store, sessions := NewFile(filepath.Join(t.TempDir(), "state", "schedules.json")), &fakeSessions{}
	f := &fixture{T: t, book: NewBook(store, anyOrder{}), runner: NewRunner(store, sessions), sessions: sessions}
	added, err := f.book.Add(Plan{HarnessID: "x", Project: "/a", NewWorktree: true, Message: " check it ", When: "Daily  09:00"})
	if err != nil {
		t.Fatal(err)
	}
	f.id, f.due = added.ID, added.Due
	return f
}

func (f *fixture) tick(now time.Time) Schedule {
	f.Helper()
	if err := f.runner.tick(f.Context(), now); err != nil {
		f.Fatal(err)
	}
	return f.read()
}

func (f *fixture) read() Schedule {
	f.Helper()
	all, err := f.book.List()
	if err != nil || len(all) != 1 {
		f.Fatalf("%+v %v", all, err)
	}
	return all[0]
}

func (f *fixture) expect(s Schedule, launched int, states ...State) {
	f.Helper()
	var got []State
	for _, r := range s.Runs {
		got = append(got, r.State)
	}
	if len(f.sessions.launched) != launched || fmt.Sprint(got) != fmt.Sprint(states) {
		f.Fatalf("launched %d, runs %+v", len(f.sessions.launched), s.Runs)
	}
}

func TestRunsOnceWhenDue(t *testing.T) {
	f := setUp(t)
	f.expect(f.tick(f.due.Add(-time.Second)), 0)
	s := f.tick(f.due)
	f.expect(s, 1, Started)
	want := session.Order{HarnessID: "x", Project: "/a", NewWorktree: true, Message: "check it"}
	if f.sessions.launched[0] != want || s.Runs[0].Session != "s1" || s.Due.Sub(f.due) < 22*time.Hour {
		t.Fatalf("%+v %+v", f.sessions.launched, s)
	}
	f.expect(f.tick(f.due.Add(5*time.Second)), 1, Started)
}

func TestCatchesUpOnceUnlessItIsTooLate(t *testing.T) {
	f := setUp(t)
	f.expect(f.tick(f.due.Add(11*time.Hour)), 1, Started)
	f = setUp(t)
	f.expect(f.tick(f.due.Add(80*time.Hour)), 0, Skipped)
	if s := f.read(); s.Due.Before(f.due.Add(80 * time.Hour)) {
		t.Errorf("due in the past: %v", s.Due)
	}
}

func TestPauseAndRunNow(t *testing.T) {
	f := setUp(t)
	if err := f.book.Pause(f.id, true); err != nil {
		t.Fatal(err)
	}
	f.expect(f.tick(f.due.Add(time.Minute)), 0)
	if err := f.book.Request(f.id); err != nil {
		t.Fatal(err)
	}
	s := f.tick(f.due.Add(time.Minute))
	f.expect(s, 1, Started)
	if !s.Paused || !s.Due.IsZero() || s.Requested {
		t.Errorf("%+v", s)
	}
	if err := f.book.Pause(f.id, false); err != nil {
		t.Fatal(err)
	}
	if s := f.read(); s.Paused || !s.Due.After(time.Now()) {
		t.Errorf("%+v", s)
	}
}

func TestSkipsWhileEarlierRunsAreInTheWay(t *testing.T) {
	f := setUp(t)
	now := f.due
	next := func() Schedule {
		now = now.Add(time.Minute)
		if err := f.book.Request(f.id); err != nil {
			t.Fatal(err)
		}
		return f.tick(now)
	}
	next()
	f.sessions.open[0].Working = true
	f.expect(next(), 1, Skipped, Started)
	f.expect(next(), 1, Skipped, Started) // The same reason takes one line.
	f.sessions.open[0].Working = false
	for range maxOpen - 1 {
		next()
	}
	s := next()
	if len(f.sessions.launched) != maxOpen || s.Runs[0].State != Skipped || !strings.Contains(s.Runs[0].Note, "still open") {
		t.Fatalf("%d %+v", len(f.sessions.launched), s.Runs)
	}
	f.sessions.open = f.sessions.open[1:]
	if s := next(); s.Runs[0].State != Started {
		t.Errorf("%+v", s.Runs[0])
	}
}

func TestFailuresAreWrittenDown(t *testing.T) {
	f := setUp(t)
	f.sessions.err = errors.New("no such folder")
	s := f.tick(f.due)
	f.expect(s, 0, Failed)
	if s.Runs[0].Note != "no such folder" {
		t.Errorf("%+v", s.Runs[0])
	}
	// The server stopped between writing the run down and starting it.
	if _, err := f.runner.claim(s.Due); err != nil {
		t.Fatal(err)
	}
	f.expect(f.read(), 0, Starting, Failed)
	if err := f.runner.closeInterrupted(); err != nil {
		t.Fatal(err)
	}
	f.expect(f.read(), 0, Failed, Failed)
}

func TestPlansAreChecked(t *testing.T) {
	f := setUp(t)
	for _, p := range []Plan{{Message: " ", When: "hourly"}, {Message: "x", When: "never"}, {Message: strings.Repeat("x", maxMessage+1), When: "hourly"}} {
		var refusal session.Refusal
		if _, err := f.book.Add(p); !errors.As(err, &refusal) {
			t.Errorf("%.20q: %v", p.Message, err)
		}
		if err := f.book.Edit(f.id, p); !errors.As(err, &refusal) {
			t.Errorf("%.20q: %v", p.Message, err)
		}
	}
	if err := f.book.Remove("other"); err == nil {
		t.Error("removed an unknown schedule")
	}
	if err := f.book.Remove(f.id); err != nil {
		t.Fatal(err)
	}
	if all, _ := f.book.List(); len(all) != 0 {
		t.Errorf("%+v", all)
	}
}

func TestChoicesReachTheSession(t *testing.T) {
	store := NewFile(filepath.Join(t.TempDir(), "schedules.json"))
	want := harness.Choices{Model: "gpt-6.1-sol", Effort: "low"}
	if _, err := NewBook(store, anyOrder{}).Add(Plan{Message: "x", When: "hourly", Choices: harness.Choices{Model: " gpt-6.1-sol ", Effort: "Low"}}); err != nil {
		t.Fatal(err)
	}
	saved, err := store.Load()
	if err != nil || len(saved) != 1 || saved[0].order().Choices != want {
		t.Fatalf("%+v %v", saved, err)
	}
}

func TestTwoProcessesDoNotLoseChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "schedules.json")
	var all sync.WaitGroup
	for range 20 {
		all.Go(func() {
			// Each has its own store, as the server and the command do.
			if _, err := NewBook(NewFile(path), anyOrder{}).Add(Plan{Message: "x", When: "hourly"}); err != nil {
				t.Error(err)
			}
		})
	}
	all.Wait()
	if saved, err := NewFile(path).Load(); err != nil || len(saved) != 20 {
		t.Fatalf("%d %v", len(saved), err)
	}
}
