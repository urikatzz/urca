// Package models lists the models that an installed CLI can use, so that the owner
// can choose one instead of typing its name.
package models

import (
	"context"
	"fmt"

	"urca/internal/cli"
	"urca/internal/harness"
)

// Model is one model, with the id that the CLI takes.
type Model struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Efforts are the levels this model has. Nil means that the CLI does not say.
	Efforts []string `json:"efforts"`
}

// Harnesses finds installed CLIs.
type Harnesses interface {
	Find(id string) (harness.Harness, error)
}

// Catalog asks each CLI for its models.
type Catalog struct {
	harnesses Harnesses
	home      string
	kept      cli.Kept[[]Model]
}

// NewCatalog returns a Catalog that starts the CLIs in home, never in a project.
func NewCatalog(harnesses Harnesses, home string) *Catalog {
	return &Catalog{harnesses: harnesses, home: home}
}

// List returns the models of a harness in the CLI's own order. It is empty if
// Urca does not know how to ask.
func (c *Catalog) List(ctx context.Context, harnessID string) ([]Model, error) {
	h, err := c.harnesses.Find(harnessID)
	if err != nil {
		return nil, err
	}
	if len(h.Models) > 0 {
		return named(h.Models), nil
	}
	read, ok := readers[h.ModelSource.Protocol]
	if !ok {
		return []Model{}, nil
	}
	return c.kept.Get(h.ID, func() ([]Model, error) {
		program := cli.Program{Command: h.Command, Args: h.ModelSource.Args, Folder: c.home}
		found, err := read(ctx, program)
		if err != nil {
			return nil, fmt.Errorf("read the models of %s: %w", h.Name, err)
		}
		for i := range found {
			found[i].Efforts = allowed(h, found[i].Efforts)
		}
		return found, nil
	})
}

// allowed leaves out levels that a schedule would refuse.
func allowed(h harness.Harness, efforts []string) []string {
	if efforts == nil {
		return nil
	}
	kept := []string{}
	for _, level := range h.Efforts() {
		for _, e := range efforts {
			if e == level {
				kept = append(kept, level)
				break
			}
		}
	}
	return kept
}

func named(ids []string) []Model {
	all := make([]Model, len(ids))
	for i, id := range ids {
		all[i] = Model{ID: id, Name: id}
	}
	return all
}
