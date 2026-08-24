package msg

import (
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
)

// Priority ranks messages; signal light messages must never be displaced by
// lower-priority traffic notices.
type Priority int

const (
	PriorityLow    Priority = 10
	PriorityNormal Priority = 50
	PriorityHigh   Priority = 90
	PrioritySignal Priority = 100
)

func (p Priority) String() string {
	switch p {
	case PrioritySignal:
		return "signal"
	case PriorityHigh:
		return "high"
	case PriorityNormal:
		return "normal"
	case PriorityLow:
		return "low"
	default:
		return fmt.Sprintf("priority(%d)", int(p))
	}
}

// State is the message lifecycle state.
type State string

const (
	StatePending   State = "pending"
	StateBroadcast State = "broadcast"
	StateAcked     State = "acked"
)

// Message is one event distributed to OBUs or relayed between RSUs.
type Message struct {
	ID          string    `json:"id"`
	Kind        string    `json:"kind"`
	Priority    Priority  `json:"priority"`
	Target      string    `json:"target"`
	Payload     string    `json:"payload"`
	EventAt     time.Time `json:"event_at"`
	ReceivedAt  time.Time `json:"received_at"`
	Seq         uint64    `json:"seq"`
	State       State     `json:"state"`
	CertVersion string    `json:"cert_version"`
	Signature   string    `json:"signature"`
	Visited     []string  `json:"visited,omitempty"`
}

// New builds a message for enqueueing.
func New(kind string, priority Priority, target, payload string, eventAt time.Time) *Message {
	return &Message{
		ID:       uuid.NewString(),
		Kind:     kind,
		Priority: priority,
		Target:   target,
		Payload:  payload,
		EventAt:  eventAt,
	}
}

// SignaturePayload is the canonical byte payload covered by the certificate
// signature.
func SignaturePayload(m *Message) []byte {
	return []byte(stringsJoin([]string{
		m.ID,
		m.Kind,
		strconv.FormatUint(m.Seq, 10),
		m.Target,
		m.Payload,
	}))
}

func stringsJoin(parts []string) string {
	out := ""
	for i, part := range parts {
		if i > 0 {
			out += "\x00"
		}
		out += part
	}
	return out
}
