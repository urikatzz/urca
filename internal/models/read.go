package models

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"urca/internal/cli"
	"urca/internal/harness"
)

type reader func(context.Context, cli.Program) ([]Model, error)

var readers = map[harness.ModelProtocol]reader{
	harness.ModelsFromClaude: asking(`{"type":"control_request","request_id":"models","request":{"subtype":"initialize"}}`, claudeAnswer),
	harness.ModelsFromPi:     asking(`{"id":"models","type":"get_available_models"}`, piAnswer),
	harness.ModelsFromCodex:  printing(codexModels),
	harness.ModelsFromOMP:    printing(ompModels),
	harness.ModelsFromLines:  printing(lines),
	harness.ModelsFromHermes: hermesModels,
}

// asking is for a CLI that answers a question and then keeps running.
func asking(question string, answer func(line []byte) ([]Model, bool)) reader {
	return func(ctx context.Context, p cli.Program) ([]Model, error) {
		var found []Model
		err := cli.Ask(ctx, p, []string{question}, func(line []byte) bool {
			models, ok := answer(line)
			found = models
			return ok
		})
		return found, err
	}
}

// printing is for a CLI that prints its models and ends.
func printing(parse func(output []byte) ([]Model, error)) reader {
	return func(ctx context.Context, p cli.Program) ([]Model, error) {
		output, err := cli.Output(ctx, p)
		if err != nil {
			return nil, err
		}
		return parse(output)
	}
}

func claudeAnswer(line []byte) ([]Model, bool) {
	var m struct {
		Type     string
		Response struct {
			Response struct {
				Models []struct {
					Value, DisplayName    string
					SupportedEffortLevels []string
				}
			}
		}
	}
	if json.Unmarshal(line, &m) != nil || m.Type != "control_response" {
		return nil, false
	}
	found := []Model{}
	for _, c := range m.Response.Response.Models {
		if c.Value == "default" {
			continue // The same as choosing none.
		}
		found = append(found, Model{c.Value, c.DisplayName, append([]string{}, c.SupportedEffortLevels...)})
	}
	return found, true
}

func piAnswer(line []byte) ([]Model, bool) {
	var m struct {
		ID   string
		Data struct {
			Models []struct {
				ID, Name, Provider string
				Reasoning          bool
				ThinkingLevelMap   map[string]*string
			}
		}
	}
	if json.Unmarshal(line, &m) != nil || m.ID != "models" {
		return nil, false
	}
	found := []Model{}
	for _, c := range m.Data.Models {
		found = append(found, Model{c.Provider + "/" + c.ID, c.Name, piEfforts(c.Reasoning, c.ThinkingLevelMap)})
	}
	return found, true
}

// piEfforts follows Pi's own rule: null means that the model lacks a level, and
// the two highest are only there when they are named.
func piEfforts(reasoning bool, levels map[string]*string) []string {
	efforts := []string{}
	if !reasoning {
		return efforts
	}
	for _, level := range []string{"off", "minimal", "low", "medium", "high", "xhigh", "max"} {
		mapped, named := levels[level]
		if named && mapped == nil || !named && (level == "xhigh" || level == "max") {
			continue
		}
		efforts = append(efforts, level)
	}
	return efforts
}

func codexModels(output []byte) ([]Model, error) {
	var m struct {
		Models []struct {
			Slug       string
			Name       string `json:"display_name"`
			Visibility string
			Levels     []struct{ Effort string } `json:"supported_reasoning_levels"`
		}
	}
	if err := json.Unmarshal(output, &m); err != nil {
		return nil, err
	}
	found := []Model{}
	for _, c := range m.Models {
		if c.Visibility != "list" {
			continue // Codex does not offer it either.
		}
		efforts := []string{}
		for _, l := range c.Levels {
			efforts = append(efforts, l.Effort)
		}
		found = append(found, Model{c.Slug, c.Name, efforts})
	}
	return found, nil
}

func ompModels(output []byte) ([]Model, error) {
	var m struct {
		Models []struct {
			Selector, Name string
			Thinking       []string
		}
	}
	if err := json.Unmarshal(output, &m); err != nil {
		return nil, err
	}
	found := []Model{}
	for _, c := range m.Models {
		efforts := []string{}
		if len(c.Thinking) > 0 {
			efforts = append([]string{"auto", "off"}, c.Thinking...)
		}
		found = append(found, Model{c.Selector, c.Name, efforts})
	}
	return found, nil
}

func lines(output []byte) ([]Model, error) {
	return named(strings.Fields(string(output))), nil
}

// hermesModels reads the list that Hermes keeps for its own model picker, because
// no command prints it. The CLI is asked for the provider that is in use, as a
// model of another one would not work.
func hermesModels(ctx context.Context, p cli.Program) ([]Model, error) {
	output, err := cli.Output(ctx, p)
	if err != nil {
		return nil, err
	}
	provider := strings.TrimSpace(string(output))
	data, err := os.ReadFile(filepath.Join(p.Folder, ".hermes", "provider_models_cache.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, errors.New("run `hermes model` once, so that it makes its list")
	}
	if err != nil {
		return nil, err
	}
	var providers map[string]struct{ Models []string }
	if err := json.Unmarshal(data, &providers); err != nil {
		return nil, err
	}
	if len(providers[provider].Models) == 0 {
		return nil, fmt.Errorf("it has no list for %q; run `hermes model` once", provider)
	}
	return named(providers[provider].Models), nil
}
