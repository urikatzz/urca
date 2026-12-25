package tmux

import (
	"slices"
	"testing"

	"urca/internal/session"
)

func TestPastes(t *testing.T) {
	a, b := session.Attachment{Path: "/a.png", Picture: true}, session.Attachment{Path: "/b.png", Picture: true}
	pdf, mp3 := session.Attachment{Path: "/c.pdf"}, session.Attachment{Path: "/d.mp3"}
	for _, c := range []struct {
		text     string
		attached []session.Attachment
		want     []string
	}{
		{"", nil, nil},
		{"/model", nil, []string{"/model"}},
		{"what is it", []session.Attachment{a, b}, []string{"/a.png", " ", "/b.png", " ", "what is it"}},
		{"", []session.Attachment{a}, []string{"/a.png", " "}},
		{"/review this", []session.Attachment{a}, []string{"/review this ", "/a.png", " "}},
		{"", []session.Attachment{pdf, mp3}, []string{"Attached files: /c.pdf /d.mp3"}},
		{"sum it up", []session.Attachment{pdf, a}, []string{"/a.png", " ", "sum it up\n\nAttached files: /c.pdf"}},
		{"/review this", []session.Attachment{a, pdf}, []string{"/review this /c.pdf ", "/a.png", " "}},
	} {
		var got []string
		for _, p := range pastes(c.text, c.attached) {
			got = append(got, p.text)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%q: %q", c.text, got)
		}
	}
}
