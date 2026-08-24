package cert

import "fmt"

// Rotate performs a complete rollover: the next certificate is staged and then
// activated in the same operation, so broadcast signing never stays on the old
// key after the rotation takes effect.
func (m *Manager) Rotate(next *Cert) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if next == nil {
		return fmt.Errorf("rollover certificate is required")
	}
	if next.ID == "" {
		return fmt.Errorf("rollover certificate id is required")
	}
	next.IssuedAt = m.clk.Now()
	next.State = StatePendingRollover
	m.pending = next
	m.all[next.ID] = next
	if err := m.persistLocked(); err != nil {
		delete(m.all, next.ID)
		m.pending = nil
		return err
	}
	m.active = next
	m.pending = nil
	next.State = StateActiveNew
	return m.persistLocked()
}

// Stage queues a certificate for a later explicit activation.
func (m *Manager) Stage(next *Cert) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if next == nil {
		return fmt.Errorf("stage certificate is required")
	}
	next.IssuedAt = m.clk.Now()
	next.State = StatePendingRollover
	m.pending = next
	m.all[next.ID] = next
	return m.persistLocked()
}

// Apply activates the staged certificate.
func (m *Manager) Apply() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.pending == nil {
		return fmt.Errorf("no pending certificate to apply")
	}
	next := m.pending
	m.active = next
	m.pending = nil
	next.State = StateActiveNew
	return m.persistLocked()
}
