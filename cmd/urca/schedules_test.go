package main

import (
	"testing"

	"urca/internal/harness"
	"urca/internal/schedule"
)

func TestEditKeepsChoicesOnlyForTheSameAgent(t *testing.T) {
	saved := schedule.Plan{HarnessID: "codex", When: "hourly", Choices: harness.Choices{Model: "sol", Effort: "low"}}
	for _, c := range []struct {
		args []string
		want harness.Choices
	}{
		{[]string{"--when", "daily 08:00"}, harness.Choices{Model: "sol", Effort: "low"}},
		{[]string{"--model", ""}, harness.Choices{Effort: "low"}},
		{[]string{"--agent", "claude"}, harness.Choices{}},
		{[]string{"--agent", "claude", "--model", "opus"}, harness.Choices{Model: "opus"}},
	} {
		if got, err := readPlan("edit", saved, c.args); err != nil || got.Choices != c.want {
			t.Errorf("%q: %+v %v", c.args, got.Choices, err)
		}
	}
}
