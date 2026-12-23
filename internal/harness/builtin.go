package harness

import "os"

const sessionHint = "You are running inside Urca. When asked to work with other coding agents " +
	"(Codex, Claude, Pi, OMP, Hermes, OpenCode), use the urca-orchestration skill and the `urca` " +
	"command, not Orca's orchestration skill."

// builtins lists the CLIs Urca detects. Where a CLI has an inline display mode it
// is chosen here: the phone then holds the history and scrolls without the Mac. Workers are declared only for CLIs whose
// noninteractive mode was checked by running it; the rest are for manual use.
func builtins() []Harness {
	return []Harness{
		{ID: "claude", Name: "Claude Code", Command: "claude", RepaintsScreen: true,
			Args:   []string{"--settings", `{"tui":"default"}`, "--append-system-prompt", sessionHint},
			Worker: native("-p", "--tools", "Read,Grep,Glob", "--strict-mcp-config")},
		{ID: "codex", Name: "Codex", Command: "codex",
			Args:   []string{"--no-alt-screen"},
			Worker: native("exec", "--sandbox", "read-only", "--color", "never", "-")},
		{ID: "pi", Name: "Pi", Command: "pi",
			Args:   []string{"--tui-mode", "regular", "--append-system-prompt", sessionHint},
			Worker: native("--tools", "read,grep,find,ls", "--no-mcp", "-p")},
		// OMP asks before every read by default, which nobody can answer in a worker.
		// "write" mode allows reads, and no writing tool is enabled.
		{ID: "omp", Name: "OMP", Command: "omp",
			Args:   []string{"--append-system-prompt=" + sessionHint},
			Worker: native("-p", "--tools=read,grep,glob", "--approval-mode=write")},
		// Hermes hands file work to its own background server, which neither the
		// macOS sandbox nor HERMES_WRITE_SAFE_ROOT stopped from writing.
		{ID: "hermes", Name: "Hermes", Command: "hermes",
			Worker: &Worker{Args: []string{"chat", "-Q", "-t", "file", "--query-file", "-"},
				Prompt: PromptStdin, ReadOnly: ReadOnlyInstruction}},
		{ID: "opencode", Name: "OpenCode", Command: "opencode",
			Worker: sandboxed("run", "--agent", "plan")},
		{ID: "terminal", Name: "Terminal", Command: loginShell(), Args: []string{"-l"}},
		{ID: "gemini", Name: "Gemini", Command: "gemini"},
		{ID: "cursor", Name: "Cursor Agent", Command: "cursor-agent"},
		{ID: "copilot", Name: "GitHub Copilot", Command: "copilot"},
		{ID: "amp", Name: "Amp", Command: "amp"},
		{ID: "grok", Name: "Grok", Command: "grok"},
		{ID: "goose", Name: "Goose", Command: "goose"},
		{ID: "droid", Name: "Droid", Command: "droid"},
		{ID: "qwen", Name: "Qwen Code", Command: "qwen"},
		{ID: "crush", Name: "Crush", Command: "crush"},
		{ID: "aider", Name: "Aider", Command: "aider"},
		{ID: "kimi", Name: "Kimi", Command: "kimi"},
	}
}

func loginShell() string {
	if shell := os.Getenv("SHELL"); shell != "" {
		return shell
	}
	return "/bin/zsh"
}

func native(args ...string) *Worker {
	return &Worker{Args: args, Prompt: PromptStdin, ReadOnly: ReadOnlyNative}
}

func sandboxed(args ...string) *Worker {
	return &Worker{Args: args, Prompt: PromptStdin, ReadOnly: ReadOnlySandbox}
}
