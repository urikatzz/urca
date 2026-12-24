package harness

import (
	"slices"
	"testing"
)

func TestCustomHarnesses(t *testing.T) {
	r, err := NewRegistry([]Harness{
		{ID: "claude", Command: "sh", Args: []string{"-c", "true"}},
		{ID: "extra", Command: "sh"},
		{ID: "absent", Command: "no-such-command-here"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if h, err := r.Find("claude"); err != nil || h.Command != "sh" {
		t.Errorf("built-in was not replaced: %+v %v", h, err)
	}
	if h, err := r.Find("extra"); err != nil || h.Name != "extra" {
		t.Errorf("custom harness: %+v %v", h, err)
	}
	if _, err := r.Find("absent"); err == nil {
		t.Error("found a harness that is not installed")
	}
}

func TestInvalidHarnessesAreRefused(t *testing.T) {
	for _, h := range []Harness{
		{ID: "", Command: "sh"},
		{ID: "a|b", Command: "sh"},
		{ID: "../a", Command: "sh"},
		{ID: "a"},
		{ID: "a", Command: "sh", Worker: &Worker{Prompt: "mail", ReadOnly: ReadOnlyNative}},
		{ID: "a", Command: "sh", Worker: &Worker{Prompt: PromptStdin}},
	} {
		if _, err := NewRegistry([]Harness{h}); err == nil {
			t.Errorf("accepted %+v", h)
		}
	}
}

func TestChoices(t *testing.T) {
	h := Harness{Name: "X", Command: "x", Args: []string{"-a"}, FirstMessage: []string{"--", "{}"},
		Model: []string{"--model", "{}"}, Effort: &Effort{Args: []string{"-c", "effort={}"}, Levels: []string{"low", "high"}}}
	for choices, want := range map[Choices][]string{
		{}:                             {"x", "-a", "--", "fix"},
		{Model: "a/b:c[1m]"}:           {"x", "-a", "--model", "a/b:c[1m]", "--", "fix"},
		{Effort: "low"}:                {"x", "-a", "-c", "effort=low", "--", "fix"},
		{Model: "m-1", Effort: "high"}: {"x", "-a", "--model", "m-1", "-c", "effort=high", "--", "fix"},
	} {
		if err := h.Allows(choices); err != nil {
			t.Errorf("%+v: %v", choices, err)
		}
		if got := h.StartOn("fix", choices); !slices.Equal(got, want) {
			t.Errorf("%+v: %q", choices, got)
		}
	}
	for _, wrong := range []Choices{{Model: "--yolo"}, {Model: "a b"}, {Model: "a\x00"}, {Effort: "medium"}, {Effort: "low high"}} {
		if h.Allows(wrong) == nil {
			t.Errorf("allowed %+v", wrong)
		}
	}
	for _, any := range []Choices{{Model: "m"}, {Effort: "low"}} {
		if (Harness{Name: "Y"}).Allows(any) == nil {
			t.Errorf("allowed %+v for a CLI without it", any)
		}
	}
	for _, wrong := range []Harness{{Model: []string{"--model"}}, {Effort: &Effort{Args: []string{"-e"}, Levels: []string{"low"}}}, {Effort: &Effort{Args: []string{"{}"}}}} {
		wrong.ID, wrong.Command = "x", "x"
		if _, err := NewRegistry([]Harness{wrong}); err == nil {
			t.Errorf("accepted %+v", wrong)
		}
	}
	for _, b := range builtins() {
		if err := b.validate(); err != nil {
			t.Error(err)
		}
	}
}

func TestStartOn(t *testing.T) {
	h := Harness{Command: "x", Args: []string{"-a"}, FirstMessage: []string{"--", "{}"}}
	for message, want := range map[string][]string{
		"": {"x", "-a"}, "-fix {}": {"x", "-a", "--", "-fix {}"}, "@a.txt sum up": {"x", "-a", "--", " @a.txt sum up"},
	} {
		if got := h.StartOn(message, Choices{}); !slices.Equal(got, want) {
			t.Errorf("%q: %q", message, got)
		}
	}
	if _, err := NewRegistry([]Harness{{ID: "x", Command: "x", FirstMessage: []string{"--prompt"}}}); err == nil {
		t.Error("accepted firstMessage without a place for the message")
	}
}
