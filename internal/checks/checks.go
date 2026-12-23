// Package checks reads the state of a branch's pull request and automatic
// checks from GitHub, with the owner's own gh program and login.
package checks

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"strings"
	"time"

	"urca/internal/env"
	"urca/internal/git"
)

const stopDelay = 2 * time.Second

// ErrNoProgram means that gh is not installed.
var ErrNoProgram = errors.New("checks need GitHub's gh program: run brew install gh, then gh auth login")

// State is the outcome of a check.
type State string

// The states of a check.
const (
	Passed  State = "passed"
	Failed  State = "failed"
	Running State = "running"
	Skipped State = "skipped"
)

// Check is one automatic check.
type Check struct {
	Name     string `json:"name"`
	Workflow string `json:"workflow"`
	State    State  `json:"state"`
	URL      string `json:"url"`
}

// PullRequest is the pull request of the branch.
type PullRequest struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	URL    string `json:"url"`
	// State is OPEN, CLOSED or MERGED.
	State string `json:"state"`
	Draft bool   `json:"isDraft"`
	// Review is APPROVED, CHANGES_REQUESTED, REVIEW_REQUIRED or empty.
	Review string `json:"reviewDecision"`
	// Mergeable is MERGEABLE, CONFLICTING or UNKNOWN.
	Mergeable string `json:"mergeable"`
}

// Report is what GitHub knows about the branch.
type Report struct {
	// PullRequest is nil when there is none. The checks are then those of the last commit.
	PullRequest *PullRequest `json:"pullRequest"`
	Checks      []Check      `json:"checks"`
}

// GitHub implements the report with gh.
type GitHub struct{}

// Read asks GitHub about the branch that is checked out in folder.
func (GitHub) Read(ctx context.Context, folder string) (Report, error) {
	if _, err := exec.LookPath("gh"); err != nil {
		return Report{}, ErrNoProgram
	}
	out, err := gh(ctx, folder, "pr", "view", "--json", "number,title,url,state,isDraft,reviewDecision,mergeable,statusCheckRollup")
	if err == nil {
		return parsePullRequest(out)
	}
	// On no branch, or without a pull request, the commit can still have checks.
	if !strings.Contains(err.Error(), "no pull requests found") && !strings.Contains(err.Error(), "not on any branch") {
		return Report{}, err
	}
	commit, err := git.Run(ctx, folder, "rev-parse", "HEAD")
	if err != nil {
		return Report{}, err
	}
	out, err = gh(ctx, folder, "run", "list", "--commit", commit, "--json", "name,displayTitle,status,conclusion,url")
	if err != nil {
		return Report{}, err
	}
	return parseRuns(out)
}

func parsePullRequest(data []byte) (Report, error) {
	var answer struct {
		PullRequest
		// GitHub mixes two kinds here: check runs, and the older statuses,
		// which have a context, a state and a target.
		Rollup []struct {
			Name, WorkflowName, Status, Conclusion, DetailsURL string
			Context, State, TargetURL                          string
		} `json:"statusCheckRollup"`
	}
	if err := json.Unmarshal(data, &answer); err != nil {
		return Report{}, err
	}
	report := Report{PullRequest: &answer.PullRequest, Checks: []Check{}}
	for _, c := range answer.Rollup {
		report.Checks = append(report.Checks, Check{
			Name: cmp.Or(c.Name, c.Context), Workflow: c.WorkflowName,
			State: stateOf(cmp.Or(c.Conclusion, c.State)), URL: cmp.Or(c.DetailsURL, c.TargetURL),
		})
	}
	return report, nil
}

func parseRuns(data []byte) (Report, error) {
	var runs []struct{ Name, DisplayTitle, Conclusion, URL string }
	if err := json.Unmarshal(data, &runs); err != nil {
		return Report{}, err
	}
	report := Report{Checks: []Check{}}
	for _, r := range runs {
		report.Checks = append(report.Checks, Check{Name: r.Name, Workflow: r.DisplayTitle, State: stateOf(r.Conclusion), URL: r.URL})
	}
	return report, nil
}

// stateOf reads a conclusion, which is empty until the check is done.
func stateOf(conclusion string) State {
	switch strings.ToUpper(conclusion) {
	case "SUCCESS":
		return Passed
	case "", "PENDING", "EXPECTED":
		return Running
	case "SKIPPED", "NEUTRAL", "STALE":
		return Skipped
	}
	return Failed // Also cancelled, timed out and waiting for the owner to act.
}

func gh(ctx context.Context, folder string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "gh", args...)
	cmd.Dir = folder
	cmd.WaitDelay = stopDelay
	// gh reports its use to GitHub and looks for updates unless told not to.
	cmd.Env = append(env.Clean(), "GH_TELEMETRY=0", "DO_NOT_TRACK=1", "GH_NO_UPDATE_NOTIFIER=1",
		"GH_NO_EXTENSION_UPDATE_NOTIFIER=1", "GH_PROMPT_DISABLED=1", "NO_COLOR=1")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, errors.New(cmp.Or(strings.TrimSpace(stderr.String()), "gh: "+err.Error()))
	}
	return stdout.Bytes(), nil
}
