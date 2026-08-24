package console

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"v2xrsu/internal/ns"
	"v2xrsu/internal/rsu"
)

func (c *Console) handleListIntersections(w http.ResponseWriter, r *http.Request) {
	items, err := c.ns.List()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (c *Console) handleCreateIntersection(w http.ResponseWriter, r *http.Request) {
	var spec ns.Intersection
	if err := readJSON(r, &spec); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	item, err := c.ns.Register(spec)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (c *Console) handleUpdateTopology(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Edges map[string][]string `json:"edges"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	version, err := c.ns.UpdateTopology(req.Edges)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"version": version})
}

func (c *Console) handleListRSUs(w http.ResponseWriter, r *http.Request) {
	items, err := c.rsus.List()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (c *Console) handleCreateRSU(w http.ResponseWriter, r *http.Request) {
	var spec rsu.RegisterSpec
	if err := readJSON(r, &spec); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	item, err := c.rsus.Register(spec)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (c *Console) handleHeartbeat(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	item, err := c.rsus.Heartbeat(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (c *Console) handleSetState(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		State rsu.State `json:"state"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	item, err := c.rsus.SetState(id, req.State)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (c *Console) handleListLeases(w http.ResponseWriter, r *http.Request) {
	items, err := c.leases.List()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	now := c.clk.Now()
	out := make([]map[string]any, 0, len(items))
	for _, lease := range items {
		state, _ := c.leases.State(lease.LinkID, now)
		out = append(out, map[string]any{
			"link_id": lease.LinkID, "rsu_id": lease.RSUID, "state": state,
			"granted_at": lease.GrantedAt, "expires_at": lease.ExpiresAt,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (c *Console) handleGrantLease(w http.ResponseWriter, r *http.Request) {
	var req struct {
		LinkID string        `json:"link_id"`
		RSUID  string        `json:"rsu_id"`
		TTL    time.Duration `json:"ttl"`
		Grace  time.Duration `json:"grace"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if req.TTL <= 0 {
		req.TTL = 10 * time.Minute
	}
	if req.Grace <= 0 {
		req.Grace = 30 * time.Second
	}
	lease, err := c.leases.Grant(req.LinkID, req.RSUID, req.TTL, req.Grace)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, lease)
}

func (c *Console) handleRenewLease(w http.ResponseWriter, r *http.Request) {
	link := chi.URLParam(r, "link")
	var req struct {
		TTL time.Duration `json:"ttl"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if req.TTL <= 0 {
		req.TTL = 10 * time.Minute
	}
	lease, err := c.leases.Renew(link, req.TTL)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, lease)
}

func (c *Console) handleExpireLease(w http.ResponseWriter, r *http.Request) {
	link := chi.URLParam(r, "link")
	lease, err := c.leases.Expire(link)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, lease)
}
