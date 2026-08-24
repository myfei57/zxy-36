package ns

import (
	"fmt"
	"sort"
	"sync"

	"github.com/google/uuid"

	"v2xrsu/internal/clock"
	"v2xrsu/internal/store"
)

const intersectionsDoc = "ns/intersections.json"

// Registry owns the intersection catalog and the current relay topology.
type Registry struct {
	mu            sync.RWMutex
	json          *store.JSONStore
	clk           clock.Clock
	intersections map[string]*Intersection
	topology      *Topology
}

// NewRegistry restores the catalog from disk.
func NewRegistry(json *store.JSONStore, clk clock.Clock) *Registry {
	r := &Registry{
		json:          json,
		clk:           clk,
		intersections: map[string]*Intersection{},
		topology:      NewTopology(json),
	}
	r.reload()
	return r
}

// Register adds an intersection and persists the catalog.
func (r *Registry) Register(spec Intersection) (Intersection, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if spec.Name == "" || spec.Area == "" {
		return Intersection{}, fmt.Errorf("intersection name and area are required")
	}
	if spec.ID == "" {
		spec.ID = uuid.NewString()
	}
	if _, exists := r.intersections[spec.ID]; exists {
		return Intersection{}, fmt.Errorf("intersection %s already registered", spec.ID)
	}
	if spec.LaneCount <= 0 {
		spec.LaneCount = 2
	}
	spec.CreatedAt = r.clk.Now()
	copy := spec
	r.intersections[copy.ID] = &copy
	if err := r.persistLocked(); err != nil {
		delete(r.intersections, copy.ID)
		return Intersection{}, err
	}
	return copy, nil
}

// Get returns one intersection.
func (r *Registry) Get(id string) (Intersection, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.intersections[id]
	if !ok {
		return Intersection{}, fmt.Errorf("intersection %s not found", id)
	}
	return *item, nil
}

// List returns the catalog ordered by name.
func (r *Registry) List() ([]Intersection, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Intersection, 0, len(r.intersections))
	for _, item := range r.intersections {
		out = append(out, *item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Topology exposes the live relay topology.
func (r *Registry) Topology() *Topology {
	return r.topology
}

// UpdateTopology replaces the relay adjacency map.
func (r *Registry) UpdateTopology(edges map[string][]string) (int64, error) {
	return r.topology.Update(edges)
}

func (r *Registry) reload() {
	var all []Intersection
	if err := r.json.Load(intersectionsDoc, &all); err != nil {
		return
	}
	for i := range all {
		copy := all[i]
		r.intersections[copy.ID] = &copy
	}
}

func (r *Registry) persistLocked() error {
	all := make([]Intersection, 0, len(r.intersections))
	for _, item := range r.intersections {
		all = append(all, *item)
	}
	return r.json.Save(intersectionsDoc, all)
}
