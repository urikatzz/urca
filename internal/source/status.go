package source

import (
	"fmt"
	"strings"
)

// Kinds of changes that need their own treatment. The others are git's letters.
const (
	Untracked = "?"
	Conflict  = "U"
)

// Change is one changed file. Paths are relative to the top of the repository.
type Change struct {
	Path string `json:"path"`
	// From is the old path of a renamed file.
	From string `json:"from,omitempty"`
	// Kind is git's letter: M, A, D, R, T, U or ?.
	Kind string `json:"kind"`
}

func (c Change) paths() []string {
	if c.From == "" {
		return []string{c.Path}
	}
	return []string{c.From, c.Path}
}

// Status is the state of a repository.
type Status struct {
	Repository bool `json:"repository"`
	// Branch is empty when no branch is checked out.
	Branch string `json:"branch"`
	// Upstream is the remote branch, or empty when it was never pushed.
	Upstream string `json:"upstream"`
	// Ahead and Behind count from the last time git contacted the remote.
	Ahead    int      `json:"ahead"`
	Behind   int      `json:"behind"`
	Staged   []Change `json:"staged"`
	Unstaged []Change `json:"unstaged"`
	// More is how many changes were left out.
	More int `json:"more"`
}

func (s *Status) add(list *[]Change, c Change) {
	if len(s.Staged)+len(s.Unstaged) >= mostChanges {
		s.More++
		return
	}
	*list = append(*list, c)
}

// parse reads `git status --porcelain=v2 --branch -z`.
func parse(out string) Status {
	s := Status{Repository: true, Staged: []Change{}, Unstaged: []Change{}}
	records := strings.Split(out, "\x00")
	for i := 0; i < len(records); i++ {
		kind, rest, _ := strings.Cut(records[i], " ")
		switch kind {
		case "#":
			s.header(rest)
		case "?":
			s.add(&s.Unstaged, Change{Path: rest, Kind: Untracked})
		case "u":
			if f := strings.SplitN(rest, " ", 10); len(f) == 10 {
				s.add(&s.Unstaged, Change{Path: f[9], Kind: Conflict})
			}
		case "1":
			if f := strings.SplitN(rest, " ", 8); len(f) == 8 {
				s.changed(f[0], f[7], "")
			}
		case "2": // The old path is the next record.
			if f := strings.SplitN(rest, " ", 9); len(f) == 9 && i+1 < len(records) {
				i++
				s.changed(f[0], f[8], records[i])
			}
		}
	}
	return s
}

func (s *Status) header(line string) {
	name, value, _ := strings.Cut(line, " ")
	switch name {
	case "branch.head":
		if value != "(detached)" {
			s.Branch = value
		}
	case "branch.upstream":
		s.Upstream = value
	case "branch.ab":
		// Without this line, or with an odd one, both stay 0.
		_, _ = fmt.Sscanf(value, "+%d -%d", &s.Ahead, &s.Behind)
	}
}

// changed adds a file to one or both lists. letters are its staged and its
// unstaged state, with a dot for no change.
func (s *Status) changed(letters, path, from string) {
	if len(letters) != 2 {
		return
	}
	for i, list := range []*[]Change{&s.Staged, &s.Unstaged} {
		letter := letters[i : i+1]
		if letter == "." {
			continue
		}
		c := Change{Path: path, Kind: letter}
		if letter == "R" || letter == "C" {
			c.From = from
		}
		s.add(list, c)
	}
}
