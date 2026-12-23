package session

import (
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

const (
	// Every agent redraws a timer or spinner about once a second while it works.
	quietAfter = 2 * time.Second
	maxTitle   = 80
	shellID    = "terminal"
)

// Signals is what a Host can observe about a running CLI.
type Signals struct {
	// Title is what the CLI set as its window title.
	Title string
	// Program is the name of the process in front.
	Program string
	// Task is the first message sent through Urca.
	Task       string
	LastOutput time.Time
}

func (s Signals) working(now time.Time) bool { return now.Sub(s.LastOutput) <= quietAfter }

// title describes what a session is about, or is empty if nothing is known.
func (s Session) title(harnessName string) string {
	if s.HarnessID == shellID {
		// Shells put the user and folder in the title, which says little.
		if name := strings.TrimPrefix(s.Signals.Program, "-"); name != filepath.Base(os.Getenv("SHELL")) {
			return name
		}
		return ""
	}
	folder := filepath.Base(s.Folder())
	title := stripMarks(s.Signals.Title)
	title = strings.TrimSpace(strings.TrimSuffix(title, "| "+folder)) // Codex adds the folder.
	host, _ := os.Hostname()
	for _, empty := range []string{"", folder, harnessName, host, s.HarnessID} {
		if strings.EqualFold(title, empty) {
			return s.Signals.Task
		}
	}
	return shorten(title)
}

// stripMarks removes the spinner, logo or emoji that agents put before a title.
func stripMarks(title string) string {
	isMark := func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune(`"'([/~.`, r)
	}
	title = strings.TrimLeftFunc(title, isMark)
	if rest, ok := strings.CutPrefix(title, "π "); ok { // The logo of Pi and OMP.
		title = strings.TrimLeftFunc(rest, isMark)
	}
	return strings.TrimSpace(title)
}

// TaskFrom returns a name for the work a message asks for. It is empty for
// commands and for short answers such as "yes".
func TaskFrom(message string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(message), "\n")
	first = strings.TrimSpace(first)
	if strings.HasPrefix(first, "/") || !strings.Contains(first, " ") {
		return ""
	}
	return shorten(first)
}

func shorten(s string) string {
	if r := []rune(s); len(r) > maxTitle {
		return string(r[:maxTitle-1]) + "…"
	}
	return s
}
