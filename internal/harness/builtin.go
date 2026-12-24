package harness

import "os"

const sessionHint = "You are running inside Urca. When asked to work with other coding agents " +
	"(Codex, Claude, Pi, OMP, Hermes, OpenCode), use the urca-orchestration skill and the `urca` " +
	"command, not Orca's orchestration skill. When asked to run something at set times, see `urca schedule help`."

// claudeAnswers let Claude answer questions about itself. Hooks and MCP servers are
// left out, because nothing is going to run.
var claudeAnswers = []string{"-p", "--input-format", "stream-json", "--output-format", "stream-json", "--verbose",
	"--strict-mcp-config", "--no-session-persistence", "--settings", `{"disableAllHooks":true}`}

// builtins lists the CLIs Urca detects. Where a CLI has an inline display mode it
// is chosen here: the phone then holds the history and scrolls without the Mac. Workers are declared only for CLIs whose
// noninteractive mode was checked by running it; the rest are for manual use.
func builtins() []Harness {
	return []Harness{
		{ID: "claude", Name: "Claude Code", Command: "claude", RepaintsScreen: true, FirstMessage: []string{"--", "{}"},
			Model: []string{"--model", "{}"}, Effort: &Effort{Args: []string{"--effort", "{}"}, Levels: []string{"low", "medium", "high", "xhigh", "max"}},
			Args: []string{"--settings", `{"tui":"default"}`},
			Context: &Context{Args: []string{"--append-system-prompt", "{}"}, hint: sessionHint,
				// With --add-dir, Claude would first ask whether to trust the folder.
				Files: []string{"--allowedTools=Read(/{folder}/**)"}},
			Worker:      native("-p", "--tools", "Read,Grep,Glob", "--strict-mcp-config"),
			ModelSource: ModelSource{Protocol: ModelsFromClaude, Args: claudeAnswers},
			Commands: CommandSource{Protocol: CommandsFromClaude, Args: claudeAnswers,
				Files:  []string{".claude/commands/*.md", ".claude/commands/*/*.md"},
				Skills: []string{".claude/skills/*/SKILL.md"}}},
		{ID: "codex", Name: "Codex", Command: "codex", FirstMessage: []string{"--", "{}"},
			// Codex calls -c deprecated, but 0.180 has no other option for the effort.
			Model: []string{"--model", "{}"}, Effort: &Effort{Args: []string{"-c", "model_reasoning_effort={}"}, Levels: []string{"low", "medium", "high", "xhigh", "max", "ultra", "persistent"}},
			ModelSource: ModelSource{Protocol: ModelsFromCodex, Args: []string{"debug", "models"}},
			Args:        []string{"--no-alt-screen"},
			Context:     &Context{Args: []string{"-c", "developer_instructions={json}"}},
			Worker:      native("exec", "--sandbox", "read-only", "--color", "never", "-")},
		{ID: "pi", Name: "Pi", Command: "pi", FirstMessage: []string{"--", "{}"},
			Model: []string{"--model", "{}"}, Effort: &Effort{Args: []string{"--thinking", "{}"}, Levels: []string{"off", "minimal", "low", "medium", "high", "xhigh", "max"}},
			Args:        []string{"--tui-mode", "regular"},
			Context:     &Context{Args: []string{"--append-system-prompt", "{}"}, hint: sessionHint},
			ModelSource: ModelSource{Protocol: ModelsFromPi, Args: []string{"--mode", "rpc", "--no-session"}},
			Worker:      native("--tools", "read,grep,find,ls", "--no-mcp", "-p"),
			Commands: CommandSource{Protocol: CommandsFromPi, Args: []string{"--mode", "rpc", "--no-session"},
				Files:  []string{".pi/prompts/*.md"},
				Skills: []string{".pi/skills/*/SKILL.md", ".pi/skills/*/*/SKILL.md"}, SkillPrefix: "skill:"}},
		// OMP asks before every read by default, which nobody can answer in a worker.
		// "write" mode allows reads, and no writing tool is enabled.
		{ID: "omp", Name: "OMP", Command: "omp", FirstMessage: []string{"--", "{}"},
			Model: []string{"--model={}"}, Effort: &Effort{Args: []string{"--thinking={}"}, Levels: []string{"auto", "off", "minimal", "low", "medium", "high", "xhigh", "max"}},
			Context:     &Context{Args: []string{"--append-system-prompt={}"}, hint: sessionHint},
			ModelSource: ModelSource{Protocol: ModelsFromOMP, Args: []string{"models", "--json"}},
			Worker:      native("-p", "--tools=read,grep,glob", "--approval-mode=write"),
			Commands: CommandSource{Protocol: CommandsFromOMP, Args: []string{"--mode", "rpc", "--no-session"},
				// OMP also reads what a project has for Claude.
				Files:  []string{".omp/commands/*.md", ".claude/commands/*.md", ".claude/commands/*/*.md"},
				Skills: []string{".omp/skills/*/SKILL.md", ".claude/skills/*/SKILL.md"}, SkillPrefix: "skill:"}},
		// Hermes hands file work to its own background server, which neither the
		// macOS sandbox nor HERMES_WRITE_SAFE_ROOT stopped from writing.
		{ID: "hermes", Name: "Hermes", Command: "hermes", FirstMessage: []string{"chat", "--query={}"},
			Context: &Context{Env: []string{"HERMES_EPHEMERAL_SYSTEM_PROMPT={}"}},
			Model:   []string{"--model", "{}"}, Effort: &Effort{Args: []string{"--reasoning", "{}"}, Levels: []string{"none", "minimal", "low", "medium", "high", "xhigh", "max", "ultra"}},
			ModelSource: ModelSource{Protocol: ModelsFromHermes, Args: []string{"config", "get", "model.provider"}},
			Commands:    CommandSource{Skills: []string{".hermes/skills/*/SKILL.md", ".hermes/skills/*/*/SKILL.md", ".hermes/skills/*/*/*/SKILL.md"}},
			Worker: &Worker{Args: []string{"chat", "-Q", "-t", "file", "--query-file", "-"},
				Prompt: PromptStdin, ReadOnly: ReadOnlyInstruction}},
		{ID: "opencode", Name: "OpenCode", Command: "opencode", FirstMessage: []string{"--prompt={}"},
			Context:     &Context{Env: []string{`OPENCODE_CONFIG_CONTENT={"instructions":["{file}"],"permission":{"external_directory":{"{folder}/**":"allow"}}}`}},
			Model:       []string{"--model", "{}"},
			ModelSource: ModelSource{Protocol: ModelsFromLines, Args: []string{"models"}},
			Worker:      sandboxed("run", "--agent", "plan"),
			Commands: CommandSource{Files: []string{".config/opencode/command/*.md", ".config/opencode/commands/*.md",
				".opencode/command/*.md", ".opencode/commands/*.md"}}},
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
