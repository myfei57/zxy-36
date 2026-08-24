package seq

import (
	"fmt"
	"sync"
)

// Allocator hands out strictly increasing, gap-free sequence numbers. Callers
// reserve one number with Next and must Commit it only after the message is
// durably persisted, or Rollback it when the write fails.
type Allocator struct {
	mu   sync.Mutex
	next uint64
}

// NewAllocator starts the counter at start.
func NewAllocator(start uint64) *Allocator {
	return &Allocator{next: start}
}

// Next reserves the next number and advances the reservation cursor.
func (a *Allocator) Next() (uint64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	n := a.next
	a.next++
	return n, nil
}

// Commit confirms that n was durably assigned.
func (a *Allocator) Commit(n uint64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if n+1 > a.next {
		a.next = n + 1
	}
	return nil
}

// Rollback returns n to the pool so a failed persist does not leave a hole.
func (a *Allocator) Rollback(n uint64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if n >= a.next {
		return fmt.Errorf("cannot rollback %d beyond reservation cursor %d", n, a.next)
	}
	a.next = n
	return nil
}

// Current returns the next number that will be handed out.
func (a *Allocator) Current() uint64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.next
}

// NextBatch reserves count numbers atomically. It takes the allocator lock so
// concurrent callers (e.g. two broadcast sessions running during morning peak)
// cannot observe or advance the same reservation cursor, which would hand the
// same number to more than one message and corrupt downstream deduplication.
func (a *Allocator) NextBatch(count int) ([]uint64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]uint64, count)
	for i := range out {
		out[i] = a.next
		a.next++
	}
	return out, nil
}
