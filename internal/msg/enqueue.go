package msg

import (
	"errors"
	"fmt"

	"github.com/google/uuid"

	"v2xrsu/internal/audit"
	"v2xrsu/internal/clock"
	"v2xrsu/internal/quota"
	"v2xrsu/internal/seq"
	"v2xrsu/internal/store"
)

// ErrPriorityProtected is returned when accepting a message would displace a
// queued message of equal or higher priority.
var ErrPriorityProtected = errors.New("enqueue rejected: queued message has equal or higher priority")

// Queue is the priority queue contract used by the message service.
type Queue interface {
	Capacity() int
	Len() int
	Has(id string) bool
	MinPriority() Priority
	Push(*Message) error
	Dequeue() (*Message, bool)
	DequeueMin() (*Message, bool)
	DequeueID(id string) (*Message, bool)
	Peek() []*Message
}

// Service owns message enqueueing, durable persistence and sequence allocation.
type Service struct {
	json  *store.JSONStore
	clk   clock.Clock
	quota *quota.Gate
	queue Queue
	audit *audit.Service
	alloc *seq.Allocator
}

// NewService wires the message lifecycle services together.
func NewService(json *store.JSONStore, clk clock.Clock, gate *quota.Gate, queue Queue, auditSvc *audit.Service, alloc *seq.Allocator) *Service {
	return &Service{json: json, clk: clk, quota: gate, queue: queue, audit: auditSvc, alloc: alloc}
}

// Enqueue checks the target quota, inserts the message into the priority queue
// and persists it. A queued message of equal or higher priority is never
// displaced to make room.
func (s *Service) Enqueue(m *Message) error {
	if m.ID == "" {
		m.ID = uuid.NewString()
	}
	if m.EventAt.IsZero() {
		m.EventAt = s.clk.Now()
	}
	m.ReceivedAt = s.clk.Now()
	if err := s.quota.Allow(m.Target); err != nil {
		return err
	}
	if err := s.enqueueLocked(m); err != nil {
		s.quota.Release(m.Target)
		return err
	}
	m.State = StatePending
	if err := s.persist(m); err != nil {
		_, _ = s.queue.DequeueID(m.ID)
		s.quota.Release(m.Target)
		return err
	}
	return nil
}

func (s *Service) enqueueLocked(m *Message) error {
	if s.queue.Len() >= s.queue.Capacity() {
		// A queued message of equal or higher priority than the newcomer is
		// protected: never displace it to make room. Only a strictly more
		// important message may evict the least important queued one.
		if m.Priority <= s.queue.MinPriority() {
			return ErrPriorityProtected
		}
		evicted, ok := s.queue.DequeueMin()
		if !ok {
			return fmt.Errorf("queue full but nothing evictable")
		}
		if err := s.discard(evicted); err != nil {
			return err
		}
	}
	return s.queue.Push(m)
}

func (s *Service) discard(m *Message) error {
	_ = s.json.Remove(path(m.ID))
	s.quota.Release(m.Target)
	_, err := s.audit.Record("drop", fmt.Sprintf("msg=%s target=%s priority=%s evicted", m.ID, m.Target, m.Priority.String()))
	return err
}

// Cancel removes a pending message from the queue and storage.
func (s *Service) Cancel(id string) (Message, error) {
	removed, ok := s.queue.DequeueID(id)
	if !ok {
		return Message{}, fmt.Errorf("message %s is not queued", id)
	}
	_ = s.json.Remove(path(id))
	s.quota.Release(removed.Target)
	_, err := s.audit.Record("cancel", fmt.Sprintf("msg=%s target=%s", id, removed.Target))
	return *removed, err
}

// Queue returns the underlying priority queue for console stats.
func (s *Service) Queue() Queue {
	return s.queue
}
