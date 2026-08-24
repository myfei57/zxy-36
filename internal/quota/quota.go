package quota

import (
	"fmt"
	"sync"
	"time"

	"v2xrsu/internal/clock"
	"v2xrsu/internal/store"
)

const quotaDoc = "quota/state.json"

// Gate tracks how many pending messages each target may hold.
type Gate struct {
	mu             sync.Mutex
	json           *store.JSONStore
	clk            clock.Clock
	limitPerTarget int
	used           map[string]int
}

// NewGate restores per-target usage from disk.
func NewGate(json *store.JSONStore, clk clock.Clock, limitPerTarget int) *Gate {
	if limitPerTarget <= 0 {
		limitPerTarget = 64
	}
	g := &Gate{
		json:           json,
		clk:            clk,
		limitPerTarget: limitPerTarget,
		used:           map[string]int{},
	}
	g.reload()
	return g
}

// Allow reserves one slot for target.
func (g *Gate) Allow(target string) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.used[target] >= g.limitPerTarget {
		return fmt.Errorf("message quota exhausted for %s (%d/%d)", target, g.used[target], g.limitPerTarget)
	}
	g.used[target]++
	if err := g.persistLocked(); err != nil {
		g.used[target]--
		return err
	}
	return nil
}

// Release frees one slot for target.
func (g *Gate) Release(target string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.used[target] > 0 {
		g.used[target]--
	}
	_ = g.persistLocked()
}

// SetLimit replaces the per-target cap.
func (g *Gate) SetLimit(limit int) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if limit <= 0 {
		return fmt.Errorf("quota limit must be positive")
	}
	g.limitPerTarget = limit
	return g.persistLocked()
}

// Usage returns used and limit for one target.
func (g *Gate) Usage(target string) (int, int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.used[target], g.limitPerTarget
}

// Targets returns every target with a nonzero count.
func (g *Gate) Targets() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make([]string, 0, len(g.used))
	for target, count := range g.used {
		if count > 0 {
			out = append(out, target)
		}
	}
	return out
}

func (g *Gate) reload() {
	var state struct {
		Limit     int            `json:"limit"`
		Used      map[string]int `json:"used"`
		UpdatedAt time.Time      `json:"updated_at"`
	}
	if err := g.json.Load(quotaDoc, &state); err != nil {
		return
	}
	if state.Limit > 0 {
		g.limitPerTarget = state.Limit
	}
	g.used = state.Used
	if g.used == nil {
		g.used = map[string]int{}
	}
}

func (g *Gate) persistLocked() error {
	return g.json.Save(quotaDoc, struct {
		Limit     int            `json:"limit"`
		Used      map[string]int `json:"used"`
		UpdatedAt time.Time      `json:"updated_at"`
	}{Limit: g.limitPerTarget, Used: g.used, UpdatedAt: g.clk.Now()})
}
