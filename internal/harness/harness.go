// Package harness describes the coding CLIs Urca can start.
package harness

import (
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"strings"
)

// PromptMode is how a worker CLI receives its prompt.
type PromptMode string

const (
	PromptStdin    PromptMode = "stdin"
	PromptArgument PromptMode = "argument"
)

// ReadOnlyMode is what stops a worker from editing the project.
type ReadOnlyMode string

const (
	// ReadOnlyNative relies on the CLI's own flags, which are part of Worker.Args.
	ReadOnlyNative ReadOnlyMode = "native"
	// ReadOnlySandbox blocks writes to the project with the macOS sandbox.
	ReadOnlySandbox ReadOnlyMode = "sandbox"
	// ReadOnlyInstruction only asks the worker not to write. Nothing enforces it.
	ReadOnlyInstruction ReadOnlyMode = "instruction"
)

// Worker is a CLI's verified noninteractive mode.
type Worker struct {
	Args     []string     `json:"args"`
	Prompt   PromptMode   `json:"prompt"`
	ReadOnly ReadOnlyMode `json:"readOnly"`
}

// Harness is one coding CLI. A nil Worker means it is for manual use only.
type Harness struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Worker  *Worker  `json:"worker,omitempty"`
	// FirstMessage are the arguments that give the CLI a message to start on, with
	// {} in its place. A CLI without them cannot be scheduled: typing a message into
	// one that shows a question first, such as whether to trust a folder, could
	// answer that question.
	FirstMessage []string `json:"firstMessage,omitempty"`
	// Model are the arguments that choose a model, with {} in its place, and Effort
	// is how to choose how hard it thinks. Without them the CLI's own settings hold.
	Model  []string `json:"model,omitempty"`
	Effort *Effort  `json:"effort,omitempty"`
	// Models are the ids to choose from, for a CLI that cannot be asked for them.
	Models []string `json:"models,omitempty"`
	// ModelSource says how the CLI is asked for its models, if it can be.
	ModelSource ModelSource `json:"-"`
	// Context is how the CLI is told about its project, if it can be.
	Context *Context `json:"context,omitempty"`
	// RepaintsScreen is true for a CLI that draws its whole screen again when the
	// width changes.
	RepaintsScreen bool `json:"repaintsScreen,omitempty"`
	// Commands says where the CLI's slash commands can be read, if anywhere.
	Commands CommandSource `json:"-"`
}

// Effort is how a CLI is told how hard to think.
type Effort struct {
	// Args have {} in the place of the level.
	Args   []string `json:"args"`
	Levels []string `json:"levels"`
}

// Context is how a CLI is told something before its first message. In all parts,
// {} stands for the text, {json} for the text as a JSON string, {file} for a file
// with the text and {folder} for the folder with the reference files.
type Context struct {
	Args []string `json:"args,omitempty"`
	// Env are variables, written as NAME=value.
	Env []string `json:"env,omitempty"`
	// Files are arguments that let the CLI read the folder without asking.
	Files []string `json:"files,omitempty"`
	// hint is what the CLI is always told, also without a brief.
	hint string
}

// Brief is what an agent is told about its project. Either all parts are given or
// none: a permission for an empty folder name could cover every folder.
type Brief struct {
	Text, File, Folder string
}

func (b Brief) fill(args []string) []string {
	quoted := &strings.Builder{}
	json := json.NewEncoder(quoted)
	json.SetEscapeHTML(false)
	_ = json.Encode(b.Text) // A string can always be encoded.
	places := strings.NewReplacer("{}", b.Text, "{json}", strings.TrimSpace(quoted.String()), "{file}", b.File, "{folder}", b.Folder)
	filled := make([]string, len(args))
	for i, arg := range args {
		filled[i] = places.Replace(arg)
	}
	return filled
}

// tell returns the arguments and variables that give the CLI a brief.
func (h Harness) tell(b Brief) (args, env []string) {
	if h.Context == nil {
		return nil, nil
	}
	if h.Context.hint != "" {
		b.Text = strings.TrimSpace(h.Context.hint + "\n\n" + b.Text)
	}
	if b.Text == "" {
		return nil, nil
	}
	args = b.fill(h.Context.Args)
	if b.Folder != "" { // It is empty when there is only the hint.
		args = append(args, b.fill(h.Context.Files)...)
	}
	return args, b.fill(h.Context.Env)
}

// Choices replace a CLI's own settings for one session. Empty ones do not.
type Choices struct {
	Model  string `json:"model,omitempty"`
	Effort string `json:"effort,omitempty"`
}

// A model must not look like another option of the CLI.
var validModel = regexp.MustCompile(`^[^\s\pC-][^\s\pC]*$`)

// Allows reports why the CLI cannot start with these choices. Only the CLI knows
// which models there are, so an unknown one shows up when it starts.
func (h Harness) Allows(c Choices) error {
	if c.Model != "" {
		if len(h.Model) == 0 {
			return fmt.Errorf("Urca does not know how to choose a model for %s", h.Name)
		}
		if !validModel.MatchString(c.Model) {
			return fmt.Errorf("%q is not the name of a model", c.Model)
		}
	}
	if c.Effort == "" {
		return nil
	}
	if h.Effort == nil {
		return fmt.Errorf("Urca does not know how to choose the effort for %s", h.Name)
	}
	if !slices.Contains(h.Effort.Levels, c.Effort) {
		return fmt.Errorf("%s has no effort %q, only: %s", h.Name, c.Effort, strings.Join(h.Effort.Levels, ", "))
	}
	return nil
}

// Efforts are the levels to choose from, if any.
func (h Harness) Efforts() []string {
	if h.Effort == nil {
		return []string{}
	}
	return h.Effort.Levels
}

// CanStartOn reports whether the CLI can start on a message.
func (h Harness) CanStartOn() bool { return len(h.FirstMessage) > 0 }

// StartOn returns the command that starts the CLI on a message, or without one
// if it is empty, and the variables that it needs. The choices must be allowed.
func (h Harness) StartOn(message string, c Choices, b Brief) (command, env []string) {
	told, env := h.tell(b)
	command = slices.Concat([]string{h.Command}, h.Args, told)
	if c.Model != "" {
		command = append(command, fill(h.Model, c.Model)...)
	}
	if c.Effort != "" {
		command = append(command, fill(h.Effort.Args, c.Effort)...)
	}
	if message == "" {
		return command, env
	}
	if strings.HasPrefix(message, "@") {
		message = " " + message // Pi would take all of it for the name of a file.
	}
	return append(command, fill(h.FirstMessage, message)...), env
}

const place = "{}"

func fill(args []string, value string) []string {
	filled := make([]string, len(args))
	for i, arg := range args {
		filled[i] = strings.ReplaceAll(arg, place, value)
	}
	return filled
}

func hasPlace(args []string) bool {
	return slices.ContainsFunc(args, func(arg string) bool { return strings.Contains(arg, place) })
}

// ModelProtocol is how a CLI tells a program which models it has.
type ModelProtocol string

const (
	ModelsFromClaude ModelProtocol = "claude"
	ModelsFromCodex  ModelProtocol = "codex"
	ModelsFromPi     ModelProtocol = "pi"
	ModelsFromOMP    ModelProtocol = "omp"
	ModelsFromHermes ModelProtocol = "hermes"
	// ModelsFromLines is for a CLI that prints one id per line.
	ModelsFromLines ModelProtocol = "lines"
)

// ModelSource starts a CLI to read its models. No model is called.
type ModelSource struct {
	Protocol ModelProtocol
	Args     []string
}

// CommandProtocol is how a CLI answers a program that asks for its commands.
type CommandProtocol string

const (
	CommandsFromClaude CommandProtocol = "claude"
	CommandsFromPi     CommandProtocol = "pi"
	CommandsFromOMP    CommandProtocol = "omp"
)

// CommandSource finds the commands and skills that the owner or a project added.
type CommandSource struct {
	// Protocol and Args start the CLI to ask it. No model is called. It is only
	// asked in the home folder: in a project it could run the project's own code
	// before the owner has said that the project can be trusted.
	Protocol CommandProtocol
	Args     []string
	// Files are patterns of files that are a command each. They are only read. With
	// a Protocol they are for the project, and without one also for the home folder.
	Files []string
	// Skills are patterns of SKILL.md files, and SkillPrefix goes before their names.
	Skills      []string
	SkillPrefix string
}

// Ids become part of session names, tmux output and folder names.
var validID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func (c Context) validate() error {
	all := strings.Join(slices.Concat(c.Args, c.Env), "\n")
	if !strings.Contains(all, "{}") && !strings.Contains(all, "{json}") && !strings.Contains(all, "{file}") {
		return errors.New("context needs {}, {json} or {file} in args or env")
	}
	for _, v := range c.Env {
		if name, _, ok := strings.Cut(v, "="); !ok || !validID.MatchString(name) {
			return errors.New("context env needs entries like NAME={}")
		}
	}
	return nil
}

func (h Harness) validate() error {
	if !validID.MatchString(h.ID) {
		return fmt.Errorf("harness id %q may only contain letters, digits, - and _", h.ID)
	}
	if h.Command == "" {
		return fmt.Errorf("harness %s needs a command", h.ID)
	}
	if h.CanStartOn() && !hasPlace(h.FirstMessage) {
		return fmt.Errorf("harness %s: firstMessage needs {} where the message goes", h.ID)
	}
	if len(h.Model) > 0 && !hasPlace(h.Model) {
		return fmt.Errorf("harness %s: model needs {} where the model goes", h.ID)
	}
	if i := slices.IndexFunc(h.Models, func(m string) bool { return !validModel.MatchString(m) }); i >= 0 {
		return fmt.Errorf("harness %s: %q is not the name of a model", h.ID, h.Models[i])
	}
	if h.Effort != nil && (!hasPlace(h.Effort.Args) || len(h.Effort.Levels) == 0) {
		return fmt.Errorf("harness %s: effort needs levels, and args with {} where the level goes", h.ID)
	}
	if h.Context != nil {
		if err := h.Context.validate(); err != nil {
			return fmt.Errorf("harness %s: %w", h.ID, err)
		}
	}
	if h.Worker == nil {
		return nil
	}
	if p := h.Worker.Prompt; p != PromptStdin && p != PromptArgument {
		return fmt.Errorf("harness %s: worker prompt must be %q or %q", h.ID, PromptStdin, PromptArgument)
	}
	switch h.Worker.ReadOnly {
	case ReadOnlyNative, ReadOnlySandbox, ReadOnlyInstruction:
		return nil
	}
	return fmt.Errorf("harness %s: worker readOnly must be %q, %q or %q",
		h.ID, ReadOnlyNative, ReadOnlySandbox, ReadOnlyInstruction)
}

// Registry holds every known harness in display order.
type Registry struct {
	harnesses []Harness
}

// NewRegistry adds custom harnesses to the built-in ones. A custom harness
// with a built-in id replaces it.
func NewRegistry(custom []Harness) (*Registry, error) {
	all := builtins()
	for _, c := range custom {
		if c.Name == "" {
			c.Name = c.ID
		}
		if err := c.validate(); err != nil {
			return nil, err
		}
		all = upsert(all, c)
	}
	return &Registry{harnesses: all}, nil
}

func upsert(all []Harness, h Harness) []Harness {
	for i := range all {
		if all[i].ID == h.ID {
			all[i] = h
			return all
		}
	}
	return append(all, h)
}

// Installed lists the harnesses whose command is on PATH.
func (r *Registry) Installed() []Harness {
	var found []Harness
	for _, h := range r.harnesses {
		if _, err := exec.LookPath(h.Command); err == nil {
			found = append(found, h)
		}
	}
	return found
}

// Find returns an installed harness by id.
func (r *Registry) Find(id string) (Harness, error) {
	for _, h := range r.Installed() {
		if h.ID == id {
			return h, nil
		}
	}
	return Harness{}, fmt.Errorf("harness %q is not installed or not configured", id)
}
