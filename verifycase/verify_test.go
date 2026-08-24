package verifycase

import (
	"os"
	"path/filepath"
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

func TestRsuSeqNoGapAfterBatchFailure(t *testing.T) {
	root, err := store.NewRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	jsonStore := store.NewJSONStore(store.NewFileStore(root))
	seg := store.NewSegmentStore(store.NewFileStore(root))
	clk := clock.NewManual(time.Date(2026, 8, 24, 8, 0, 0, 0, time.UTC))
	gate := quota.NewGate(jsonStore, clk, 64)
	queue := broadcast.NewQueue(32)
	alloc := seq.NewAllocator(1)
	auditSvc := audit.NewService(seg, clk)
	svc := msg.NewService(jsonStore, clk, gate, queue, auditSvc, alloc)

	msgs := []*msg.Message{
		msg.New("signal", msg.PrioritySignal, "ix-1", "绿灯", clk.Now()),
		msg.New("traffic", msg.PriorityNormal, "ix-1", "路况", clk.Now()),
		msg.New("incident", msg.PriorityHigh, "ix-1", "事故", clk.Now()),
	}
	block := root.Join("msg", "messages", msgs[1].ID+".json")
	if err := os.MkdirAll(filepath.Dir(block), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(block, 0o755); err != nil {
		t.Fatal(err)
	}
	written, err := svc.PersistBatch(msgs)
	if err == nil {
		t.Fatal("expected the batch persist to fail on the second message")
	}
	if written != 1 {
		t.Fatalf("expected exactly one durable message, got %d", written)
	}
	next, err := alloc.Next()
	if err != nil {
		t.Fatal(err)
	}
	if next != 2 {
		t.Fatalf("failed persist must not leave a sequence gap, next should be 2, got %d", next)
	}
}
