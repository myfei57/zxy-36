package rsu

import (
	"fmt"

	"github.com/google/uuid"
)

// allowedTransitions guards the RSU state machine.
var allowedTransitions = map[State]map[State]bool{
	StateRegistered: {StateOnline: true, StateOffline: true, StateMaintenance: true},
	StateOnline:     {StateOffline: true, StateMaintenance: true, StateRegistered: true},
	StateOffline:    {StateOnline: true, StateMaintenance: true},
	StateMaintenance: {StateOnline: true, StateOffline: true},
}

// SetState applies a guarded lifecycle transition.
func (r *Registry) SetState(id string, next State) (RSU, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.all[id]
	if !ok {
		return RSU{}, fmt.Errorf("rsu %s not found", id)
	}
	if item.State == next {
		return *item, nil
	}
	if !allowedTransitions[item.State][next] {
		return RSU{}, fmt.Errorf("invalid rsu transition %s -> %s", item.State, next)
	}
	item.State = next
	item.UpdatedAt = r.clk.Now()
	if err := r.persistLocked(); err != nil {
		return RSU{}, err
	}
	return *item, nil
}

func newID() string {
	return uuid.NewString()
}
