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

// WouldLoop reports whether forwarding to next would send the message back to a
// node it already visited, using the current topology.
func (g *LoopGuard) WouldLoop(visited []string, next string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if version := g.topo.Version(); version != g.version {
		g.version = version
		g.snap = g.topo.Snapshot()
	}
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
