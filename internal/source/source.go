// Package source shows and commits the changes in a project's git repository.
package source

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"

	"urca/internal/git"
)

const (
	mostChanges = 500
	mostDiff    = 256 << 10
)

// Reasons that tell the owner what to do.
var (
	ErrNoRepository = errors.New("this project is not a git repository")
	ErrNoMessage    = errors.New("write a commit message first")
	ErrNoBranch     = errors.New("no branch is checked out, so there is nothing to push")
	ErrNoRemote     = errors.New("this repository has no remote to push to")
	ErrPath         = errors.New("this path is not inside the repository")
)

// Repository changes the git repository that a folder belongs to. It never
// throws work away: there is no discard and no forced push.
type Repository struct{}

// Status returns the branch and the changed files.
func (Repository) Status(ctx context.Context, folder string) (Status, error) {
	top, err := topFolder(ctx, folder)
	if errors.Is(err, ErrNoRepository) {
		return Status{Staged: []Change{}, Unstaged: []Change{}}, nil
	}
	if err != nil {
		return Status{}, err
	}
	out, err := git.Output(ctx, top, "", "status", "--porcelain=v2", "--branch", "-z", "--untracked-files=all")
	if err != nil {
		return Status{}, err
	}
	return parse(out), nil
}

// Diff returns the change of one file as a patch, and whether it was cut short.
func (Repository) Diff(ctx context.Context, folder string, c Change, staged bool) (string, bool, error) {
	if !filepath.IsLocal(c.Path) || (c.From != "" && !filepath.IsLocal(c.From)) {
		return "", false, ErrPath
	}
	top, err := topFolder(ctx, folder)
	if err != nil {
		return "", false, err
	}
	// A repository can name programs that make its diffs. Those are not run.
	args := []string{"diff", "--no-color", "--no-ext-diff", "--no-textconv", "-M"}
	switch {
	case c.Kind == Untracked:
		args = append(args, "--no-index", "--", "/dev/null", c.Path)
	case staged:
		args = append(args, "--cached", "--")
	default:
		args = append(args, "--")
	}
	if c.Kind != Untracked {
		args = append(args, c.paths()...)
	}
	out, err := git.Output(ctx, top, "", args...)
	var exit *exec.ExitError
	if c.Kind == Untracked && errors.As(err, &exit) && exit.ExitCode() == 1 {
		err = nil // It means that the files differ.
	}
	if err != nil {
		return "", false, err
	}
	cut := len(out) > mostDiff
	if cut {
		out = out[:mostDiff]
	}
	return strings.ToValidUTF8(out, "\uFFFD"), cut, nil
}

// Stage puts files in the next commit. No paths means all of them.
func (Repository) Stage(ctx context.Context, folder string, paths []string) error {
	return onPaths(ctx, folder, paths, "add", "-A")
}

// Unstage takes files out of the next commit and leaves the files as they are.
func (Repository) Unstage(ctx context.Context, folder string, paths []string) error {
	return onPaths(ctx, folder, paths, "reset", "-q")
}

func onPaths(ctx context.Context, folder string, paths []string, command ...string) error {
	top, err := topFolder(ctx, folder)
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		// Without any path, reset would also end a merge that is going on.
		paths = []string{"."}
	}
	_, err = git.Run(ctx, top, append(append(command, "--"), paths...)...)
	return err
}

// Commit commits what is staged.
func (Repository) Commit(ctx context.Context, folder, message string) error {
	if strings.TrimSpace(message) == "" {
		return ErrNoMessage
	}
	_, err := git.Run(ctx, folder, "commit", "--quiet", "--message="+message)
	return err
}

// Push sends the branch to its remote, and to a branch of the same name if it
// was never pushed.
func (Repository) Push(ctx context.Context, folder string) error {
	branch, err := git.Run(ctx, folder, "branch", "--show-current")
	if err != nil {
		return err
	}
	if branch == "" {
		return ErrNoBranch
	}
	if _, err := git.Run(ctx, folder, "rev-parse", "--verify", "--quiet", "@{upstream}"); err == nil {
		_, err = git.Run(ctx, folder, "push", "--quiet")
		return err
	}
	remotes, err := git.Run(ctx, folder, "remote")
	if err != nil {
		return err
	}
	names := strings.Fields(remotes)
	if len(names) == 0 {
		return ErrNoRemote
	}
	remote := names[0]
	for _, n := range names {
		if n == "origin" {
			remote = n
		}
	}
	_, err = git.Run(ctx, folder, "push", "--quiet", "--set-upstream", remote, "HEAD")
	return err
}

// Pull takes over new commits. It refuses when that would need a merge.
func (Repository) Pull(ctx context.Context, folder string) error {
	_, err := git.Run(ctx, folder, "pull", "--quiet", "--ff-only")
	return err
}

func topFolder(ctx context.Context, folder string) (string, error) {
	top, err := git.Run(ctx, folder, "rev-parse", "--show-toplevel")
	var failed *git.Error
	if errors.As(err, &failed) && strings.Contains(failed.Output, "not a git repository") {
		return "", ErrNoRepository
	}
	return top, err
}
