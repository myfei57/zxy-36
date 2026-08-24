package relay

import (
	"fmt"

	"v2xrsu/internal/msg"
)

// forward appends the message to the link outbox and records the relay audit
// event.
func (s *Service) forward(linkID string, m *msg.Message) error {
	if m.ID == "" {
		return fmt.Errorf("message id is required")
	}
	m.Visited = append(m.Visited, linkID)
	if err := s.outbox.Append(linkID, m.ID); err != nil {
		return err
	}
	_, err := s.audit.Record("relay", fmt.Sprintf("link=%s msg=%s seq=%d", linkID, m.ID, m.Seq))
	return err
}

// Outbox returns the forwarded ids for one link.
func (s *Service) Outbox(linkID string) ([]string, error) {
	return s.outbox.Entries(linkID)
}
