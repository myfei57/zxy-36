package cert

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"

	"v2xrsu/internal/clock"
	"v2xrsu/internal/store"
)

// CertState drives the rollover state machine.
type CertState string

const (
	StateValid          CertState = "valid"
	StatePendingRollover CertState = "pending-rollover"
	StateActiveNew      CertState = "active-new"
)

// Cert is one signing certificate issued to an RSU.
type Cert struct {
	ID        string    `json:"id"`
	Version   string    `json:"version"`
	RSUID     string    `json:"rsu_id"`
	Secret    string    `json:"secret"`
	IssuedAt  time.Time `json:"issued_at"`
	ExpiresAt time.Time `json:"expires_at"`
	State     CertState `json:"state"`
}

// Sign computes the message signature with this certificate's key.
func (c *Cert) Sign(payload []byte) string {
	sum := sha256.Sum256(append([]byte(c.Secret), payload...))
	return hex.EncodeToString(sum[:])
}

// VerifySignature checks a signature against this certificate.
func VerifySignature(c *Cert, payload []byte, signature string) bool {
	if c == nil {
		return false
	}
	return c.Sign(payload) == signature
}

type persistedState struct {
	ActiveID  string  `json:"active_id"`
	PendingID string  `json:"pending_id"`
	Certs     []*Cert `json:"certs"`
}

// Manager owns the certificate catalog, the active signing key and the staged
// rollover state.
type Manager struct {
	mu      sync.Mutex
	json    *store.JSONStore
	clk     clock.Clock
	active  *Cert
	pending *Cert
	all     map[string]*Cert
}

// NewManager restores certificates from disk.
func NewManager(json *store.JSONStore, clk clock.Clock) (*Manager, error) {
	m := &Manager{json: json, clk: clk, all: map[string]*Cert{}}
	var state persistedState
	if err := json.Load("certs/state.json", &state); err == nil {
		for _, c := range state.Certs {
			m.all[c.ID] = c
		}
		if c, ok := m.all[state.ActiveID]; ok {
			m.active = c
		}
		if c, ok := m.all[state.PendingID]; ok {
			m.pending = c
		}
	}
	return m, nil
}

// Issue creates the first certificate for an RSU and makes it active.
func (m *Manager) Issue(rsuID string, ttl time.Duration) (*Cert, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if rsuID == "" {
		return nil, fmt.Errorf("rsu id is required")
	}
	c := &Cert{
		ID:        uuid.NewString(),
		Version:   fmt.Sprintf("v1-%s", rsuID),
		RSUID:     rsuID,
		Secret:    uuid.NewString() + uuid.NewString(),
		IssuedAt:  m.clk.Now(),
		ExpiresAt: m.clk.Now().Add(ttl),
		State:     StateValid,
	}
	m.all[c.ID] = c
	m.active = c
	if err := m.persistLocked(); err != nil {
		delete(m.all, c.ID)
		if m.active == c {
			m.active = nil
		}
		return nil, err
	}
	return c, nil
}

// SigningCert returns the certificate the broadcaster must use right now.
func (m *Manager) SigningCert() *Cert {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.active
}

// PendingCert returns the staged certificate waiting for activation.
func (m *Manager) PendingCert() *Cert {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.pending
}

// State returns the current rollover state.
func (m *Manager) State() CertState {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.pending != nil {
		return StatePendingRollover
	}
	if m.active != nil {
		return StateActiveNew
	}
	return StateValid
}

// Lookup returns one certificate by id.
func (m *Manager) Lookup(id string) (*Cert, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.all[id]
	if !ok {
		return nil, fmt.Errorf("certificate %s not found", id)
	}
	return c, nil
}

// List returns the certificate catalog ordered by issued time.
func (m *Manager) List() []Cert {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Cert, 0, len(m.all))
	for _, c := range m.all {
		out = append(out, *c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].IssuedAt.Before(out[j].IssuedAt) })
	return out
}

func (m *Manager) persistLocked() error {
	state := persistedState{Certs: make([]*Cert, 0, len(m.all))}
	if m.active != nil {
		state.ActiveID = m.active.ID
	}
	if m.pending != nil {
		state.PendingID = m.pending.ID
	}
	for _, c := range m.all {
		state.Certs = append(state.Certs, c)
	}
	return m.json.Save("certs/state.json", state)
}
