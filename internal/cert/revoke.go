package cert

import (
	"sync"
	"time"

	"v2xrsu/internal/clock"
	"v2xrsu/internal/store"
)

const revokeDoc = "certs/revoked.json"

// Revocation is one revoked certificate entry.
type Revocation struct {
	CertID    string    `json:"cert_id"`
	Reason    string    `json:"reason"`
	RevokedAt time.Time `json:"revoked_at"`
}

// RevocationList is the live revocation source consulted by the verifier.
type RevocationList struct {
	mu      sync.Mutex
	json    *store.JSONStore
	clk     clock.Clock
	version int64
	revoked map[string]Revocation
	latest  map[string]Revocation
}

// NewRevocationList restores the list from disk.
func NewRevocationList(json *store.JSONStore, clk clock.Clock) *RevocationList {
	l := &RevocationList{json: json, clk: clk, revoked: map[string]Revocation{}, latest: map[string]Revocation{}}
	var state struct {
		Version int64                  `json:"version"`
		Revoked map[string]Revocation  `json:"revoked"`
	}
	if err := json.Load(revokeDoc, &state); err == nil {
		l.version = state.Version
		l.latest = state.Revoked
		if l.latest == nil {
			l.latest = map[string]Revocation{}
		}
	}
	return l
}

// Revoke adds a certificate to the list and bumps the version.
func (l *RevocationList) Revoke(certID, reason string) (int64, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, exists := l.latest[certID]; exists {
		return l.version, nil
	}
	l.latest[certID] = Revocation{CertID: certID, Reason: reason, RevokedAt: l.clk.Now()}
	l.version++
	oldVersion := l.version
	oldRevoked := l.latest
	if err := l.persistLocked(); err != nil {
		l.version = oldVersion - 1
		l.latest = oldRevoked
		return 0, err
	}
	return l.version, nil
}

// IsRevoked reports whether certID is currently revoked.
func (l *RevocationList) IsRevoked(certID string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	_, ok := l.revoked[certID]
	return ok
}

// Version returns the current revocation list version.
func (l *RevocationList) Version() int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.version
}

// List returns all revoked certificates.
func (l *RevocationList) List() []Revocation {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]Revocation, 0, len(l.revoked))
	for _, rev := range l.revoked {
		out = append(out, rev)
	}
	return out
}

func (l *RevocationList) persistLocked() error {
	return l.json.Save(revokeDoc, struct {
		Version int64                 `json:"version"`
		Revoked map[string]Revocation `json:"revoked"`
	}{Version: l.version, Revoked: l.latest})
}
