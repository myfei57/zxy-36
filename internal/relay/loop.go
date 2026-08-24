package relay

import (
	"errors"
	"sync"

	"v2xrsu/internal/ns"
)

// ErrLoopDetected is returned when forwarding would revisit a node.
var ErrLoopDetected = errors.New("relay loop detected")

// LoopGuard evaluates the relay path against the current topology snapshot.
type LoopGuard struct {
	mu      sync.Mutex
	topo    *ns.Topology
	version int64
	snap    ns.TopologySnapshot
}

// NewLoopGuard captures the initial topology.
func NewLoopGuard(topo *ns.Topology) *LoopGuard {
	return &LoopGuard{topo: topo, version: topo.Version(), snap: topo.Snapshot()}
}

// refresh pulls the current topology snapshot when its version has moved on,
// so a guard built before a topology change never judges forwarding against a
// stale adjacency map.
func (g *LoopGuard) refresh() {
	if cur := g.topo.Version(); cur != g.version {
		g.snap = g.topo.Snapshot()
		g.version = cur
	}
}

// WouldLoop reports whether forwarding to next would send the message back to a
// node it already visited, using the current topology.
func (g *LoopGuard) WouldLoop(visited []string, next string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.refresh()
	for _, node := range visited {
		if node == next {
			return true
		}
		if g.snap.HasEdge(next, node) {
			return true
		}
	}
	return false
}
