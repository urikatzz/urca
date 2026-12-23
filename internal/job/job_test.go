package job

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"urca/internal/env"
	"urca/internal/harness"
)

// The test binary stands in for urca when a job is launched.
func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == RunCommand {
		files := NewFiles(os.Getenv("URCA_TEST_JOBS"))
		if err := NewProcesses(files).Run(os.Args[2], 2*time.Second); err != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func shell(script string, prompt harness.PromptMode, mode harness.ReadOnlyMode) harness.Harness {
	return harness.Harness{ID: "fake", Name: "Fake", Command: "/bin/sh",
		Worker: &harness.Worker{Args: []string{"-c", script}, Prompt: prompt, ReadOnly: mode}}
}

func runWorker(t *testing.T, h harness.Harness, task string) (Result, string) {
	t.Helper()
	root, project := t.TempDir(), t.TempDir()
	t.Setenv("URCA_TEST_JOBS", root)
	files := NewFiles(root)
	service := NewService(files, NewProcesses(files))
	id, err := service.Delegate(h, project, task, false)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	r, err := service.Result(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	return r, project
}

func TestWorkerGetsPromptAndMarker(t *testing.T) {
	r, project := runWorker(t, shell(`cat; echo "marker=$`+env.WorkerMarker+` dir=$(pwd -P)"`,
		harness.PromptStdin, harness.ReadOnlyNative), "-- tricky $(task) \"quoted\"")
	real, _ := filepath.EvalSymlinks(project)
	for _, want := range []string{`-- tricky $(task) "quoted"`, "do not delegate", "marker=1", "dir=" + real} {
		if !strings.Contains(r.Output, want) {
			t.Errorf("output misses %q:\n%s", want, r.Output)
		}
	}
	if r.State != Completed {
		t.Errorf("state %s, outcome %+v, errors %s", r.State, r.Outcome, r.Errors)
	}
}

func TestPromptAsArgument(t *testing.T) {
	r, _ := runWorker(t, shell(`echo "got: $0"`, harness.PromptArgument, harness.ReadOnlyNative), "the task")
	if !strings.Contains(r.Output, "the task") {
		t.Fatalf("output: %s", r.Output)
	}
}

func TestFailureKeepsExitCodeAndErrors(t *testing.T) {
	r, _ := runWorker(t, shell(`echo partial; echo broken >&2; exit 7`, harness.PromptStdin, harness.ReadOnlyNative), "x")
	if r.State != Failed || r.Outcome.ExitCode != 7 || !strings.Contains(r.Errors, "broken") || !strings.Contains(r.Output, "partial") {
		t.Fatalf("%+v %+v", r, r.Outcome)
	}
}

func TestHangingWorkerIsStopped(t *testing.T) {
	r, _ := runWorker(t, shell(`sleep 60 & wait`, harness.PromptStdin, harness.ReadOnlyNative), "x")
	if r.State != Failed || !strings.Contains(r.Outcome.Error, "stopped after") {
		t.Fatalf("%s %+v", r.State, r.Outcome)
	}
}

func TestTimeoutAlsoStopsWhatTheWorkerStarted(t *testing.T) {
	r, _ := runWorker(t, shell(`sleep 60 & echo "child=$!"; wait`, harness.PromptStdin, harness.ReadOnlyNative), "x")
	_, text, _ := strings.Cut(strings.TrimSpace(r.Output), "child=")
	pid, err := strconv.Atoi(text)
	if err != nil {
		t.Fatalf("no child in %q", r.Output)
	}
	for deadline := time.Now().Add(2 * time.Second); syscall.Kill(pid, 0) == nil; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the worker's child is still alive")
		}
	}
}

func TestSuccessCountsEvenIfAChildLingers(t *testing.T) {
	// The child holds a prompt that is too large for the pipe.
	r, _ := runWorker(t, shell(`sleep 60 <&0 & echo answer; exit 0`, harness.PromptStdin, harness.ReadOnlyNative),
		strings.Repeat("x", 300<<10))
	if r.State != Completed || !strings.Contains(r.Output, "answer") {
		t.Fatalf("%s %+v", r.State, r.Outcome)
	}
}

func TestRunningJobIsReportedWithoutBlocking(t *testing.T) {
	root := t.TempDir()
	t.Setenv("URCA_TEST_JOBS", root)
	files := NewFiles(root)
	service := NewService(files, NewProcesses(files))
	id, err := service.Delegate(shell(`echo early; sleep 1`, harness.PromptStdin, harness.ReadOnlyNative), t.TempDir(), "x", false)
	if err != nil {
		t.Fatal(err)
	}
	short, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if r, err := service.Result(short, id); err != nil || r.State != Running || r.Outcome != nil {
		t.Fatalf("%+v %v", r, err)
	}
	long, cancelLong := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelLong()
	if r, err := service.Result(long, id); err != nil || r.State != Completed || !strings.Contains(r.Output, "early") {
		t.Fatalf("%+v %v", r, err)
	}
}

func TestSandboxBlocksWritesToTheProject(t *testing.T) {
	r, project := runWorker(t, shell(`echo x > made.txt; echo done`, harness.PromptStdin, harness.ReadOnlySandbox), "x")
	if _, err := os.Stat(filepath.Join(project, "made.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the worker could write to the project")
	}
	if !strings.Contains(r.Output, "done") {
		t.Fatalf("the worker did not run: %+v %s", r.Outcome, r.Errors)
	}
}

func TestCrashedJobIsNotRunning(t *testing.T) {
	files := NewFiles(t.TempDir())
	j := Job{ID: "fake-1", Harness: shell("", harness.PromptStdin, harness.ReadOnlyNative)}
	if err := files.Create(j, "x"); err != nil {
		t.Fatal(err)
	}
	r, err := files.Result("fake-1")
	if err != nil || r.State != Failed {
		t.Fatalf("%s %v", r.State, err)
	}
}

func TestRefusals(t *testing.T) {
	files := NewFiles(t.TempDir())
	service := NewService(files, NewProcesses(files))
	worker := shell("", harness.PromptStdin, harness.ReadOnlyNative)
	if _, err := service.Delegate(worker, "/", "x", true); !errors.Is(err, ErrNested) {
		t.Errorf("worker could delegate: %v", err)
	}
	if _, err := service.Delegate(harness.Harness{ID: "gemini", Name: "Gemini"}, "/", "x", false); err == nil {
		t.Error("manual-only harness was started as a worker")
	}
	for _, id := range []string{"none", "../../etc", ""} {
		if _, err := files.Result(id); !errors.Is(err, ErrNotFound) {
			t.Errorf("%q: %v", id, err)
		}
	}
}
