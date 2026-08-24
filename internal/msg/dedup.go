package msg

// Dedup tracks messages already forwarded so concurrent relay workers never
// deliver the same event twice.
type Dedup struct {
	seen map[string]bool
}

// NewDedup creates an empty forwarded-mark set.
func NewDedup() *Dedup {
	return &Dedup{seen: map[string]bool{}}
}

// Mark records id as forwarded and reports whether this call was the first.
func (d *Dedup) Mark(id string) bool {
	if d.seen[id] {
		return false
	}
	d.seen[id] = true
	return true
}

// Seen reports whether id was already marked.
func (d *Dedup) Seen(id string) bool {
	return d.seen[id]
}

// Count returns the number of marked messages.
func (d *Dedup) Count() int {
	return len(d.seen)
}
