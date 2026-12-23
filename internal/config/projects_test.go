package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAddAndRemoveProject(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "my game")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	var c Config
	if added, err := c.AddProject(folder + "/"); err != nil || !added {
		t.Fatalf("%v %v", added, err)
	}
	if added, err := c.AddProject(folder); err != nil || added {
		t.Fatalf("added twice: %v %v", added, err)
	}
	if got := c.ExpandProjects(); len(got) != 1 || got[0].Path != folder {
		t.Fatalf("%+v", got)
	}
	if _, err := c.AddProject(filepath.Join(folder, "missing")); err == nil {
		t.Error("added a folder that does not exist")
	}
	if err := c.RemoveProject(folder); err != nil || len(c.Projects) != 0 {
		t.Fatalf("%v %v", c.Projects, err)
	}
	if err := c.RemoveProject(folder); err == nil {
		t.Error("removed a folder that was not listed")
	}
	if _, err := os.Stat(folder); err != nil {
		t.Error("the folder itself was touched")
	}
}
