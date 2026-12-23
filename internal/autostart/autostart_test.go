package autostart

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlistIsValidAndKeepsSpecialCharacters(t *testing.T) {
	s := Service{Program: "/a & b/urca", Args: []string{"serve"}, LogFile: "/tmp/<log>", Env: map[string]string{"PATH": `/x "y"`}}
	file := filepath.Join(t.TempDir(), "x.plist")
	if err := os.WriteFile(file, s.plist(), 0o600); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{
		"ProgramArguments.0": s.Program, "ProgramArguments.1": "serve", "StandardOutPath": s.LogFile,
		"EnvironmentVariables.PATH": s.Env["PATH"], "KeepAlive": "true", "AbandonProcessGroup": "true",
	} {
		out, err := exec.Command("plutil", "-extract", key, "raw", file).CombinedOutput()
		if got := strings.TrimSpace(string(out)); err != nil || got != want {
			t.Errorf("%s: got %q, want %q (%v)", key, got, want, err)
		}
	}
}

func TestLoginPathIgnoresOtherOutput(t *testing.T) {
	home := t.TempDir()
	rc := "echo welcome\nexport PATH=\"/my tools:$PATH\"\n"
	if err := os.WriteFile(filepath.Join(home, ".zshrc"), []byte(rc), 0o600); err != nil {
		t.Fatal(err)
	}
	path, err := LoginPath(home, "someone", "/bin/zsh")
	if err != nil || !strings.HasPrefix(path, "/my tools:") {
		t.Fatalf("%q %v", path, err)
	}
}
