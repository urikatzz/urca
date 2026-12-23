package commands

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"urca/internal/env"
	"urca/internal/harness"
)

const (
	askTimeout = 10 * time.Second
	maxLine    = 8 << 20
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

// ask starts the CLI in the folder, reads its commands and ends it. This is not a
// conversation: nothing is sent to a model.
func ask(ctx context.Context, h harness.Harness, folder string) ([]Command, error) {
	p, ok := protocols[h.Commands.Protocol]
	if !ok {
		return nil, fmt.Errorf("unknown protocol %q", h.Commands.Protocol)
	}
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, h.Command, h.Commands.Args...)
	cmd.Dir = folder
	cmd.Env = env.Clean()
	// The CLI may start helpers, so end the whole group.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	defer func() {
		cancel()
		_ = cmd.Wait() // It was killed on purpose.
	}()
	if _, err := fmt.Fprintln(stdin, p.question); err != nil {
		return nil, err
	}
	lines := bufio.NewScanner(stdout)
	lines.Buffer(nil, maxLine)
	for lines.Scan() {
		if found, ok := p.answer(lines.Bytes()); ok {
			return found, nil
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("%s ended without an answer", h.Command)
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
