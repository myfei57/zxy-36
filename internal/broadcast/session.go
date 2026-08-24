package broadcast

import (
	"context"
	"fmt"
	"strings"

	"v2xrsu/internal/audit"
	"v2xrsu/internal/msg"
	"v2xrsu/internal/relay"
	"v2xrsu/internal/seq"
	"v2xrsu/internal/store"
)

// Session is one broadcast worker: it assigns a sequence number, signs the
// message and dispatches it to OBUs or the relay network.
type Session struct {
	seq    *seq.Allocator
	signer *Signer
	relay  *relay.Service
	json   *store.JSONStore
	audit  *audit.Service
	msgs   *msg.Service
}

// NewSession wires a broadcast session.
func NewSession(alloc *seq.Allocator, signer *Signer, relaySvc *relay.Service, json *store.JSONStore, auditSvc *audit.Service, msgs *msg.Service) *Session {
	return &Session{seq: alloc, signer: signer, relay: relaySvc, json: json, audit: auditSvc, msgs: msgs}
}

// Broadcast allocates a fresh sequence number and dispatches the message. The
// number is reserved under the allocator lock and only committed once the
// message is durably persisted; on any failure the reservation is rewound, so
// a dropped write never leaves a gap the OBU would report as a lost packet.
func (s *Session) Broadcast(ctx context.Context, m *msg.Message) error {
	// Stamp the message first so the persisted form is final and signed.
	m.State = msg.StateBroadcast
	if err := s.signer.Sign(m); err != nil {
		return err
	}
	_, err := s.seq.Allocate(func(n uint64) error {
		m.Seq = n
		return s.persist(ctx, m)
	})
	if err != nil {
		m.Seq = 0
		return err
	}
	return nil
}

// persist is the durable step invoked from inside the allocator lock. It writes
// the broadcast receipt and the message record, then records the audit event.
func (s *Session) persist(ctx context.Context, m *msg.Message) error {
	if strings.HasPrefix(m.Target, "link:") {
		linkID := strings.TrimPrefix(m.Target, "link:")
		if err := s.relay.Rebroadcast(linkID, m); err != nil {
			return err
		}
		return s.msgs.Update(m)
	}
	if err := s.json.Save(fmt.Sprintf("broadcast/sent/%s.json", m.ID), m); err != nil {
		return err
	}
	if _, err := s.audit.Record("broadcast", fmt.Sprintf("msg=%s seq=%d target=%s", m.ID, m.Seq, m.Target)); err != nil {
		return err
	}
	return s.msgs.Update(m)
}

// Submit signs and dispatches a message that already carries its sequence
// number (the batch path allocates and persists before submitting).
func (s *Session) Submit(ctx context.Context, m *msg.Message) error {
	if m.Seq == 0 {
		return fmt.Errorf("message %s has no sequence number", m.ID)
	}
	if err := s.signer.Sign(m); err != nil {
		return err
	}
	m.State = msg.StateBroadcast
	return s.persist(ctx, m)
}
