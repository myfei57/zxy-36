package seq

import (
	"fmt"
	"sync"
)

// Allocator hands out strictly increasing sequence numbers. Callers reserve one
// number with Next (or a run with NextBatch), and MUST either Commit it once
// the message is durably persisted or Rollback it when the write fails.
//
// The invariant the OBU side depends on is gap-free numbering: a number is only
// considered "assigned" once the message carrying it is on disk. Reservation
// alone does not advance the durable frontier — Rollback restores the cursor so
// a failed persist does not leave a hole that the terminal would flag as a lost
// packet.
type Allocator struct {
	mu   sync.Mutex
	next uint64
}

// NewAllocator starts the counter at start.
func NewAllocator(start uint64) *Allocator {
	return &Allocator{next: start}
}

// Restore advances the cursor to start, used at boot to resume after the last
// durably persisted number so a restart never hands out a number that is
// already on disk. It only moves the cursor forward.
func (a *Allocator) Restore(start uint64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if start > a.next {
		a.next = start
	}
}

// Allocate reserves one number and binds it to durable persistence: it calls
// persist with the reserved number while still holding the allocator lock, and
// only commits the reservation (leaves the cursor advanced) when persist
// returns nil. On failure the reservation is rolled back in place.
//
// Holding the lock across the durable step is deliberate. The allocator is
// shared between the batch-send path and the background broadcast drainer, so
// reservations can interleave; doing reserve-persist-commit atomically
// guarantees the rolled-back number is always the most recently reserved one,
// which is the only case that keeps the assigned range gap-free. A two-phase
// Next/Rollback cannot guarantee that under concurrency.
func (a *Allocator) Allocate(persist func(uint64) error) (uint64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	n := a.next
	a.next++
	if err := persist(n); err != nil {
		// The number never reached disk: rewind to it so the next allocation
		// reuses it, leaving no hole for the OBU to flag as a lost packet.
		a.next = n
		return 0, err
	}
	return n, nil
}

// Next reserves the next number and advances the reservation cursor. The
// caller must Commit it after durable persistence or Rollback it on failure.
// Prefer Allocate when the persist can be run inline, since Next/Rollback is
// only gap-free when no other reservation interleaves between the two calls.
func (a *Allocator) Next() (uint64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	n := a.next
	a.next++
	return n, nil
}

// Commit confirms that n was durably assigned. Reservation already advanced the
// cursor past n, so this is a no-op kept for callers that want to make the
// durable step explicit; it never moves the cursor backward.
func (a *Allocator) Commit(n uint64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if n+1 > a.next {
		a.next = n + 1
	}
	return nil
}

// Rollback returns n to the pool so a failed persist does not leave a hole.
// Only the most recently reserved, uncommitted number can be rolled back,
// because that is the only case that keeps the assigned range gap-free; under
// concurrency prefer Allocate so the lock spans the durable step.
func (a *Allocator) Rollback(n uint64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if n+1 != a.next {
		return fmt.Errorf("cannot rollback %d: only the last reserved number %d is rollbackable", n, a.next-1)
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

// NextBatch reserves count numbers and advances the cursor for the whole batch
// before any of them is durably persisted. Because a batch reserve cannot be
// rolled back gap-free once later members persist, callers that persist
// incrementally should use Allocate per message instead.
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
