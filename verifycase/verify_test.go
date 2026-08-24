package verifycase

import (
	"testing"
	"time"

	"v2xrsu/internal/cert"
	"v2xrsu/internal/clock"
	"v2xrsu/internal/msg"
	"v2xrsu/internal/rsu"
	"v2xrsu/internal/store"
)

func TestRsuRevocationCacheFreshAfterRollover(t *testing.T) {
	root, err := store.NewRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	jsonStore := store.NewJSONStore(store.NewFileStore(root))
	clk := clock.NewManual(time.Date(2026, 8, 24, 8, 0, 0, 0, time.UTC))
	manager, err := cert.NewManager(jsonStore, clk)
	if err != nil {
		t.Fatal(err)
	}
	revoked := cert.NewRevocationList(jsonStore, clk)
	verifier := rsu.NewVerifier(manager, revoked)
	key, err := manager.Issue("rsu-1", 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	m := msg.New("signal", msg.PrioritySignal, "ix-1", "绿灯", clk.Now())
	m.Seq = 1
	m.CertVersion = key.ID
	m.Signature = key.Sign(msg.SignaturePayload(m))
	if err := verifier.Verify(m); err != nil {
		t.Fatalf("fresh certificate should verify: %v", err)
	}
	if _, err := revoked.Revoke(key.ID, "compromised"); err != nil {
		t.Fatal(err)
	}
	if err := verifier.Verify(m); err == nil {
		t.Fatal("a revoked certificate must fail verification immediately")
	}
}
