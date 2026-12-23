package server

import (
	"testing"
	"time"
)

func TestBatchMakesTheTerminalWaitWhenFull(t *testing.T) {
	b := newBatch()
	b.add(make([]byte, maxPending+1))
	added := make(chan bool, 1)
	go func() { added <- b.add([]byte("x")) }()
	select {
	case <-added:
		t.Fatal("add did not wait")
	case <-time.After(50 * time.Millisecond):
	}
	if got := len(b.take()); got != maxPending+1 {
		t.Fatalf("took %d bytes", got)
	}
	if !<-added {
		t.Fatal("add failed after there was space")
	}
	b.close()
	if b.add([]byte("x")) {
		t.Fatal("add worked after close")
	}
}
