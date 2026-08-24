package console

import (
	"fmt"
	"log"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/go-chi/chi/v5"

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

// Console exposes the JSON API and the embedded operator pages.
type Console struct {
	ns           *ns.Registry
	rsus         *rsu.Registry
	leases       *rsu.LeaseStore
	verifier     *rsu.Verifier
	msgs         *msg.Service
	receiver     *msg.Receiver
	alloc        *seq.Allocator
	window       *seq.Window
	relaySvc     *relay.Service
	certs        *cert.Manager
	revoked      *cert.RevocationList
	broadcastSvc *broadcast.Service
	quota        *quota.Gate
	auditSvc     *audit.Service
	root         *store.Root
	clk          clock.Clock
}

// New wires the console to every component.
func New(
	nsReg *ns.Registry,
	rsuReg *rsu.Registry,
	leaseStore *rsu.LeaseStore,
	verifier *rsu.Verifier,
	msgSvc *msg.Service,
	receiver *msg.Receiver,
	alloc *seq.Allocator,
	win *seq.Window,
	relaySvc *relay.Service,
	certMgr *cert.Manager,
	revoked *cert.RevocationList,
	broadcastSvc *broadcast.Service,
	gate *quota.Gate,
	auditSvc *audit.Service,
	root *store.Root,
	clk clock.Clock,
) *Console {
	return &Console{
		ns: nsReg, rsus: rsuReg, leases: leaseStore, verifier: verifier,
		msgs: msgSvc, receiver: receiver, alloc: alloc, window: win,
		relaySvc: relaySvc, certs: certMgr, revoked: revoked,
		broadcastSvc: broadcastSvc, quota: gate, auditSvc: auditSvc,
		root: root, clk: clk,
	}
}

// Handler builds the chi router.
func (c *Console) Handler() http.Handler {
	r := chi.NewRouter()
	r.Use(recoverPanic)
	r.Use(logRequest)

	r.Get("/", c.pageHandler("index.html"))
	r.Get("/ui/rsu", c.pageHandler("rsu.html"))
	r.Get("/ui/messages", c.pageHandler("messages.html"))
	r.Get("/ui/relays", c.pageHandler("relays.html"))
	r.Get("/ui/certs", c.pageHandler("certs.html"))

	r.Get("/api/status", c.handleStatus)
	r.Get("/api/seq", c.handleSeq)
	r.Get("/api/quota", c.handleQuota)
	r.Put("/api/quota/limit", c.handleQuotaLimit)
	r.Get("/api/audit", c.handleAudit)

	r.Route("/api/ns", func(r chi.Router) {
		r.Get("/intersections", c.handleListIntersections)
		r.Post("/intersections", c.handleCreateIntersection)
		r.Put("/topology", c.handleUpdateTopology)
	})

	r.Route("/api/rsus", func(r chi.Router) {
		r.Get("/", c.handleListRSUs)
		r.Post("/", c.handleCreateRSU)
		r.Post("/{id}/heartbeat", c.handleHeartbeat)
		r.Post("/{id}/state", c.handleSetState)
	})

	r.Route("/api/leases", func(r chi.Router) {
		r.Get("/", c.handleListLeases)
		r.Post("/", c.handleGrantLease)
		r.Post("/{link}/renew", c.handleRenewLease)
		r.Post("/{link}/expire", c.handleExpireLease)
	})

	r.Route("/api/messages", func(r chi.Router) {
		r.Get("/", c.handleListMessages)
		r.Post("/", c.handleCreateMessage)
		r.Post("/batch", c.handleBatchMessages)
		r.Post("/{id}/ack", c.handleAckMessage)
		r.Post("/{id}/cancel", c.handleCancelMessage)
		r.Get("/received", c.handleListReceived)
		r.Post("/receive", c.handleReceiveMessage)
		r.Post("/verify", c.handleVerifyMessage)
	})

	r.Route("/api/relays", func(r chi.Router) {
		r.Get("/", c.handleListRelays)
		r.Post("/{link}/rebroadcast", c.handleRebroadcast)
		r.Get("/{link}/outbox", c.handleRelayOutbox)
	})

	r.Route("/api/certs", func(r chi.Router) {
		r.Get("/", c.handleListCerts)
		r.Post("/issue", c.handleIssueCert)
		r.Post("/rotate", c.handleRotateCert)
		r.Post("/stage", c.handleStageCert)
		r.Post("/apply", c.handleApplyCert)
		r.Post("/revoke", c.handleRevokeCert)
		r.Get("/revoked", c.handleListRevoked)
	})

	return r
}

// ListenAndServe starts the console on addr.
func (c *Console) ListenAndServe(addr string) error {
	return http.ListenAndServe(addr, c.Handler())
}

func logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("panic serving %s: %v\n%s", r.URL.Path, recovered, debug.Stack())
				http.Error(w, fmt.Sprintf("internal error: %v", recovered), http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
