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

// PersistBatch allocates sequence numbers and persists the batch, advancing the
// allocator only for messages that were durably written.
func (s *Service) PersistBatch(msgs []*Message) (int, error) {
	written := 0
	for index, m := range msgs {
		number, err := s.alloc.Next()
		if err != nil {
			return written, err
		}
		m.Seq = number
		if m.State == "" {
			m.State = StatePending
		}
		if err := s.persist(m); err != nil {
			_ = s.alloc.Rollback(number)
			return written, fmt.Errorf("persist message %d (%s): %w", index, m.ID, err)
		}
		_ = s.alloc.Commit(number)
		written = index + 1
	}
	return written, nil
}
