package msg

import "sync"

// Dedup tracks messages already forwarded so concurrent relay workers never
// deliver the same event twice.
type Dedup struct {
	mu   sync.Mutex
	seen map[string]bool
}

// NewDedup creates an empty forwarded-mark set.
func NewDedup() *Dedup {
	return &Dedup{seen: map[string]bool{}}
}

// Mark records id as forwarded and reports whether this call was the first.
func (d *Dedup) Mark(id string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.seen[id] {
		return false
	}
	d.seen[id] = true
	return true
}

// Count returns the number of marked messages.
func (d *Dedup) Count() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.seen)
}
