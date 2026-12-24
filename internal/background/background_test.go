package background

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"urca/internal/harness"
	"urca/internal/session"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestBrief(t *testing.T) {
	s := NewStore(t.TempDir())
	if b, err := s.Brief("/a/game"); err != nil || b != (harness.Brief{}) {
		t.Fatalf("empty: %+v %v", b, err)
	}
	must(t, s.Write("/a/game", "  Use tabs.\n"))
	b, err := s.Brief("/a/game")
	if err != nil || !strings.HasSuffix(b.Text, "\n\nUse tabs.") || b.Folder == "" || b.File == "" {
		t.Fatalf("%+v %v", b, err)
	}
	must(t, s.AddFile("/a/game", "plan \u202fשלום (1).txt", strings.NewReader("old")))
	must(t, s.AddFile("/a/game", "plan \u202fשלום (1).txt", strings.NewReader("newer")))
	b, err = s.Brief("/a/game")
	must(t, err)
	if !strings.Contains(b.Text, b.Folder+"\n") || !strings.HasSuffix(b.Text, "\n- plan \u202fשלום (1).txt") {
		t.Errorf("%+v", b)
	}
	if text, _ := os.ReadFile(b.File); string(text) != b.Text+"\n" {
		t.Errorf("file: %q", text)
	}
	if text, _ := os.ReadFile(filepath.Join(b.Folder, "plan \u202fשלום (1).txt")); string(text) != "newer" {
		t.Errorf("reference: %q", text)
	}
	// Another project of the same name has its own.
	if other, _ := s.Read("/b/game"); other.Instructions != "" || len(other.Files) != 0 {
		t.Errorf("%+v", other)
	}
	must(t, s.RemoveFile("/a/game", "plan \u202fשלום (1).txt"))
	must(t, s.Write("/a/game", " "))
	must(t, s.Write("/a/game", ""))
	if b, err := s.Brief("/a/game"); err != nil || b != (harness.Brief{}) {
		t.Errorf("after removing: %+v %v", b, err)
	}
}

func TestRefuses(t *testing.T) {
	root := t.TempDir()
	s := NewStore(filepath.Join(root, "context"))
	var refusal session.Refusal
	for _, name := range []string{"", ".", "..", ".env", "../x", "a/b", "a\nb", "a\u2028b", "a\x00", "\xff", strings.Repeat("x", maxName+1)} {
		if err := s.AddFile("/a", name, strings.NewReader("x")); !errors.As(err, &refusal) {
			t.Errorf("add %q: %v", name, err)
		}
		if err := s.RemoveFile("/a", name); !errors.As(err, &refusal) {
			t.Errorf("remove %q: %v", name, err)
		}
	}
	for _, text := range []string{"a\x00", strings.Repeat("x", maxInstructions+1)} {
		if err := s.Write("/a", text); !errors.As(err, &refusal) {
			t.Errorf("%.10q: %v", text, err)
		}
	}
	// Half an upload leaves nothing.
	if err := s.AddFile("/a", "x", iotest.TimeoutReader(iotest.OneByteReader(strings.NewReader("xyz")))); err == nil {
		t.Error("accepted half a file")
	}
	if b, _ := s.Read("/a"); len(b.Files) != 0 {
		t.Errorf("%+v", b)
	}
	if left, _ := filepath.Glob(filepath.Join(s.folderOf("/a"), filesFolder, ".*")); len(left) != 0 {
		t.Errorf("left %q", left)
	}
}

func TestNamesOnlySoManyFiles(t *testing.T) {
	b := Background{}
	for range 100 {
		b.Files = append(b.Files, File{Name: strings.Repeat("x", 100)})
	}
	if text := b.brief("/f"); len(text) > maxNames+400 || !strings.HasSuffix(text, "- and 62 more") {
		t.Errorf("%d %s", len(text), text[len(text)-30:])
	}
}
