package rsu

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"v2xrsu/internal/clock"
	"v2xrsu/internal/store"
)

const rsuDoc = "rsu/registry.json"

// State is the RSU lifecycle state.
type State string

const (
	StateRegistered State = "registered"
	StateOnline     State = "online"
	StateOffline    State = "offline"
	StateMaintenance State = "maintenance"
)

// RSU is one roadside unit attached to an intersection.
type RSU struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	IntersectionID string    `json:"intersection_id"`
	Area           string    `json:"area"`
	State          State     `json:"state"`
	LastHeartbeat  time.Time `json:"last_heartbeat"`
	HeartbeatCount int       `json:"heartbeat_count"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// RegisterSpec describes a new roadside unit.
type RegisterSpec struct {
	Name           string `json:"name"`
	IntersectionID string `json:"intersection_id"`
	Area           string `json:"area"`
}

// Registry owns the RSU catalog.
type Registry struct {
	mu  sync.Mutex
	json *store.JSONStore
	clk clock.Clock
	all map[string]*RSU
}

// NewRegistry restores the catalog from disk.
func NewRegistry(json *store.JSONStore, clk clock.Clock) *Registry {
	r := &Registry{json: json, clk: clk, all: map[string]*RSU{}}
	var all []RSU
	if err := json.Load(rsuDoc, &all); err == nil {
		for i := range all {
			copy := all[i]
			r.all[copy.ID] = &copy
		}
	}
	return r
}

// Register adds an RSU in registered state.
func (r *Registry) Register(spec RegisterSpec) (RSU, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if spec.Name == "" || spec.IntersectionID == "" {
		return RSU{}, fmt.Errorf("rsu name and intersection are required")
	}
	now := r.clk.Now()
	item := RSU{
		ID:             newID(),
		Name:           spec.Name,
		IntersectionID: spec.IntersectionID,
		Area:           spec.Area,
		State:          StateRegistered,
		LastHeartbeat:  now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	r.all[item.ID] = &item
	if err := r.persistLocked(); err != nil {
		delete(r.all, item.ID)
		return RSU{}, err
	}
	return item, nil
}

// Current returns one RSU.
func (r *Registry) Current(id string) (RSU, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.all[id]
	if !ok {
		return RSU{}, fmt.Errorf("rsu %s not found", id)
	}
	return *item, nil
}

// List returns the catalog ordered by name.
func (r *Registry) List() ([]RSU, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]RSU, 0, len(r.all))
	for _, item := range r.all {
		out = append(out, *item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (r *Registry) persistLocked() error {
	all := make([]RSU, 0, len(r.all))
	for _, item := range r.all {
		all = append(all, *item)
	}
	return r.json.Save(rsuDoc, all)
}
