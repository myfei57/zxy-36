package verifycase

import (
	"testing"
	"time"

	"v2xrsu/internal/clock"
	"v2xrsu/internal/msg"
	"v2xrsu/internal/seq"
	"v2xrsu/internal/store"
)

func TestRsuSeqWrapNotDropped(t *testing.T) {
	root, err := store.NewRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	jsonStore := store.NewJSONStore(store.NewFileStore(root))
	clk := clock.NewManual(time.Date(2026, 8, 24, 8, 0, 0, 0, time.UTC))
	window := seq.NewWindow(10)
	receiver := msg.NewReceiver(jsonStore, clk, window)
	receiver.Seed(seq.MaxSeq - 2)
	m := msg.New("signal", msg.PrioritySignal, "ix-1", "绿灯", clk.Now())
	m.Seq = 1
	if err := receiver.Receive(m); err != nil {
		t.Fatalf("a fresh message right after the wrap must be accepted: %v", err)
	}
}
