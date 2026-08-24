package relay

import (
	"time"

	"v2xrsu/internal/rsu"
)

// Link is the console view of one relay lease.
type Link struct {
	LinkID    string         `json:"link_id"`
	RSUID     string         `json:"rsu_id"`
	State     rsu.LeaseState `json:"state"`
	GrantedAt time.Time      `json:"granted_at"`
	ExpiresAt time.Time      `json:"expires_at"`
	Forwarded int            `json:"forwarded"`
}

// Links renders the current lease table.
func (s *Service) Links() ([]Link, error) {
	leases, err := s.leases.List()
	if err != nil {
		return nil, err
	}
	now := s.clk.Now()
	out := make([]Link, 0, len(leases))
	for _, lease := range leases {
		state, stateErr := s.leases.State(lease.LinkID, now)
		if stateErr != nil {
			state = rsu.LeaseExpired
		}
		forwarded, _ := s.outbox.Count(lease.LinkID)
		out = append(out, Link{
			LinkID:    lease.LinkID,
			RSUID:     lease.RSUID,
			State:     state,
			GrantedAt: lease.GrantedAt,
			ExpiresAt: lease.ExpiresAt,
			Forwarded: forwarded,
		})
	}
	return out, nil
}
