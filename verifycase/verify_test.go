package verifycase

import (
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

func TestRsuRebroadcastStopsAfterLeaseExpiry(t *testing.T) {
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
	first := msg.New("roadwork", msg.PriorityNormal, "link:ab", "前方施工", clk.Now())
	if err := svc.Rebroadcast("ab", first); err != nil {
		t.Fatalf("first rebroadcast should succeed: %v", err)
	}
	clk.Advance(2 * time.Hour)
	second := msg.New("roadwork", msg.PriorityNormal, "link:ab", "事故", clk.Now())
	if err := svc.Rebroadcast("ab", second); err == nil {
		t.Fatal("rebroadcast must stop once the lease expired")
	}
	entries, err := svc.Outbox("ab")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected only the first message on the link, got %d", len(entries))
	}
}
