package session

import "context"

// Worktree is a separate checkout of a project, so that agents do not edit the
// same files.
type Worktree struct {
	Name string `json:"name"`
	Path string `json:"path"`
	// Project is the folder it was made from.
	Project string `json:"project"`
}

// Worktrees creates, finds and removes worktrees.
type Worktrees interface {
	// Create makes a worktree from the project's last commit. Its name starts with label.
	Create(ctx context.Context, project, label string) (Worktree, error)
	List(projects []string) ([]Worktree, error)
	// Remove deletes a worktree, but never work that exists nowhere else. It
	// returns the branch if that was kept because it has unmerged commits.
	Remove(ctx context.Context, w Worktree) (keptBranch string, err error)
}

// Refusal is an error that tells the owner what to do about it.
type Refusal string

func (r Refusal) Error() string { return string(r) }
