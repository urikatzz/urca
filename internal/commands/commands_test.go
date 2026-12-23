package commands

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"urca/internal/harness"
)

type one struct{ h harness.Harness }

func (o one) Find(id string) (harness.Harness, error) {
	if id != o.h.ID {
		return harness.Harness{}, errors.New("not installed")
	}
	return o.h, nil
}

func find(t *testing.T, all []Command, name string) Command {
	t.Helper()
	i := slices.IndexFunc(all, func(c Command) bool { return c.Name == name })
	if i < 0 {
		t.Fatalf("/%s is missing", name)
	}
	return all[i]
}

// script returns a CLI that logs each start and answers like the real one.
func script(t *testing.T, answer string) (path, starts string) {
	t.Helper()
	dir := t.TempDir()
	path, starts = filepath.Join(dir, "cli"), filepath.Join(dir, "starts")
	text := "#!/bin/sh\necho x >> '" + starts + "'\nread -r line\necho noise\ncat <<'EOF'\n" + answer + "\nEOF\nsleep 30\n"
	if err := os.WriteFile(path, []byte(text), 0o700); err != nil {
		t.Fatal(err)
	}
	return path, starts
}

func TestListJoinsReportedAndBuiltinCommands(t *testing.T) {
	path, starts := script(t, `{"type":"control_response","response":{"response":{"commands":[`+
		`{"name":"my-skill","description":"Mine  is\nlong `+strings.Repeat("x", 300)+`"},{"name":"_hidden"},`+
		`{"name":"effort","description":"New text","argumentHint":"<low|high>"}]}}}`)
	c := NewCatalog(one{harness.Harness{ID: "claude", Command: path,
		Commands: harness.CommandSource{Protocol: harness.CommandsFromClaude}}}, t.TempDir())
	folder := t.TempDir()
	all := c.List(t.Context(), "claude", folder)
	if d := find(t, all, "my-skill").Description; !strings.HasPrefix(d, "Mine is long") || len([]rune(d)) != maxDescription {
		t.Errorf("description: %q", d)
	}
	if e := find(t, all, "effort"); e.Description != "New text" || len(e.Options) != 2 || e.Options[1].Name != "high" {
		t.Errorf("%+v", e)
	}
	find(t, all, "add-dir") // Claude does not report this one.
	if slices.ContainsFunc(all, func(c Command) bool { return c.Name == "_hidden" }) {
		t.Error("shows an internal command")
	}
	c.List(t.Context(), "claude", folder)
	if data, _ := os.ReadFile(starts); string(data) != "x\n" {
		t.Errorf("the CLI was started again: %q", data)
	}
}

func TestListWithoutAnAnswerStillHasBuiltins(t *testing.T) {
	c := NewCatalog(one{harness.Harness{ID: "pi", Command: "/usr/bin/true",
		Commands: harness.CommandSource{Protocol: harness.CommandsFromPi}}}, t.TempDir())
	find(t, c.List(t.Context(), "pi", t.TempDir()), "model")
	if all := c.List(t.Context(), "other", t.TempDir()); all == nil || len(all) != 0 {
		t.Errorf("%v", all)
	}
}

func TestOMPOptions(t *testing.T) {
	all, ok := rpcAnswer([]byte(`{"id":"commands","data":{"commands":[{"name":"x","input":{"hint":"[a]"},"subcommands":[{"name":"on","description":"d"}]}]}}`))
	if !ok || all[0].Hint != "[a]" || all[0].Options[0] != (Option{"on", "d"}) {
		t.Fatalf("%+v", all)
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestFilesAndSkills(t *testing.T) {
	home, project := t.TempDir(), t.TempDir()
	write(t, filepath.Join(home, "skills/a/SKILL.md"), "---\nname: My_Skill\ndescription: \"Does: things\"\n---\nname: no\n")
	write(t, filepath.Join(project, "cmd/ship.md"), "---\ndescription: Ship it\n---\n")
	write(t, filepath.Join(project, "cmd/sub/deep.md"), "no front matter")
	if err := syscall.Mkfifo(filepath.Join(project, "cmd/pipe.md"), 0o600); err != nil {
		t.Fatal(err)
	}
	c := NewCatalog(one{harness.Harness{ID: "x", Commands: harness.CommandSource{
		Files: []string{"cmd/*.md", "cmd/*/*.md"}, Skills: []string{"skills/*/SKILL.md"}, SkillPrefix: "skill:"}}}, home)
	all := c.List(t.Context(), "x", project)
	if len(all) != 3 || find(t, all, "skill:my-skill").Description != "Does: things" || find(t, all, "ship").Description != "Ship it" {
		t.Fatalf("%+v", all)
	}
	find(t, all, "sub:deep")
}

// A CLI that starts in a project may run code from it, so it must not start there.
func TestCLIIsNeverStartedInTheProject(t *testing.T) {
	home, project := t.TempDir(), t.TempDir()
	path := filepath.Join(t.TempDir(), "cli")
	write(t, path, "#!/bin/sh\npwd > '"+filepath.Join(home, "where")+"'\necho '{\"id\":\"commands\",\"data\":{\"commands\":[{\"name\":\"asked\"}]}}'\nsleep 30\n")
	if err := os.Chmod(path, 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(project, "cmd/mine.md"), "x")
	c := NewCatalog(one{harness.Harness{ID: "pi", Command: path, Commands: harness.CommandSource{
		Protocol: harness.CommandsFromPi, Files: []string{"cmd/*.md"}}}}, home)
	all := c.List(t.Context(), "pi", project)
	find(t, all, "asked")
	find(t, all, "mine")
	where, _ := os.ReadFile(filepath.Join(home, "where"))
	real, _ := filepath.EvalSymlinks(home)
	if got := strings.TrimSpace(string(where)); got != home && got != real {
		t.Errorf("started in %q", got)
	}
}

func TestOptionsIn(t *testing.T) {
	for hint, want := range map[string]int{"<low|high>": 2, "[on|off] [x]": 2, "<model>": 0, "[--a|--b": 0, "[<a>|<b>]": 0, "": 0} {
		if got := optionsIn(hint); len(got) != want {
			t.Errorf("%q: %v", hint, got)
		}
	}
}
