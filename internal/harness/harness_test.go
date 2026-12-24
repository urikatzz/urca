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

func TestStartOn(t *testing.T) {
	h := Harness{Command: "x", Args: []string{"-a"}, FirstMessage: []string{"--", "{}"}}
	for message, want := range map[string][]string{
		"": {"x", "-a"}, "-fix {}": {"x", "-a", "--", "-fix {}"}, "@a.txt sum up": {"x", "-a", "--", " @a.txt sum up"},
	} {
		if got := h.StartOn(message); !slices.Equal(got, want) {
			t.Errorf("%q: %q", message, got)
		}
	}
	if _, err := NewRegistry([]Harness{{ID: "x", Command: "x", FirstMessage: []string{"--prompt"}}}); err == nil {
		t.Error("accepted firstMessage without a place for the message")
	}
}
