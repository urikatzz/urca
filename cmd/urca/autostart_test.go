package main

import (
	"os"
	"path/filepath"
	"testing"

	"urca/internal/harness"
)

func TestRefreshPathFindsAgentsInNewFolders(t *testing.T) {
	home, tools := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(tools, "newagent"), []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".zshrc"), []byte("export PATH=\""+tools+":$PATH\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHELL", "/bin/zsh")
	t.Setenv("PATH", "/usr/bin:/bin")
	registry, err := harness.NewRegistry([]harness.Harness{{ID: "newagent", Command: "newagent"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := registry.Find("newagent"); err == nil {
		t.Fatal("found before its folder was on PATH")
	}
	refreshPath(home)
	if _, err := registry.Find("newagent"); err != nil {
		t.Error(err)
	}
}

func TestRefreshPathKeepsTheSavedPathWhenTheShellFails(t *testing.T) {
	t.Setenv("SHELL", "/usr/bin/false")
	t.Setenv("PATH", "/saved")
	refreshPath(t.TempDir())
	if got := os.Getenv("PATH"); got != "/saved" {
		t.Errorf("PATH is %q", got)
	}
}
