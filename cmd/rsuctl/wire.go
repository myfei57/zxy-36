package main

import (
	"fmt"
	"time"

	"v2xrsu/internal/audit"
	"v2xrsu/internal/broadcast"
	"v2xrsu/internal/cert"
	"v2xrsu/internal/clock"
	"v2xrsu/internal/console"
	"v2xrsu/internal/msg"
	"v2xrsu/internal/ns"
	"v2xrsu/internal/quota"
	"v2xrsu/internal/relay"
	"v2xrsu/internal/rsu"
	"v2xrsu/internal/seq"
	"v2xrsu/internal/store"
)

// Components bundles every service created by Wire.
type Components struct {
	Console      *console.Console
	Broadcast    *broadcast.Service
	Relay        *relay.Service
	Receiver     *msg.Receiver
	Clock        clock.Clock
	DataDir      string
}

// Wire constructs the full platform from the data root.
func Wire(dataDir string, demo bool, demoStart string) (*Components, error) {
	root, err := store.NewRoot(dataDir)
	if err != nil {
		return nil, err
	}
	fileStore := store.NewFileStore(root)
	jsonStore := store.NewJSONStore(fileStore)
	segmentStore := store.NewSegmentStore(fileStore)

	var clk clock.Clock
	if demo {
		start, err := time.Parse(time.RFC3339, demoStart)
		if err != nil {
			return nil, err
		}
		clk = clock.NewManual(start)
	} else {
		clk = clock.System{}
	}

	nsReg := ns.NewRegistry(jsonStore, clk)
	rsuReg := rsu.NewRegistry(jsonStore, clk)
	leaseStore := rsu.NewLeaseStore(jsonStore, clk)
	certMgr, err := cert.NewManager(jsonStore, clk)
	if err != nil {
		return nil, err
	}
	revoked := cert.NewRevocationList(jsonStore, clk)
	gate := quota.NewGate(jsonStore, clk, 64)
	auditSvc := audit.NewService(segmentStore, clk)
	alloc := seq.NewAllocator(1)
	win := seq.NewWindow(100)
	dedup := msg.NewDedup()

	relaySvc := relay.NewService(jsonStore, clk, leaseStore, nsReg.Topology(), dedup, auditSvc)
	queue := broadcast.NewQueue(32)
	msgSvc := msg.NewService(jsonStore, clk, gate, queue, auditSvc, alloc)
	if err := msgSvc.RestoreAllocator(); err != nil {
		return nil, fmt.Errorf("restore sequence allocator: %w", err)
	}
	receiver := msg.NewReceiver(jsonStore, clk, win)
	signer := broadcast.NewSigner(certMgr)
	session := broadcast.NewSession(alloc, signer, relaySvc, jsonStore, auditSvc, msgSvc)
	tracker := broadcast.NewWindowTracker()
	broadcastSvc := broadcast.NewService(queue, session, tracker, auditSvc, msgSvc)
	verifier := rsu.NewVerifier(certMgr, revoked)

	ctl := console.New(nsReg, rsuReg, leaseStore, verifier, msgSvc, receiver, alloc, win, relaySvc, certMgr, revoked, broadcastSvc, gate, auditSvc, root, clk)

	if demo {
		if err := seedDemo(nsReg, rsuReg, leaseStore, certMgr); err != nil {
			return nil, fmt.Errorf("seed demo data: %w", err)
		}
	}

	return &Components{
		Console:   ctl,
		Broadcast: broadcastSvc,
		Relay:     relaySvc,
		Receiver:  receiver,
		Clock:     clk,
		DataDir:   dataDir,
	}, nil
}

func seedDemo(nsReg *ns.Registry, rsuReg *rsu.Registry, leaseStore *rsu.LeaseStore, certMgr *cert.Manager) error {
	intersections := []struct {
		name  string
		area  string
		lanes int
	}{
		{name: "东大街路口", area: "A区", lanes: 4},
		{name: "人民路路口", area: "A区", lanes: 6},
		{name: "科技园路口", area: "B区", lanes: 4},
	}
	ids := make([]string, 0, len(intersections))
	for _, spec := range intersections {
		item, err := nsReg.Register(ns.Intersection{Name: spec.name, Area: spec.area, LaneCount: spec.lanes})
		if err != nil {
			return err
		}
		ids = append(ids, item.ID)
	}
	if len(ids) < 3 {
		return fmt.Errorf("demo needs three intersections")
	}
	_, err := nsReg.UpdateTopology(map[string][]string{
		ids[0]: {ids[1]},
		ids[1]: {ids[0], ids[2]},
		ids[2]: {ids[1]},
	})
	if err != nil {
		return err
	}
	rsus := []struct {
		name string
		area string
		ix   string
	}{
		{name: "RSU-东大街-01", area: "A区", ix: ids[0]},
		{name: "RSU-人民路-01", area: "A区", ix: ids[1]},
		{name: "RSU-科技园-01", area: "B区", ix: ids[2]},
	}
	rsuIDs := make([]string, 0, len(rsus))
	for _, spec := range rsus {
		item, err := rsuReg.Register(rsu.RegisterSpec{Name: spec.name, IntersectionID: spec.ix, Area: spec.area})
		if err != nil {
			return err
		}
		rsuIDs = append(rsuIDs, item.ID)
	}
	if _, err := rsuReg.SetState(rsuIDs[0], rsu.StateOnline); err != nil {
		return err
	}
	if _, err := leaseStore.Grant("ab", rsuIDs[1], 10*time.Minute, 30*time.Second); err != nil {
		return err
	}
	_, err = certMgr.Issue(rsuIDs[0], 30*24*time.Hour)
	return err
}
