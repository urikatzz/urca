package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"urca/internal/cli"
	"urca/internal/harness"
)

// protocol is one CLI's way to list its commands: a line to send, and a function
// that reports whether a line of output is the answer.
type protocol struct {
	question string
	answer   func(line []byte) ([]Command, bool)
}

var protocols = map[harness.CommandProtocol]protocol{
	harness.CommandsFromClaude: {`{"type":"control_request","request_id":"commands","request":{"subtype":"initialize"}}`, claudeAnswer},
	harness.CommandsFromPi:     {`{"id":"commands","type":"get_commands"}`, rpcAnswer},
	harness.CommandsFromOMP:    {`{"id":"commands","type":"get_available_commands"}`, rpcAnswer},
}

// ask reads the commands from the CLI itself. The folder must be one the owner trusts.
func ask(ctx context.Context, h harness.Harness, folder string) ([]Command, error) {
	p, ok := protocols[h.Commands.Protocol]
	if !ok {
		return nil, fmt.Errorf("unknown protocol %q", h.Commands.Protocol)
	}
	var commands []Command
	program := cli.Program{Command: h.Command, Args: h.Commands.Args, Folder: folder}
	err := cli.Ask(ctx, program, []string{p.question}, func(line []byte) bool {
		found, ok := p.answer(line)
		commands = found
		return ok
	})
	return commands, err
}

func claudeAnswer(line []byte) ([]Command, bool) {
	var m struct {
		Type     string
		Response struct {
			Response struct {
				Commands []struct{ Name, Description, ArgumentHint string }
			}
		}
	}
	if json.Unmarshal(line, &m) != nil || m.Type != "control_response" {
		return nil, false
	}
	var found []Command
	for _, c := range m.Response.Response.Commands {
		if strings.HasPrefix(c.Name, "_") {
			continue // Internal.
		}
		found = append(found, Command{Name: c.Name, Description: c.Description, Hint: c.ArgumentHint})
	}
	return found, true
}

func rpcAnswer(line []byte) ([]Command, bool) {
	var m struct {
		ID   string
		Data struct {
			Commands []struct {
				Name, Description string
				Input             struct{ Hint string }
				Subcommands       []Option
			}
		}
	}
	if json.Unmarshal(line, &m) != nil || m.ID != "commands" {
		return nil, false
	}
	var found []Command
	for _, c := range m.Data.Commands {
		found = append(found, Command{Name: c.Name, Description: c.Description, Hint: c.Input.Hint, Options: c.Subcommands})
	}
	return found, true
}
