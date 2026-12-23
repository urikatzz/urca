// Package git runs the git command for the rest of Urca.
package git

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"urca/internal/env"
)

const stopDelay = 5 * time.Second

// Error is a git command that failed. Its text is what git said about it.
type Error struct {
	Command string
	Output  string
	cause   error
}

func (e *Error) Error() string {
	return fmt.Sprintf("git %s: %s", e.Command, cmp.Or(e.Output, e.cause.Error()))
}

func (e *Error) Unwrap() error { return e.cause }

// Run returns what git prints, without the space around it.
func Run(ctx context.Context, folder string, args ...string) (string, error) {
	out, err := Output(ctx, folder, "", args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// Output gives input to git and returns exactly what it prints, also when it
// fails, because some commands use the exit code for an answer.
func Output(ctx context.Context, folder, input string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", folder}, args...)...)
	cmd.Env = append(env.Clean(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_OPTIONAL_LOCKS=0", // Looking never gets in the way of an agent's git.
	)
	if args[0] != "check-ignore" { // It takes only literal names, and refuses to be told so.
		cmd.Env = append(cmd.Env, "GIT_LITERAL_PATHSPECS=1") // A file name such as "*" is only that file.
	}
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	// Unlike a kill, this lets git clean up what it was making.
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = stopDelay
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		// Some refusals, such as "nothing to commit", are ordinary output.
		said := cmp.Or(strings.TrimSpace(stderr.String()), strings.TrimSpace(stdout.String()))
		return stdout.String(), &Error{Command: args[0], Output: said, cause: err}
	}
	return stdout.String(), nil
}
