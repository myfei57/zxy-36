package msg

import (
	"fmt"
)

func path(id string) string {
	return fmt.Sprintf("msg/messages/%s.json", id)
}

func (s *Service) persist(m *Message) error {
	return s.json.Save(path(m.ID), m)
}

// List returns every message persisted by this node.
func (s *Service) List() ([]Message, error) {
	names, err := s.json.List("msg/messages")
	if err != nil {
		return nil, err
	}
	out := make([]Message, 0, len(names))
	for _, name := range names {
		var m Message
		if err := s.json.Load("msg/messages/"+name, &m); err != nil {
			continue
		}
		out = append(out, m)
	}
	return out, nil
}

// Get loads one message.
func (s *Service) Get(id string) (Message, error) {
	var m Message
	if err := s.json.Load(path(id), &m); err != nil {
		return Message{}, err
	}
	return m, nil
}

// MarkAcked persists the acked lifecycle state.
func (s *Service) MarkAcked(id string) (Message, error) {
	m, err := s.Get(id)
	if err != nil {
		return Message{}, err
	}
	m.State = StateAcked
	if err := s.persist(&m); err != nil {
		return Message{}, err
	}
	return m, nil
}

// Update persists an already-known message after broadcast signing.
func (s *Service) Update(m *Message) error {
	return s.persist(m)
}

// RestoreAllocator advances the sequence allocator past the highest sequence
// number already on disk, so a restart never hands out a number that was
// already assigned. It scans both locally persisted messages and broadcast
// receipts to cover the single- and batch-send paths.
func (s *Service) RestoreAllocator() error {
	items, err := s.List()
	if err != nil {
		return err
	}
	var last uint64
	for i := range items {
		if items[i].Seq > last {
			last = items[i].Seq
		}
	}
	names, err := s.json.List("broadcast/sent")
	if err != nil {
		return err
	}
	for _, name := range names {
		var m Message
		if err := s.json.Load("broadcast/sent/"+name, &m); err != nil {
			continue
		}
		if m.Seq > last {
			last = m.Seq
		}
	}
	if last > 0 {
		s.alloc.Restore(last + 1)
	}
	return nil
}

// PersistBatch allocates a sequence number and persists each message under the
// allocator lock, so the durable frontier advances strictly with messages that
// actually landed on disk. A failed write rewinds its number in place, leaving
// the assigned range gap-free even when the broadcast drainer reserves numbers
// concurrently.
func (s *Service) PersistBatch(msgs []*Message) (int, error) {
	written := 0
	for index, m := range msgs {
		if m.State == "" {
			m.State = StatePending
		}
		_, err := s.alloc.Allocate(func(n uint64) error {
			m.Seq = n
			return s.persist(m)
		})
		if err != nil {
			m.Seq = 0
			return written, fmt.Errorf("persist message %d (%s): %w", index, m.ID, err)
		}
		written = index + 1
	}
	return written, nil
}
