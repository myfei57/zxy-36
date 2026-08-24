package verifycase

import (
	"testing"
	"time"

	"v2xrsu/internal/msg"
	"v2xrsu/internal/relay"
)

func TestRsuPeerTimestampOrderConsistent(t *testing.T) {
	t1 := time.Date(2026, 8, 24, 8, 0, 0, 0, time.UTC)
	t2 := t1.Add(3 * time.Second)
	early := msg.New("incident", msg.PriorityHigh, "ix-1", "事故", t1)
	late := msg.New("incident", msg.PriorityHigh, "ix-1", "事故", t2)
	// Peer clocks are skewed: the node received the earlier event later.
	early.ReceivedAt = t2
	late.ReceivedAt = t1
	list := []*msg.Message{late, early}
	relay.SortRelayed(list)
	if !list[0].EventAt.Equal(t1) {
		t.Fatalf("relayed messages must be ordered by event time, first event is %v", list[0].EventAt)
	}
}
