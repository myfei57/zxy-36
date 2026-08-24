package rsu

import "fmt"

// Heartbeat records a keepalive from one RSU.
func (r *Registry) Heartbeat(id string) (RSU, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.all[id]
	if !ok {
		return RSU{}, fmt.Errorf("rsu %s not found", id)
	}
	item.LastHeartbeat = r.clk.Now()
	item.HeartbeatCount++
	item.UpdatedAt = r.clk.Now()
	if item.State == StateOffline || item.State == StateRegistered {
		item.State = StateOnline
	}
	if err := r.persistLocked(); err != nil {
		return RSU{}, err
	}
	return *item, nil
}
