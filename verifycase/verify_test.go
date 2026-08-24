package verifycase

import (
	"context"
	"sync"
	"testing"
	"time"

	"v2xrsu/internal/audit"
	"v2xrsu/internal/broadcast"
	"v2xrsu/internal/cert"
	"v2xrsu/internal/clock"
	"v2xrsu/internal/msg"
	"v2xrsu/internal/ns"
	"v2xrsu/internal/quota"
	"v2xrsu/internal/relay"
	"v2xrsu/internal/rsu"
	"v2xrsu/internal/seq"
	"v2xrsu/internal/store"
)

func TestRsuConcurrentSeqNoInterleave(t *testing.T) {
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
	relaySvc := relay.NewService(jsonStore, clk, leases, topo, dedup, auditSvc)
	certMgr, err := cert.NewManager(jsonStore, clk)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := certMgr.Issue("rsu-1", 24*time.Hour); err != nil {
		t.Fatal(err)
	}
	signer := broadcast.NewSigner(certMgr)
	gate := quota.NewGate(jsonStore, clk, 4096)
	queue := broadcast.NewQueue(4096)
	alloc := seq.NewAllocator(1)
	msgSvc := msg.NewService(jsonStore, clk, gate, queue, auditSvc, alloc)
	s1 := broadcast.NewSession(alloc, signer, relaySvc, jsonStore, auditSvc, msgSvc)
	s2 := broadcast.NewSession(alloc, signer, relaySvc, jsonStore, auditSvc, msgSvc)

	sessions := []*broadcast.Session{s1, s2}
	numbers := make(chan uint64, 200)
	var wg sync.WaitGroup
	for _, session := range sessions {
		wg.Add(1)
		go func(s *broadcast.Session) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				m := msg.New("signal", msg.PrioritySignal, "ix-1", "绿灯", clk.Now())
				if err := s.Broadcast(context.Background(), m); err != nil {
					t.Errorf("broadcast failed: %v", err)
					return
				}
				numbers <- m.Seq
			}
		}(session)
	}
	wg.Wait()
	close(numbers)
	seen := map[uint64]bool{}
	for n := range numbers {
		if seen[n] {
			t.Fatalf("sequence number %d was assigned to more than one message", n)
		}
		seen[n] = true
	}
	if len(seen) != 200 {
		t.Fatalf("expected 200 unique sequence numbers, got %d", len(seen))
	}
}
