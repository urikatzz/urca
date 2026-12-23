package job

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"urca/internal/env"
	"urca/internal/harness"
)

// RunCommand is the hidden urca subcommand that runs one job to its end.
const RunCommand = "run-job"

const inheritedLockFD = 3

// Processes launches each job in its own process, detached from the caller.
type Processes struct {
	files *Files
}

// NewProcesses returns a Launcher for jobs in files.
func NewProcesses(files *Files) *Processes { return &Processes{files: files} }

// Launch starts "urca run-job <id>" in a new process session, so the job
// survives the coordinator's shell.
func (p *Processes) Launch(id string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	lock, err := p.files.lock(id)
	if err != nil {
		return err
	}
	defer lock.Close() // The child holds its own copy, which keeps the lock.
	cmd := exec.Command(exe, RunCommand, id)
	cmd.ExtraFiles = []*os.File{lock}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// Run executes a stored job and saves how it ended.
func (p *Processes) Run(id string, limit time.Duration) error {
	// The worker must not inherit the lock, or a stray child would keep it.
	syscall.CloseOnExec(inheritedLockFD)
	j, err := p.files.load(id)
	if err != nil {
		return err
	}
	outcome := Outcome{}
	if err := p.execute(j, limit); err != nil {
		outcome = failure(err)
	}
	outcome.FinishedAt = time.Now()
	return p.files.writeJSON(id, "outcome.json", outcome)
}

func failure(err error) Outcome {
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() > 0 {
		return Outcome{ExitCode: exit.ExitCode()}
	}
	return Outcome{ExitCode: -1, Error: err.Error()}
}

func (p *Processes) execute(j Job, limit time.Duration) error {
	stdout, err := p.create(j.ID, "output.txt")
	if err != nil {
		return err
	}
	defer stdout.Close()
	stderr, err := p.create(j.ID, "errors.txt")
	if err != nil {
		return err
	}
	defer stderr.Close()

	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	prompt := p.files.text(j.ID, "prompt.txt")
	// The sandbox compares real paths, so a link would get around it.
	project, err := filepath.EvalSymlinks(j.Project)
	if err != nil {
		return err
	}
	argv := workerCommand(j.Harness, project, prompt)
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = project
	cmd.Env = append(env.Clean(), env.WorkerMarker+"=1", "NO_COLOR=1")
	cmd.Stdout, cmd.Stderr = stdout, stderr
	if j.Harness.Worker.Prompt == harness.PromptStdin {
		cmd.Stdin = strings.NewReader(prompt)
	}
	cmd.WaitDelay = 5 * time.Second
	// Stop everything the CLI started, not only the CLI.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	err = cmd.Run()
	if cmd.ProcessState != nil && cmd.ProcessState.Success() {
		// Run also fails when a leftover child keeps the prompt pipe open, but the
		// worker itself has finished its task.
		return nil
	}
	if ctx.Err() != nil {
		return fmt.Errorf("stopped after %s without finishing", limit)
	}
	return err
}

func (p *Processes) create(id, name string) (*os.File, error) {
	return os.OpenFile(p.files.path(id, name), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
}

func workerCommand(h harness.Harness, project, prompt string) []string {
	argv := append([]string{h.Command}, h.Worker.Args...)
	if h.Worker.Prompt == harness.PromptArgument {
		argv = append(argv, prompt)
	}
	if h.Worker.ReadOnly == harness.ReadOnlySandbox {
		argv = append([]string{"/usr/bin/sandbox-exec", "-p", readOnlyProfile(project), "--"}, argv...)
	}
	return argv
}

func readOnlyProfile(project string) string {
	quoted := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(project)
	return `(version 1)(allow default)(deny file-write* (subpath "` + quoted + `"))`
}
