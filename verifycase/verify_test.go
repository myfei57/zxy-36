package verifycase

import (
	"testing"

	"v2xrsu/internal/ns"
	"v2xrsu/internal/relay"
	"v2xrsu/internal/store"
)

func TestRsuRelayLoopUsesCurrentTopology(t *testing.T) {
	root, err := store.NewRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	jsonStore := store.NewJSONStore(store.NewFileStore(root))
	topo := ns.NewTopology(jsonStore)
	if _, err := topo.Update(map[string][]string{
		"A": {"B"},
		"B": {"C"},
	}); err != nil {
		t.Fatal(err)
	}
	guard := relay.NewLoopGuard(topo)
	if guard.WouldLoop([]string{"A"}, "B") {
		t.Fatal("no loop expected before the topology changed")
	}
	if _, err := topo.Update(map[string][]string{
		"A": {"B"},
		"B": {"A", "C"},
	}); err != nil {
		t.Fatal(err)
	}
	if !guard.WouldLoop([]string{"A"}, "B") {
		t.Fatal("loop detection must read the current topology after a route change")
	}
}
