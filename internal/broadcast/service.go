package broadcast

import (
	"context"
	"fmt"
	"time"

	"v2xrsu/internal/audit"
	"v2xrsu/internal/msg"
)

// Service drains the priority queue through a broadcast session and keeps the
// per-target windows.
type Service struct {
	queue   *Queue
	session *Session
	tracker *WindowTracker
	audit   *audit.Service
	msgs    *msg.Service
}

// NewService wires queue draining and window tracking.
func NewService(queue *Queue, session *Session, tracker *WindowTracker, auditSvc *audit.Service, msgs *msg.Service) *Service {
	return &Service{queue: queue, session: session, tracker: tracker, audit: auditSvc, msgs: msgs}
}

// Run drains the queue on a fixed interval.
func (s *Service) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_, _ = s.Drain(ctx)
		}
	}
}

// Drain broadcasts every queued message.
func (s *Service) Drain(ctx context.Context) (int, error) {
	drained := 0
	for {
		m, ok := s.queue.Dequeue()
		if !ok {
			break
		}
		if err := s.session.Broadcast(ctx, m); err != nil {
			_, _ = s.audit.Record("broadcast", fmt.Sprintf("failed msg=%s: %v", m.ID, err))
			continue
		}
		s.tracker.RecordSent(m.Target, 1)
		drained++
	}
	return drained, nil
}

// SubmitPersisted signs and dispatches a message whose sequence number was
// already allocated by the batch path.
func (s *Service) SubmitPersisted(ctx context.Context, m *msg.Message) error {
	if err := s.session.Submit(ctx, m); err != nil {
		return err
	}
	s.tracker.RecordSent(m.Target, 1)
	return nil
}

// Ack confirms a message and updates its target window.
func (s *Service) Ack(mID string) (msg.Message, error) {
	m, err := s.msgs.MarkAcked(mID)
	if err != nil {
		return msg.Message{}, err
	}
	if err := s.tracker.RecordAck(m.Target); err != nil {
		return msg.Message{}, err
	}
	return m, nil
}

// QueueStats reports queued and capacity counts.
func (s *Service) QueueStats() (int, int) {
	return s.queue.Len(), s.queue.Capacity()
}

// PeekQueue returns the queued messages.
func (s *Service) PeekQueue() []*msg.Message {
	return s.queue.Peek()
}

// Windows returns all tracked windows.
func (s *Service) Windows() []TargetWindow {
	return s.tracker.All()
}
