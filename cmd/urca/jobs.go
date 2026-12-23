package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"urca/internal/env"
	"urca/internal/harness"
	"urca/internal/job"
)

const shownErrors = 4000

func (a app) jobs() *job.Service {
	files := job.NewFiles(a.paths.Jobs)
	return job.NewService(files, job.NewProcesses(files))
}

func (a app) delegate(args []string) error {
	if len(args) == 0 {
		a.listWorkers()
		return nil
	}
	if len(args) != 2 || strings.TrimSpace(args[1]) == "" {
		return errors.New(`use: urca delegate <agent> "<task>"`)
	}
	h, err := a.harnesses.Find(args[0])
	if err != nil {
		return err
	}
	project, err := os.Getwd()
	if err != nil {
		return err
	}
	id, err := a.jobs().Delegate(h, project, args[1], os.Getenv(env.WorkerMarker) != "")
	if err != nil {
		return err
	}
	fmt.Println(id)
	return nil
}

var readOnlyText = map[harness.ReadOnlyMode]string{
	harness.ReadOnlyNative:      "read-only",
	harness.ReadOnlySandbox:     "read-only (macOS sandbox)",
	harness.ReadOnlyInstruction: "asked not to write, NOT enforced",
}

func (a app) listWorkers() {
	for _, h := range a.harnesses.Installed() {
		note := "manual use only"
		if h.Worker != nil {
			note = readOnlyText[h.Worker.ReadOnly]
		}
		fmt.Printf("%-10s %s\n", h.ID, note)
	}
}

func (a app) result(args []string) error {
	flags := flag.NewFlagSet("result", flag.ExitOnError)
	wait := flags.Duration("wait", 0, "how long to wait for the worker to finish")
	_ = flags.Parse(args) // ExitOnError handles mistakes.
	if flags.NArg() != 1 {
		return errors.New("use: urca result [--wait 90s] <job-id>")
	}
	ctx, cancel := context.WithTimeout(context.Background(), *wait)
	defer cancel()
	r, err := a.jobs().Result(ctx, flags.Arg(0))
	if err != nil {
		return err
	}
	printResult(r)
	return nil
}

func printResult(r job.Result) {
	fmt.Printf("job: %s\nagent: %s\nstate: %s\n", r.Job.ID, r.Job.Harness.Name, r.State)
	if r.Outcome != nil {
		fmt.Printf("exit code: %d\n", r.Outcome.ExitCode)
		if r.Outcome.Error != "" {
			fmt.Println("reason:", r.Outcome.Error)
		}
	}
	if r.Job.Harness.Worker != nil && r.Job.Harness.Worker.ReadOnly == harness.ReadOnlyInstruction {
		fmt.Println("note: this worker was only asked not to write; check git status")
	}
	fmt.Printf("\n--- output ---\n%s\n", strings.TrimSpace(r.Output))
	// Several CLIs write progress to stderr, so it only matters after a failure.
	if r.State == job.Failed && r.Errors != "" {
		text := r.Errors[max(0, len(r.Errors)-shownErrors):]
		fmt.Printf("\n--- errors ---\n%s\n", strings.TrimSpace(text))
	}
}

func (a app) runJob(args []string) error {
	if len(args) != 1 {
		return errors.New("run-job is for urca's own use")
	}
	return job.NewProcesses(job.NewFiles(a.paths.Jobs)).Run(args[0], job.Limit)
}
