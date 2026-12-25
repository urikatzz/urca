package recent

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRemembersTheLastStart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "runs.json")
	if runs, err := NewFile(path).LastRuns(); err != nil || len(runs) != 0 {
		t.Fatalf("%v %v", runs, err)
	}
	first := time.Date(2026, 12, 25, 0, 12, 0, 0, time.UTC)
	for _, at := range []time.Time{first, first.Add(time.Hour)} {
		if err := NewFile(path).Started("/a", at); err != nil {
			t.Fatal(err)
		}
	}
	if err := NewFile(path).Started("/b", first); err != nil {
		t.Fatal(err)
	}
	runs, err := NewFile(path).LastRuns()
	if err != nil || len(runs) != 2 || !runs["/a"].Equal(first.Add(time.Hour)) || !runs["/b"].Equal(first) {
		t.Fatalf("%v %v", runs, err)
	}
}

func TestKeepsAFileItCannotRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runs.json")
	if err := os.WriteFile(path, []byte("{oops"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := NewFile(path).Started("/a", time.Now()); err == nil {
		t.Error("wrote over a broken file")
	}
	if data, _ := os.ReadFile(path); string(data) != "{oops" {
		t.Errorf("changed it to %q", data)
	}
}
