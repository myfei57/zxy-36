package relay

import (
	"context"
	"errors"
	"fmt"
	"time"

	"v2xrsu/internal/audit"
	"v2xrsu/internal/clock"
	"v2xrsu/internal/msg"
	"v2xrsu/internal/ns"
	"v2xrsu/internal/rsu"
	"v2xrsu/internal/store"
)

// ErrAlreadyForwarded is returned when a duplicate message reaches Handle.
var ErrAlreadyForwarded = errors.New("message already forwarded")

// Service performs relay forwarding with lease, loop and dedup checks.
type Service struct {
	clk    clock.Clock
	leases *rsu.LeaseStore
	topo   *ns.Topology
	dedup  *msg.Dedup
	audit  *audit.Service
	outbox *Outbox
	loop   *LoopGuard
}

// NewService wires the relay worker.
func NewService(json *store.JSONStore, clk clock.Clock, leases *rsu.LeaseStore, topo *ns.Topology, dedup *msg.Dedup, auditSvc *audit.Service) *Service {
	return &Service{
		clk:    clk,
		leases: leases,
		topo:   topo,
		dedup:  dedup,
		audit:  auditSvc,
		outbox: NewOutbox(json),
		loop:   NewLoopGuard(topo),
	}
}

// DedupCount reports how many distinct messages were forwarded.
func (s *Service) DedupCount() int {
	return s.dedup.Count()
}

// Rebroadcast forwards a pending message over a relay link only while the link
// lease is still live.
func (s *Service) Rebroadcast(linkID string, m *msg.Message) error {
	// Re-evaluate the lease against the current instant on every rebroadcast.
	// Caching the decision would let forwarding keep running on a link whose
	// lease expired since the last check, so a relay keeps pushing onto a
	// dead link instead of stopping the moment the lease lapses.
	state, err := s.leases.State(linkID, s.clk.Now())
	if err != nil {
		return err
	}
	if state == rsu.LeaseExpired {
		return rsu.ErrLeaseExpired
	}
	return s.forward(linkID, m)
}

// Handle processes one incoming relayed message with dedup, loop and lease
// checks before forwarding it downstream.
func (s *Service) Handle(linkID string, m *msg.Message) error {
	if !s.dedup.Mark(m.ID) {
		return ErrAlreadyForwarded
	}
	if s.loop.WouldLoop(m.Visited, linkID) {
		return ErrLoopDetected
	}
	state, err := s.leases.State(linkID, s.clk.Now())
	if err != nil {
		return err
	}
	if state == rsu.LeaseExpired {
		return rsu.ErrLeaseExpired
	}
	return s.forward(linkID, m)
}

// Run expires stale leases on a fixed interval.
func (s *Service) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.tick()
		}
	}
}

func (s *Service) tick() {
	leases, err := s.leases.List()
	if err != nil {
		return
	}
	for _, lease := range leases {
		state, stateErr := s.leases.State(lease.LinkID, s.clk.Now())
		if stateErr != nil || state == rsu.LeaseExpired {
			if _, expireErr := s.leases.Expire(lease.LinkID); expireErr == nil {
				_, _ = s.audit.Record("lease", fmt.Sprintf("link=%s expired", lease.LinkID))
			}
		}
	}
}
