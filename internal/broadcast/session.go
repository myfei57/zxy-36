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

// Broadcast allocates a fresh sequence number and dispatches the message.
func (s *Session) Broadcast(ctx context.Context, m *msg.Message) error {
	numbers, err := s.seq.NextBatch(1)
	if err != nil {
		return err
	}
	if len(numbers) == 0 {
		return fmt.Errorf("sequence allocation failed")
	}
	m.Seq = numbers[0]
	return s.Submit(ctx, m)
}

// Submit signs and dispatches a message that already carries its sequence
// number.
func (s *Session) Submit(ctx context.Context, m *msg.Message) error {
	if m.Seq == 0 {
		return fmt.Errorf("message %s has no sequence number", m.ID)
	}
	if err := s.signer.Sign(m); err != nil {
		return err
	}
	m.State = msg.StateBroadcast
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
	_, err := s.audit.Record("broadcast", fmt.Sprintf("msg=%s seq=%d target=%s", m.ID, m.Seq, m.Target))
	if err != nil {
		return err
	}
	return s.msgs.Update(m)
}
