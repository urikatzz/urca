// Package harness describes the coding CLIs Urca can start.
package harness

import (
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
// if it is empty. The choices must be allowed.
func (h Harness) StartOn(message string, c Choices) []string {
	command := append([]string{h.Command}, h.Args...)
	if c.Model != "" {
		command = append(command, fill(h.Model, c.Model)...)
	}
	if c.Effort != "" {
		command = append(command, fill(h.Effort.Args, c.Effort)...)
	}
	if message == "" {
		return command
	}
	if strings.HasPrefix(message, "@") {
		message = " " + message // Pi would take all of it for the name of a file.
	}
	return append(command, fill(h.FirstMessage, message)...)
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
	if h.Effort != nil && (!hasPlace(h.Effort.Args) || len(h.Effort.Levels) == 0) {
		return fmt.Errorf("harness %s: effort needs levels, and args with {} where the level goes", h.ID)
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
