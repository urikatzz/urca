package tmux

import (
	"slices"
	"testing"
)

func TestPastes(t *testing.T) {
	for _, c := range []struct {
		text     string
		pictures []string
		want     []string
	}{
		{"", nil, nil},
		{"/model", nil, []string{"/model"}},
		{"what is it", []string{"/a.png", "/b.png"}, []string{"/a.png", " ", "/b.png", " ", "what is it"}},
		{"", []string{"/a.png"}, []string{"/a.png", " "}},
		{"/review this", []string{"/a.png"}, []string{"/review this ", "/a.png", " "}},
	} {
		var got []string
		for _, p := range pastes(c.text, c.pictures) {
			got = append(got, p.text)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%q: %q", c.text, got)
		}
	}
}
