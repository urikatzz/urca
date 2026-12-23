package commands

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// fromFiles makes a command of each file that matches a pattern below a folder.
func fromFiles(patterns []string, folders ...string) []Command {
	var found []Command
	for _, folder := range folders {
		for _, pattern := range patterns {
			paths, _ := filepath.Glob(filepath.Join(folder, pattern)) // The patterns are fixed and valid.
			for _, path := range paths {
				_, description := frontMatter(path)
				name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
				found = append(found, Command{Name: name, Description: description})
			}
		}
	}
	return found
}

// fromSkills makes a command of each skill below home/folder.
func fromSkills(folder, home string) []Command {
	if folder == "" {
		return nil
	}
	var found []Command
	// A skill that cannot be read is only missing from the suggestions.
	_ = filepath.WalkDir(filepath.Join(home, folder), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.Name() != "SKILL.md" {
			return nil
		}
		if name, description := frontMatter(path); name != "" {
			slug := strings.NewReplacer(" ", "-", "_", "-").Replace(strings.ToLower(name))
			found = append(found, Command{Name: slug, Description: description})
		}
		return nil
	})
	return found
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
