package cli

import (
	"sync"
	"time"
)

const keepFor = 5 * time.Minute

// Kept remembers what each CLI answered for a few minutes. The zero value is ready.
type Kept[T any] struct {
	mu      sync.Mutex
	answers map[string]*answer[T]
}

// answer has its own lock, so a slow CLI does not hold up the others.
type answer[T any] struct {
	mu     sync.Mutex
	value  T
	readAt time.Time
}

// Get returns what is kept under the id, or else what read returns. A failure is
// not kept, so the next call tries again.
func (k *Kept[T]) Get(id string, read func() (T, error)) (T, error) {
	k.mu.Lock()
	if k.answers == nil {
		k.answers = map[string]*answer[T]{}
	}
	a := k.answers[id]
	if a == nil {
		a = &answer[T]{}
		k.answers[id] = a
	}
	k.mu.Unlock()

	a.mu.Lock()
	defer a.mu.Unlock()
	if time.Since(a.readAt) < keepFor {
		return a.value, nil
	}
	value, err := read()
	if err != nil {
		var none T
		return none, err
	}
	a.value, a.readAt = value, time.Now()
	return value, nil
}
