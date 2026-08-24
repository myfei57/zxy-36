package ns

import (
	"sync"

	"v2xrsu/internal/store"
)

const topologyDoc = "ns/topology.json"

// TopologySnapshot is an immutable view of the relay adjacency map.
type TopologySnapshot struct {
	Version int64               `json:"version"`
	Edges   map[string][]string `json:"edges"`
}

// HasEdge reports whether from lists to as a direct neighbor.
func (s TopologySnapshot) HasEdge(from, to string) bool {
	for _, next := range s.Edges[from] {
		if next == to {
			return true
		}
	}
	return false
}

// Topology keeps the current relay graph and a version counter so consumers can
// detect route changes.
type Topology struct {
	mu      sync.RWMutex
	json    *store.JSONStore
	version int64
	edges   map[string][]string
}

// NewTopology restores the graph from disk.
func NewTopology(json *store.JSONStore) *Topology {
	t := &Topology{json: json, edges: map[string][]string{}}
	var snap TopologySnapshot
	if err := json.Load(topologyDoc, &snap); err == nil {
		t.version = snap.Version
		t.edges = snap.Edges
		if t.edges == nil {
			t.edges = map[string][]string{}
		}
	}
	return t
}

// Update replaces the graph and bumps the version.
func (t *Topology) Update(edges map[string][]string) (int64, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	oldVersion := t.version
	oldEdges := t.edges
	t.version++
	next := normalizeEdges(edges)
	t.edges = next
	if err := t.json.Save(topologyDoc, TopologySnapshot{Version: t.version, Edges: next}); err != nil {
		t.version = oldVersion
		t.edges = oldEdges
		return 0, err
	}
	return t.version, nil
}

// Version returns the current graph version.
func (t *Topology) Version() int64 {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.version
}

// HasEdge reports a direct neighbor relation in the live graph.
func (t *Topology) HasEdge(from, to string) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return contains(t.edges[from], to)
}

// Snapshot returns an immutable copy of the graph.
func (t *Topology) Snapshot() TopologySnapshot {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return TopologySnapshot{Version: t.version, Edges: cloneEdges(t.edges)}
}

func normalizeEdges(edges map[string][]string) map[string][]string {
	out := make(map[string][]string, len(edges))
	for from, list := range edges {
		seen := map[string]bool{}
		for _, to := range list {
			if to == from || seen[to] {
				continue
			}
			seen[to] = true
			out[from] = append(out[from], to)
		}
	}
	return out
}

func cloneEdges(edges map[string][]string) map[string][]string {
	out := make(map[string][]string, len(edges))
	for from, list := range edges {
		out[from] = append([]string(nil), list...)
	}
	return out
}

func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}
