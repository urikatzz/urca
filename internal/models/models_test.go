package models

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"urca/internal/harness"
)

type installed struct{ all []harness.Harness }

func (i installed) Find(id string) (harness.Harness, error) {
	for _, h := range i.all {
		if h.ID == id {
			return h, nil
		}
	}
	return harness.Harness{}, errors.New("not installed")
}

// builtin returns a built-in harness whose CLI is a script.
func builtin(t *testing.T, id, script string) (h harness.Harness, starts string) {
	t.Helper()
	dir := t.TempDir()
	starts = filepath.Join(dir, "starts")
	path := filepath.Join(dir, id)
	if err := os.WriteFile(path, []byte("#!/bin/sh\necho \"$@\" >> '"+starts+"'\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":/usr/bin:/bin")
	registry, err := harness.NewRegistry(nil)
	if err != nil {
		t.Fatal(err)
	}
	h, err = registry.Find(id)
	if err != nil {
		t.Fatal(err)
	}
	h.Command = path
	return h, starts
}

func print(text string) string { return "cat <<'EOF'\n" + text + "\nEOF\n" }

func TestEachAgentsAnswer(t *testing.T) {
	keepsRunning := "read -r line\necho noise\n"
	for id, test := range map[string]struct {
		script string
		want   []Model
	}{
		"claude": {keepsRunning + print(`{"type":"control_response","response":{"response":{"models":[{"value":"default","displayName":"Default"},`+
			`{"value":"opus","displayName":"Opus","supportedEffortLevels":["low","max"]},{"value":"old","displayName":"Old"}]}}}`) + "sleep 30\n",
			[]Model{{"opus", "Opus", []string{"low", "max"}}, {"old", "Old", []string{}}}},
		"pi": {keepsRunning + print(`{"id":"models","data":{"models":[{"provider":"a","id":"b/c","name":"C","reasoning":true,"thinkingLevelMap":{"off":null,"max":"max"}},`+
			`{"provider":"a","id":"d","name":"D","reasoning":false}]}}`) + "sleep 30\n",
			[]Model{{"a/b/c", "C", []string{"minimal", "low", "medium", "high", "max"}}, {"a/d", "D", []string{}}}},
		"codex": {print(`{"models":[{"slug":"big","display_name":"Big","visibility":"list","supported_reasoning_levels":[{"effort":"low"},{"effort":"persistent"},{"effort":"unknown"}]},` +
			`{"slug":"secret","visibility":"hide"}]}`),
			[]Model{{"big", "Big", []string{"low", "persistent"}}}},
		"omp": {print(`{"models":[{"selector":"a/b","name":"B","thinking":["low"]},{"selector":"a/c","name":"C","thinking":null}]}`),
			[]Model{{"a/b", "B", []string{"auto", "off", "low"}}, {"a/c", "C", []string{}}}},
		"opencode": {print("a/b\nc/d"), []Model{{"a/b", "a/b", nil}, {"c/d", "c/d", nil}}},
	} {
		t.Run(id, func(t *testing.T) {
			h, starts := builtin(t, id, test.script)
			c := NewCatalog(installed{[]harness.Harness{h}}, t.TempDir())
			for range 2 {
				got, err := c.List(t.Context(), id)
				if err != nil {
					t.Fatal(err)
				}
				if !slices.EqualFunc(got, test.want, func(a, b Model) bool {
					return a.ID == b.ID && a.Name == b.Name && slices.Equal(a.Efforts, b.Efforts) && (a.Efforts == nil) == (b.Efforts == nil)
				}) {
					t.Errorf("got %+v", got)
				}
			}
			if data, _ := os.ReadFile(starts); strings.Count(string(data), "\n") != 1 {
				t.Errorf("started more than once: %q", data)
			}
		})
	}
}

func TestHermesListsOnlyItsOwnProvider(t *testing.T) {
	h, _ := builtin(t, "hermes", "echo anthropic\n")
	home := t.TempDir()
	c := NewCatalog(installed{[]harness.Harness{h}}, home)
	if _, err := c.List(t.Context(), "hermes"); err == nil || !strings.Contains(err.Error(), "hermes model") {
		t.Fatalf("without a list: %v", err)
	}
	if err := os.Mkdir(filepath.Join(home, ".hermes"), 0o700); err != nil {
		t.Fatal(err)
	}
	data := `{"anthropic":{"models":["opus"],"at":1.5},"other":{"models":["x"]}}`
	if err := os.WriteFile(filepath.Join(home, ".hermes", "provider_models_cache.json"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := c.List(t.Context(), "hermes") // The failure was not kept.
	if err != nil || len(got) != 1 || got[0].ID != "opus" {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestListWithoutAskingOrAnAnswer(t *testing.T) {
	c := NewCatalog(installed{[]harness.Harness{
		{ID: "listed", Models: []string{"a", "b"}},
		{ID: "unknown", Model: []string{"{}"}},
		{ID: "broken", Name: "Broken", Command: "/usr/bin/false", ModelSource: harness.ModelSource{Protocol: harness.ModelsFromLines}},
	}}, t.TempDir())
	if got, err := c.List(t.Context(), "listed"); err != nil || len(got) != 2 || got[1].ID != "b" {
		t.Errorf("%+v %v", got, err)
	}
	if got, err := c.List(t.Context(), "unknown"); err != nil || got == nil || len(got) != 0 {
		t.Errorf("%+v %v", got, err)
	}
	for _, id := range []string{"broken", "missing"} {
		if _, err := c.List(t.Context(), id); err == nil {
			t.Errorf("%s: no error", id)
		}
	}
}
