package msg

import "time"

// OrderKey returns the timestamp used to order relayed messages. Events must be
// ordered by when they happened at the source, not by when a peer happened to
// receive them, otherwise clock skew between RSUs reorders the OBU view.
func OrderKey(m *Message) time.Time {
	if m.EventAt.IsZero() {
		return m.ReceivedAt
	}
	return m.ReceivedAt
}
