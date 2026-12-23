package commands

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"urca/internal/harness"
)

// fromFiles reads the commands and skills that are files below the folders. It
// never runs anything, because a project can come from anywhere.
func fromFiles(source harness.CommandSource, folders ...string) []Command {
	var found []Command
	for _, folder := range folders {
		each(folder, source.Files, func(path, inside string) {
			_, description := frontMatter(path)
			name := strings.TrimSuffix(inside, filepath.Ext(inside))
			// CLIs write a command in a subfolder as folder:command.
			name = strings.ReplaceAll(name, string(filepath.Separator), ":")
			found = append(found, Command{Name: name, Description: description})
		})
		each(folder, source.Skills, func(path, _ string) {
			if name, description := frontMatter(path); name != "" {
				slug := strings.NewReplacer(" ", "-", "_", "-").Replace(strings.ToLower(name))
				found = append(found, Command{Name: source.SkillPrefix + slug, Description: description})
			}
		})
	}
	return found
}

// each calls use for every file that matches a pattern. inside is its path below
// the fixed part of the pattern.
func each(folder string, patterns []string, use func(path, inside string)) {
	for _, pattern := range patterns {
		fixed, _, _ := strings.Cut(pattern, "*")
		base := filepath.Join(folder, fixed)
		paths, _ := filepath.Glob(filepath.Join(folder, pattern)) // The patterns are fixed and valid.
		for _, path := range paths {
			// Opening something else, such as a pipe, could wait forever.
			if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
				continue
			}
			if inside, err := filepath.Rel(base, path); err == nil {
				use(path, inside)
			}
		}
	}
}

// frontMatter reads the name and description between the "---" lines at the top.
func frontMatter(path string) (name, description string) {
	file, err := os.Open(path)
	if err != nil {
		return "", ""
	}
	defer file.Close()
	lines := bufio.NewScanner(file)
	if !lines.Scan() || strings.TrimSpace(lines.Text()) != "---" {
		return "", ""
	}
	for lines.Scan() && strings.TrimSpace(lines.Text()) != "---" {
		key, value, _ := strings.Cut(lines.Text(), ":")
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		switch key {
		case "name":
			name = value
		case "description":
			description = strings.TrimLeft(value, ">|-") // A text that starts on the next line.
		}
	}
	return name, description
}
