// Package cli asks an installed coding CLI for facts about itself. No model is
// called, and the CLI uses its own login, which Urca never reads.
package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"urca/internal/env"
)

const (
	timeout = 10 * time.Second
	maxLine = 8 << 20
)

// Program is a CLI in a mode that reads and writes one JSON message per line.
type Program struct {
	Command string
	Args    []string
	Folder  string
}

func (p Program) command(ctx context.Context) *exec.Cmd {
	cmd := exec.CommandContext(ctx, p.Command, p.Args...)
	cmd.Dir = p.Folder
	cmd.Env = env.Clean()
	// The CLI may start helpers, so end the whole group.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	return cmd
}

// Output runs a program that ends by itself and returns what it printed.
func Output(ctx context.Context, p Program) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	output, err := p.command(ctx).Output()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return output, err
}

// Ask starts the program, sends the questions, and ends it at the first line that
// answer accepts.
func Ask(ctx context.Context, p Program, questions []string, answer func(line []byte) bool) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := p.command(ctx)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	defer func() {
		cancel()
		_ = cmd.Wait() // It was killed on purpose.
	}()
	if _, err := io.WriteString(stdin, strings.Join(questions, "\n")+"\n"); err != nil {
		return err
	}
	lines := bufio.NewScanner(stdout)
	lines.Buffer(nil, maxLine)
	for lines.Scan() {
		if answer(lines.Bytes()) {
			return nil
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return fmt.Errorf("%s ended without an answer", p.Command)
}
