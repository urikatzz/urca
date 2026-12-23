// Package env prepares the environment handed to coding CLIs.
package env

import (
	"os"
	"path/filepath"
	"strings"
)

// WorkerMarker is set for delegated workers so that they cannot delegate again.
const WorkerMarker = "URCA_WORKER"

// SessionMarker tells an agent which Urca session it runs in.
const SessionMarker = "URCA_SESSION"

// Variables that describe the agent session Urca itself was started from. A
// nested CLI that inherits them would act as a child of that session.
var parentSessionPrefixes = []string{
	"ORCA_", "TMUX", "CLAUDECODE=", "CLAUDE_PID=", "CLAUDE_EFFORT=", "AI_AGENT=",
	"CLAUDE_CODE_ENTRYPOINT=", "CLAUDE_CODE_SESSION_", "CLAUDE_CODE_CHILD_",
	"CLAUDE_CODE_MESSAGING_", "CLAUDE_CODE_EXECPATH=", "CLAUDE_CODE_PLUGIN_DIRS=",
	"CLAUDE_CODE_STARTER_", SessionMarker + "=",
}

// Clean returns the current environment without the parent agent session.
func Clean() []string {
	return clean(os.Environ())
}

func clean(vars []string) []string {
	kept := make([]string, 0, len(vars))
	for _, v := range vars {
		if !belongsToParentSession(v) {
			kept = append(kept, v)
		}
	}
	return kept
}

func belongsToParentSession(v string) bool {
	for _, p := range parentSessionPrefixes {
		if strings.HasPrefix(v, p) {
			return true
		}
	}
	// Orca points Codex at an account folder of its own; use the owner's login instead.
	return strings.HasPrefix(v, "CODEX_HOME=") && strings.Contains(v, "/orca/")
}

// PathWithUrca puts the running urca binary first on PATH so agents can call it.
func PathWithUrca() string {
	exe, err := os.Executable()
	if err != nil {
		return os.Getenv("PATH")
	}
	return filepath.Dir(exe) + string(os.PathListSeparator) + os.Getenv("PATH")
}
