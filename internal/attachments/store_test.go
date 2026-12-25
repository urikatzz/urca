package attachments

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var png = "\x89PNG\r\n\x1a\n" + strings.Repeat("x", 2000)

func TestSaveAndFind(t *testing.T) {
	s := NewStore(filepath.Join(t.TempDir(), "new"))
	for _, c := range []struct {
		original, content, end string
		picture                bool
	}{
		{"photo", png, ".png", true},
		{"renamed.pdf", png, ".png", true},
		{"report.pdf", "%PDF-1.7", "-report.pdf", false},
		{"fake.png", "text", "-fake.png", false},
		{"My \"new\" song.mp3", "ID3", "-My-new-song.mp3", false},
		{"חוזה.docx", "PK", "-חוזה.docx", false},
		{"../../etc/x\n.sh", "", "-..-..-etc-x-.sh", false},
		{"", "text", "-unnamed", false},
		{strings.Repeat("界", 300) + ".txt", "text", "界.txt", false},
	} {
		name, err := s.Save(c.original, strings.NewReader(c.content))
		if err != nil || !strings.HasSuffix(name, c.end) {
			t.Errorf("%q: %q %v", c.original, name, err)
			continue
		}
		found, err := s.Find(name)
		if err != nil || found.Picture != c.picture || filepath.Dir(found.Path) != s.folder {
			t.Errorf("%q: %+v %v", c.original, found, err)
			continue
		}
		if data, _ := os.ReadFile(found.Path); string(data) != c.content {
			t.Errorf("%q: %d bytes", c.original, len(data))
		}
		if info, _ := os.Stat(found.Path); info.Mode().Perm() != 0o600 {
			t.Error(info.Mode())
		}
	}
}

func TestFindStaysInTheFolder(t *testing.T) {
	s := NewStore(t.TempDir())
	for _, name := range []string{"", "../x.png", "/etc/hosts", "picture-A.png", "picture-A/../b.png", "picture-A.png\n/x",
		"file-A-x.pdf", "file-A-/../../x.pdf", "file-A-x y.pdf"} {
		if found, err := s.Find(name); !errors.Is(err, ErrNotFound) {
			t.Errorf("%q: %q", name, found.Path)
		}
	}
}

func TestOldAttachmentsGo(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)
	picture, _ := s.Save("a.png", strings.NewReader(png))
	file, _ := s.Save("a.pdf", strings.NewReader("%PDF-1.7"))
	other := filepath.Join(dir, "mine.txt")
	if err := os.WriteFile(other, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{other, filepath.Join(dir, picture), filepath.Join(dir, file)} {
		if err := os.Chtimes(path, time.Time{}, time.Now().Add(-keepFor-time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	recent, _ := s.Save("a.png", strings.NewReader(png))
	for _, old := range []string{picture, file} {
		if _, err := s.Find(old); err == nil {
			t.Errorf("%s is still there", old)
		}
	}
	if _, err := s.Find(recent); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Error("removed a file that is not an attachment")
	}
}
