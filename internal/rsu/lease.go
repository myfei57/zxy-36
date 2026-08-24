package rsu

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"v2xrsu/internal/clock"
	"v2xrsu/internal/store"
)

// ErrLeaseExpired is returned when a relay operation needs a live lease.
var ErrLeaseExpired = errors.New("relay lease expired")

// LeaseState drives the relay lease state machine.
type LeaseState string

const (
	LeaseActive   LeaseState = "active"
	LeaseExpiring LeaseState = "expiring"
	LeaseExpired  LeaseState = "expired"
)

// Lease is the forwarding permission for one relay link.
type Lease struct {
	LinkID    string        `json:"link_id"`
	RSUID     string        `json:"rsu_id"`
	State     LeaseState    `json:"state"`
	GrantedAt time.Time     `json:"granted_at"`
	ExpiresAt time.Time     `json:"expires_at"`
	Grace     time.Duration `json:"grace"`
}

// LeaseStore persists and evaluates relay leases.
type LeaseStore struct {
	mu  sync.Mutex
	json *store.JSONStore
	clk clock.Clock
	all map[string]*Lease
}

// NewLeaseStore restores leases from disk.
func NewLeaseStore(json *store.JSONStore, clk clock.Clock) *LeaseStore {
	s := &LeaseStore{json: json, clk: clk, all: map[string]*Lease{}}
	var all []Lease
	if err := json.Load("rsu/leases.json", &all); err == nil {
		for i := range all {
			copy := all[i]
			s.all[copy.LinkID] = &copy
		}
	}
	return s
}

// Grant opens a new lease for a relay link.
func (s *LeaseStore) Grant(linkID, rsuID string, ttl, grace time.Duration) (Lease, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if linkID == "" || rsuID == "" {
		return Lease{}, fmt.Errorf("link and rsu are required for a lease")
	}
	now := s.clk.Now()
	lease := Lease{
		LinkID:    linkID,
		RSUID:     rsuID,
		State:     LeaseActive,
		GrantedAt: now,
		ExpiresAt: now.Add(ttl),
		Grace:     grace,
	}
	s.all[linkID] = &lease
	if err := s.persistLocked(); err != nil {
		delete(s.all, linkID)
		return Lease{}, err
	}
	return lease, nil
}

// Renew extends a lease from the current instant.
func (s *LeaseStore) Renew(linkID string, ttl time.Duration) (Lease, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lease, ok := s.all[linkID]
	if !ok {
		return Lease{}, fmt.Errorf("lease %s not found", linkID)
	}
	lease.ExpiresAt = s.clk.Now().Add(ttl)
	lease.State = LeaseActive
	lease.GrantedAt = s.clk.Now()
	if err := s.persistLocked(); err != nil {
		return Lease{}, err
	}
	return *lease, nil
}

// Expire forcibly revokes a lease.
func (s *LeaseStore) Expire(linkID string) (Lease, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lease, ok := s.all[linkID]
	if !ok {
		return Lease{}, fmt.Errorf("lease %s not found", linkID)
	}
	lease.State = LeaseExpired
	lease.ExpiresAt = s.clk.Now()
	if err := s.persistLocked(); err != nil {
		return Lease{}, err
	}
	return *lease, nil
}

// Current returns the stored lease record.
func (s *LeaseStore) Current(linkID string) (Lease, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lease, ok := s.all[linkID]
	if !ok {
		return Lease{}, fmt.Errorf("lease %s not found", linkID)
	}
	return *lease, nil
}

// State evaluates the lease against the given instant: active before expiry,
// expiring inside the grace window, expired afterwards. A lease that has been
// forcibly revoked (State == LeaseExpired) stays expired regardless of the
// clock, so an explicit Expire cannot be undone by the passage of time.
func (s *LeaseStore) State(linkID string, now time.Time) (LeaseState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	lease, ok := s.all[linkID]
	if !ok {
		return LeaseExpired, fmt.Errorf("lease %s not found", linkID)
	}
	if lease.State == LeaseExpired {
		return LeaseExpired, nil
	}
	switch {
	case now.Before(lease.ExpiresAt):
		return LeaseActive, nil
	case now.Before(lease.ExpiresAt.Add(lease.Grace)):
		return LeaseExpiring, nil
	default:
		return LeaseExpired, nil
	}
}

// List returns all leases.
func (s *LeaseStore) List() ([]Lease, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Lease, 0, len(s.all))
	for _, lease := range s.all {
		out = append(out, *lease)
	}
	return out, nil
}

func (s *LeaseStore) persistLocked() error {
	all := make([]Lease, 0, len(s.all))
	for _, lease := range s.all {
		all = append(all, *lease)
	}
	return s.json.Save("rsu/leases.json", all)
}
