// Package worktree keeps separate git checkouts of the owner's projects.
package worktree

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"urca/internal/git"
	"urca/internal/session"
)

const (
	branchPrefix = "urca/"

	answerTimeout = 8 * time.Second
)

// Store implements session.Worktrees with folders at root/<project>/<name>.
type Store struct {
	root string
	// mu stops two requests from picking the same free name.
	mu sync.Mutex
}

// NewStore returns a Store that keeps its worktrees in root.
func NewStore(root string) *Store { return &Store{root: root} }

// IsRepository reports whether a project can have worktrees.
func IsRepository(project string) bool {
	info, err := os.Lstat(filepath.Join(project, ".git"))
	return err == nil && info.IsDir()
}

// Create makes a worktree on a new branch that starts at the last commit.
func (s *Store) Create(ctx context.Context, project, label string) (session.Worktree, error) {
	if !IsRepository(project) {
		return session.Worktree{}, session.Refusal("This project is not a git repository, so it cannot have worktrees.")
	}
	if err := requireCommit(ctx, project); err != nil {
		return session.Worktree{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	group := filepath.Join(s.root, filepath.Base(project))
	if err := os.MkdirAll(group, 0o755); err != nil {
		return session.Worktree{}, err
	}
	name, err := freeName(ctx, project, group, label)
	if err != nil {
		return session.Worktree{}, err
	}
	w := session.Worktree{Name: name, Path: filepath.Join(group, name), Project: project}
	_, err = git.Run(ctx, project, "worktree", "add", "--quiet", "--no-track", "-b", branchPrefix+name, w.Path, "HEAD")
	return w, err
}

func requireCommit(ctx context.Context, project string) error {
	// This takes milliseconds, unless macOS holds git back until the owner
	// answers its question about the Documents folder.
	quick, cancel := context.WithTimeout(ctx, answerTimeout)
	defer cancel()
	_, err := git.Run(quick, project, "rev-parse", "--quiet", "--verify", "HEAD")
	switch {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		return ctx.Err()
	case quick.Err() != nil:
		return session.Refusal("The Mac does not let Urca open this project yet. Look for a question about urca on its screen and choose Allow.")
	}
	return session.Refusal("This project has no commits yet. Make a first commit, then try again.")
}

func freeName(ctx context.Context, project, group, label string) (string, error) {
	out, err := git.Run(ctx, project, "for-each-ref", "--format=%(refname:lstrip=2)", "refs/heads/"+branchPrefix)
	if err != nil {
		return "", err
	}
	taken := map[string]bool{}
	for _, branch := range strings.Fields(out) {
		taken[strings.TrimPrefix(branch, branchPrefix)] = true
	}
	for n := 1; ; n++ {
		name := fmt.Sprintf("%s-%d", label, n)
		if _, err := os.Lstat(filepath.Join(group, name)); os.IsNotExist(err) && !taken[name] {
			return name, nil
		} else if err != nil && !os.IsNotExist(err) {
			return "", err
		}
	}
}

// List finds the worktrees of the given projects. It runs often, so it reads
// only Urca's own folder and does not start git.
func (s *Store) List(projects []string) ([]session.Worktree, error) {
	pointers, err := filepath.Glob(filepath.Join(s.root, "*", "*", ".git"))
	if err != nil || len(pointers) == 0 {
		return nil, err
	}
	owners := map[string]string{}
	for _, p := range projects {
		owners[p] = p
		if real, err := filepath.EvalSymlinks(p); err == nil {
			owners[real] = p // Git stores the real path.
		}
	}
	var found []session.Worktree
	for _, pointer := range pointers {
		data, err := os.ReadFile(pointer)
		if err != nil {
			continue // It was removed just now.
		}
		if owner, ok := owners[ownerOf(string(data))]; ok {
			path := filepath.Dir(pointer)
			found = append(found, session.Worktree{Name: filepath.Base(path), Path: path, Project: owner})
		}
	}
	return found, nil
}

// ownerOf reads "gitdir: <project>/.git/worktrees/<id>".
func ownerOf(pointer string) string {
	gitDir := strings.TrimSpace(strings.TrimPrefix(pointer, "gitdir: "))
	project, _, _ := strings.Cut(gitDir, "/.git/worktrees/")
	return project
}

// Remove deletes the folder, and the branch if all its commits are merged.
func (s *Store) Remove(ctx context.Context, w session.Worktree) (string, error) {
	changes, err := git.Run(ctx, w.Path, "status", "--porcelain")
	if err != nil {
		return "", err
	}
	if changes != "" {
		return "", session.Refusal(w.Name + " has changes that are not committed. Commit or undo them first, so nothing gets lost.")
	}
	branch, err := git.Run(ctx, w.Path, "branch", "--show-current")
	if err != nil {
		return "", err
	}
	if branch == "" {
		refs, err := git.Run(ctx, w.Path, "for-each-ref", "--count=1", "--contains", "HEAD")
		if err != nil {
			return "", err
		}
		if refs == "" {
			return "", session.Refusal(w.Name + " has commits that are not on any branch. Put them on a branch first, so nothing gets lost.")
		}
	}
	// Without --force git checks again that nothing is uncommitted.
	if _, err := git.Run(ctx, w.Project, "worktree", "remove", w.Path); err != nil {
		return "", err
	}
	if !strings.HasPrefix(branch, branchPrefix) {
		return branch, nil
	}
	// -d refuses to delete a branch with unmerged commits.
	if _, err := git.Run(ctx, w.Project, "branch", "-d", branch); err != nil {
		return branch, nil
	}
	return "", nil
}
