package relay

import (
	"fmt"
	"sync"

	"v2xrsu/internal/store"
)

// Outbox records which messages were forwarded over each relay link.
type Outbox struct {
	mu   sync.Mutex
	json *store.JSONStore
}

// NewOutbox wires the relay outbox to JSON persistence.
func NewOutbox(json *store.JSONStore) *Outbox {
	return &Outbox{json: json}
}

// Append records one forwarded message id for a link.
func (o *Outbox) Append(linkID, messageID string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	rel := outboxPath(linkID)
	entries, err := o.load(rel)
	if err != nil {
		return err
	}
	entries = append(entries, messageID)
	return o.json.Save(rel, entries)
}

// Entries returns the forwarded ids for a link.
func (o *Outbox) Entries(linkID string) ([]string, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.load(outboxPath(linkID))
}

// Count returns how many messages were forwarded over a link.
func (o *Outbox) Count(linkID string) (int, error) {
	entries, err := o.Entries(linkID)
	if err != nil {
		return 0, err
	}
	return len(entries), nil
}

func (o *Outbox) load(rel string) ([]string, error) {
	entries := []string{}
	if err := o.json.Load(rel, &entries); err != nil && !store.IsNotExist(err) {
		return nil, err
	}
	return entries, nil
}

func outboxPath(linkID string) string {
	return fmt.Sprintf("relay/outbox/%s.json", linkID)
}
