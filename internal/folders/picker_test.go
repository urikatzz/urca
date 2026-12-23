package folders

import (
	"context"
	"errors"
	"testing"
)

func answer(out string, err error) *Picker {
	return &Picker{run: func(context.Context) (string, error) { return out, err }}
}

func TestChoose(t *testing.T) {
	if path, err := answer("/Users/me/my game/\n", nil).Choose(t.Context()); err != nil || path != "/Users/me/my game" {
		t.Fatalf("%q %v", path, err)
	}
	if _, err := answer("", ErrCancelled).Choose(t.Context()); !errors.Is(err, ErrCancelled) {
		t.Fatalf("got %v", err)
	}
	if path, err := answer("\n", nil).Choose(t.Context()); err == nil {
		t.Fatalf("accepted %q", path)
	}
}

func TestOnlyOneWindow(t *testing.T) {
	p := &Picker{}
	p.run = func(ctx context.Context) (string, error) {
		_, err := p.Choose(ctx)
		return "", err
	}
	if _, err := p.Choose(t.Context()); !errors.Is(err, ErrOpen) {
		t.Fatalf("got %v", err)
	}
}
