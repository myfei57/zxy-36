package verifycase

import (
	"sync"
	"testing"
	"time"

	"v2xrsu/internal/audit"
	"v2xrsu/internal/clock"
	"v2xrsu/internal/msg"
	"v2xrsu/internal/ns"
	"v2xrsu/internal/relay"
	"v2xrsu/internal/rsu"
	"v2xrsu/internal/store"
)

func TestRsuConcurrentRelayNoDuplicate(t *testing.T) {
	root, err := store.NewRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	jsonStore := store.NewJSONStore(store.NewFileStore(root))
	seg := store.NewSegmentStore(store.NewFileStore(root))
	clk := clock.NewManual(time.Date(2026, 8, 24, 8, 0, 0, 0, time.UTC))
	auditSvc := audit.NewService(seg, clk)
	leases := rsu.NewLeaseStore(jsonStore, clk)
	topo := ns.NewTopology(jsonStore)
	dedup := msg.NewDedup()
	svc := relay.NewService(jsonStore, clk, leases, topo, dedup, auditSvc)
	if _, err := leases.Grant("ab", "rsu-1", time.Hour, 30*time.Second); err != nil {
		t.Fatal(err)
	}
	shared := msg.New("incident", msg.PriorityHigh, "link:ab", "事故", clk.Now())
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = svc.Handle("ab", shared)
		}()
	}
	wg.Wait()
	entries, err := svc.Outbox("ab")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("concurrent relay workers must forward the message exactly once, got %d", len(entries))
	}
}
