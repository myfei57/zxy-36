package audit

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Event is one durable operation record.
type Event struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"`
	Detail     string    `json:"detail"`
	OccurredAt time.Time `json:"occurred_at"`
}

// NewEvent builds a record with a fresh identifier.
func NewEvent(kind, detail string, now time.Time) Event {
	return Event{ID: uuid.NewString(), Kind: kind, Detail: detail, OccurredAt: now}
}

// MarshalRow encodes an event as one segment line.
func MarshalRow(ev Event) (string, error) {
	data, err := json.Marshal(ev)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// ParseRow decodes one segment line back to an event.
func ParseRow(row string) (Event, error) {
	var ev Event
	if err := json.Unmarshal([]byte(row), &ev); err != nil {
		return Event{}, err
	}
	return ev, nil
}
