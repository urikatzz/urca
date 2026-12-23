package env

import (
	"slices"
	"testing"
)

func TestCleanDropsOnlyTheParentSession(t *testing.T) {
	got := clean([]string{
		"PATH=/bin", "ORCA_PANE_KEY=x", "CLAUDECODE=1", "CLAUDE_CODE_SESSION_ID=x", "TMUX=x",
		"CODEX_HOME=/Users/me/Library/Application Support/orca/codex", "CLAUDE_CODE_OAUTH_TOKEN=keep",
	})
	if want := []string{"PATH=/bin", "CLAUDE_CODE_OAUTH_TOKEN=keep"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if own := []string{"CODEX_HOME=/Users/me/.codex-work"}; !slices.Equal(clean(own), own) {
		t.Fatal("the owner's own CODEX_HOME was dropped")
	}
}
