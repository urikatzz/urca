package usage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"urca/internal/harness"
)

func TestClaudeAnswer(t *testing.T) {
	if _, ok := claudeAnswer([]byte(`{"type":"control_response","response":{"request_id":"start","response":{}}}`)); ok {
		t.Fatal("took the answer to another question")
	}
	w, ok := claudeAnswer([]byte(`{"type":"control_response","response":{"request_id":"usage","response":{"rate_limits":{` +
		`"five_hour":{"utilization":2,"resets_at":"2026-12-23T22:10:00+00:00"},"seven_day":{"utilization":71,"resets_at":null},"seven_day_opus":null}}}}`))
	if !ok || len(w) != 2 || w[0].Minutes != 300 || w[0].ResetsAt.Hour() != 22 || w[1].UsedPercent != 71 || !w[1].ResetsAt.IsZero() {
		t.Fatalf("%+v", w)
	}
}

func TestCodexAnswer(t *testing.T) {
	w, ok := codexAnswer([]byte(`{"id":"usage","result":{"rateLimits":{"primary":{"usedPercent":100,"windowDurationMins":300,"resetsAt":1798062165},"secondary":null}}}`))
	if !ok || len(w) != 1 || w[0].UsedPercent != 100 || w[0].ResetsAt.Unix() != 1798062165 {
		t.Fatalf("%+v", w)
	}
}

type installed []harness.Harness

func (i installed) Installed() []harness.Harness { return i }

func TestReadKeepsTheAnswerAndShowsFailures(t *testing.T) {
	dir := t.TempDir()
	starts, path := filepath.Join(dir, "starts"), filepath.Join(dir, "codex")
	text := "#!/bin/sh\necho x >> '" + starts + "'\necho '{\"id\":\"usage\",\"result\":{\"rateLimits\":{\"primary\":{\"usedPercent\":40,\"windowDurationMins\":300}}}}'\nsleep 30\n"
	if err := os.WriteFile(path, []byte(text), 0o700); err != nil {
		t.Fatal(err)
	}
	m := NewMeter(installed{{ID: "codex", Command: path}, {ID: "claude", Command: "/usr/bin/true"}}, dir)
	start := time.Now()
	for range 2 {
		got := m.Read(t.Context())
		if len(got) != 2 || got[0].Harness != "claude" || len(got[0].Windows) != 0 || got[1].Windows[0].UsedPercent != 40 {
			t.Fatalf("%+v", got)
		}
	}
	if data, _ := os.ReadFile(starts); string(data) != "x\n" || time.Since(start) > 5*time.Second {
		t.Errorf("starts %q in %v", data, time.Since(start))
	}
	if got := NewMeter(installed{}, dir).Read(t.Context()); got == nil || len(got) != 0 {
		t.Errorf("%v", got)
	}
}
