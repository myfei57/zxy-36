package seq

import "sync"

// MaxSeq is the upper bound of the 32-bit sequence space.
const MaxSeq = uint64(^uint32(0))

// Window tracks the last accepted sequence number and decides whether an
// incoming number is fresh using ring-aware arithmetic, so the space can wrap
// without treating new messages as stale.
type Window struct {
	mu   sync.Mutex
	last uint64
	size uint64
}

// NewWindow creates a receive window of the given size.
func NewWindow(size uint64) *Window {
	if size == 0 {
		size = 100
	}
	return &Window{size: size}
}

// Accepts reports whether seq is newer than the last accepted number, taking
// wraparound into account.
func (w *Window) Accepts(seq uint64) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if seq == w.last {
		return false
	}
	diff := (seq - w.last) & MaxSeq
	return diff > 0 && diff <= w.size
}

// Note advances the last accepted number when seq is fresh.
func (w *Window) Note(seq uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if seq == w.last {
		return
	}
	diff := (seq - w.last) & MaxSeq
	if diff > 0 && diff <= w.size {
		w.last = seq
	}
}

// Set replaces the last accepted number unconditionally (restart recovery).
func (w *Window) Set(seq uint64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.last = seq
}

// Last returns the last accepted number.
func (w *Window) Last() uint64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.last
}
