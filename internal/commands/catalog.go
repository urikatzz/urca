// Package commands lists the slash commands that a CLI understands, so that the
// phone can suggest them while the message is still in its own text box.
package commands

import (
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"log"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"urca/internal/harness"
)

const (
	keepFor        = 5 * time.Minute
	maxDescription = 160
)

// Option is one value a command accepts.
type Option struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// Command is one slash command, without the slash.
type Command struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// Hint shows what may follow the command.
	Hint    string   `json:"hint,omitempty"`
	Options []Option `json:"options,omitempty"`
}

// The CLIs' own commands. Some never report these to other programs.
//
//go:embed builtin.json
var builtinFile []byte

var builtin = func() map[string][]Command {
	var all map[string][]Command
	if err := json.Unmarshal(builtinFile, &all); err != nil {
		panic(err) // The file is part of the program, and a test reads it.
	}
	return all
}()

// Harnesses finds installed CLIs.
type Harnesses interface {
	Find(id string) (harness.Harness, error)
}

// Catalog joins the built-in commands with the ones that were added.
type Catalog struct {
	harnesses Harnesses
	home      string

	mu    sync.Mutex
	cache map[string]*report
}

// report is what a CLI said about itself. It has its own lock, so a slow CLI does
// not hold up the others.
type report struct {
	mu       sync.Mutex
	commands []Command
	readAt   time.Time
}

// NewCatalog returns a Catalog that looks for the owner's commands in home.
func NewCatalog(harnesses Harnesses, home string) *Catalog {
	return &Catalog{harnesses: harnesses, home: home, cache: map[string]*report{}}
}

// List returns the commands of a harness in a folder, in alphabetical order. If
// the CLI cannot be asked, the others are still there.
func (c *Catalog) List(ctx context.Context, harnessID, folder string) []Command {
	h, err := c.harnesses.Find(harnessID)
	if err != nil {
		return []Command{}
	}
	if h.Commands.Protocol == "" {
		return merge(fromFiles(h.Commands, folder, c.home), builtin[harnessID])
	}
	return merge(c.reported(ctx, h), fromFiles(h.Commands, folder), builtin[harnessID])
}

func (c *Catalog) reported(ctx context.Context, h harness.Harness) []Command {
	c.mu.Lock()
	r := c.cache[h.ID]
	if r == nil {
		r = &report{}
		c.cache[h.ID] = r
	}
	c.mu.Unlock()

	r.mu.Lock()
	defer r.mu.Unlock()
	if time.Since(r.readAt) < keepFor {
		return r.commands
	}
	found, err := ask(ctx, h, c.home)
	if err != nil {
		log.Printf("read the commands of %s: %v", h.ID, err)
		return nil // Try again next time.
	}
	r.commands, r.readAt = found, time.Now()
	return found
}

// merge keeps the first command of each name. It fills in what that one lacks.
func merge(lists ...[]Command) []Command {
	at := map[string]int{}
	all := []Command{}
	for _, c := range slices.Concat(lists...) {
		if i, ok := at[c.Name]; ok {
			all[i].Description = cmp.Or(all[i].Description, c.Description)
			all[i].Hint = cmp.Or(all[i].Hint, c.Hint)
			if all[i].Options == nil {
				all[i].Options = c.Options
			}
			continue
		}
		at[c.Name] = len(all)
		all = append(all, c)
	}
	for i := range all {
		all[i].Description = shorten(all[i].Description)
		if all[i].Options == nil {
			all[i].Options = optionsIn(all[i].Hint)
		}
	}
	slices.SortFunc(all, func(a, b Command) int { return strings.Compare(a.Name, b.Name) })
	return all
}

var choice = regexp.MustCompile(`^[<\[]([\w-]+(?:\|[\w-]+)+)[>\]](?:\s|$)`)

// optionsIn reads the values from a hint such as "<low|high|auto>".
func optionsIn(hint string) []Option {
	m := choice.FindStringSubmatch(hint)
	if m == nil {
		return nil
	}
	var options []Option
	for name := range strings.SplitSeq(m[1], "|") {
		options = append(options, Option{Name: name})
	}
	return options
}

func shorten(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > maxDescription {
		return string(r[:maxDescription-1]) + "…"
	}
	return s
}
