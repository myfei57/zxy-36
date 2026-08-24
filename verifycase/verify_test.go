package verifycase

import (
	"testing"
	"time"

	"v2xrsu/internal/audit"
	"v2xrsu/internal/broadcast"
	"v2xrsu/internal/clock"
	"v2xrsu/internal/msg"
	"v2xrsu/internal/quota"
	"v2xrsu/internal/seq"
	"v2xrsu/internal/store"
)

func TestRsuPriorityPreservedOnEnqueue(t *testing.T) {
	root, err := store.NewRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	jsonStore := store.NewJSONStore(store.NewFileStore(root))
	seg := store.NewSegmentStore(store.NewFileStore(root))
	clk := clock.NewManual(time.Date(2026, 8, 24, 8, 0, 0, 0, time.UTC))
	gate := quota.NewGate(jsonStore, clk, 64)
	queue := broadcast.NewQueue(2)
	alloc := seq.NewAllocator(1)
	auditSvc := audit.NewService(seg, clk)
	svc := msg.NewService(jsonStore, clk, gate, queue, auditSvc, alloc)

	red := msg.New("signal", msg.PrioritySignal, "ix-1", "红灯", clk.Now())
	amber := msg.New("signal", msg.PriorityHigh, "ix-1", "黄灯", clk.Now())
	notice := msg.New("traffic", msg.PriorityLow, "ix-1", "路况提示", clk.Now())

	if err := svc.Enqueue(red); err != nil {
		t.Fatal(err)
	}
	if err := svc.Enqueue(amber); err != nil {
		t.Fatal(err)
	}
	if err := svc.Enqueue(notice); err == nil {
		t.Fatal("low-priority enqueue must be rejected when it would displace a higher-priority message")
	}
	if !queue.Has(red.ID) {
		t.Fatal("the queued signal message was evicted by a lower-priority message")
	}
	if !queue.Has(amber.ID) {
		t.Fatal("the queued high-priority message was evicted by a lower-priority message")
	}
	if queue.Has(notice.ID) {
		t.Fatal("the rejected low-priority message must not stay queued")
	}
}
