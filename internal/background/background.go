// Package background keeps what every agent of a project should know: the owner's
// instructions and reference files. It stays outside the project, so it never gets
// into git.
package background

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"urca/internal/session"
)

const (
	// Every session starts with the instructions, so they cost tokens each time.
	maxInstructions = 20_000
	maxName         = 200
	// maxNames is how many bytes of file names an agent is told at the start.
	maxNames = 4_000
)

// File is one reference file.
type File struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// Background is what the owner added to a project.
type Background struct {
	Instructions string `json:"instructions"`
	Files        []File `json:"files"`
}

// brief puts the background into words for an agent. Files are only named, so that
// large ones do not fill up every session.
func (b Background) brief(folder string) string {
	var parts []string
	if b.Instructions != "" {
		parts = append(parts, "The owner's instructions for every agent in this project:\n\n"+b.Instructions)
	}
	if len(b.Files) > 0 {
		var list strings.Builder
		for i, f := range b.Files {
			if list.Len()+len(f.Name) > maxNames {
				fmt.Fprintf(&list, "\n- and %d more", len(b.Files)-i)
				break
			}
			list.WriteString("\n- " + f.Name)
		}
		parts = append(parts, "The owner added reference files for this project, in the folder "+folder+
			"\nOpen the ones that matter for the task, and do not change them:"+list.String())
	}
	return strings.Join(parts, "\n\n")
}

func checkInstructions(text string) error {
	switch {
	case strings.ContainsRune(text, 0) || !utf8.ValidString(text):
		return session.Refusal("The instructions have a character that cannot be sent.")
	case len(text) > maxInstructions:
		return session.Refusal(fmt.Sprintf("The instructions are too long: %d bytes, and at most %d fit. Put the details in a file and add that.", len(text), maxInstructions))
	}
	return nil
}

// checkName accepts the name of a visible file, without a folder. Names become
// lines of the brief, so they must not have line breaks.
func checkName(name string) error {
	special := func(r rune) bool { return r == '/' || unicode.In(r, unicode.Cc, unicode.Zl, unicode.Zp) }
	if name == "" || len(name) > maxName || !utf8.ValidString(name) || strings.HasPrefix(name, ".") || strings.ContainsFunc(name, special) {
		return session.Refusal("A file cannot have this name here. Rename it first.")
	}
	return nil
}
