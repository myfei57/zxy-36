package broadcast

import (
	"errors"
	"sort"
	"sync"
)

// ErrWindowClosed is returned when acknowledging into a closed window.
var ErrWindowClosed = errors.New("broadcast window is closed")

// TargetWindow aggregates sent and acked counts per target.
type TargetWindow struct {
	Target string `json:"target"`
	Sent   int    `json:"sent"`
	Acked  int    `json:"acked"`
	Closed bool   `json:"closed"`
}

// WindowTracker tracks broadcast windows per target.
type WindowTracker struct {
	mu      sync.Mutex
	windows map[string]*TargetWindow
}

// NewWindowTracker creates an empty tracker.
func NewWindowTracker() *WindowTracker {
	return &WindowTracker{windows: map[string]*TargetWindow{}}
}

// RecordSent increments the sent counter for target.
func (t *WindowTracker) RecordSent(target string, count int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	w := t.windowLocked(target)
	w.Sent += count
}

// RecordAck increments the acked counter unless the window is closed.
func (t *WindowTracker) RecordAck(target string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	w := t.windowLocked(target)
	if w.Closed {
		return ErrWindowClosed
	}
	w.Acked++
	return nil
}

// Close marks a window closed; late acks are rejected.
func (t *WindowTracker) Close(target string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	w := t.windowLocked(target)
	w.Closed = true
	return nil
}

// All returns every tracked window.
func (t *WindowTracker) All() []TargetWindow {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]TargetWindow, 0, len(t.windows))
	for _, w := range t.windows {
		out = append(out, *w)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Target < out[j].Target })
	return out
}

func (t *WindowTracker) windowLocked(target string) *TargetWindow {
	w, ok := t.windows[target]
	if !ok {
		w = &TargetWindow{Target: target}
		t.windows[target] = w
	}
	return w
}
