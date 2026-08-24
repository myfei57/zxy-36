package console

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (c *Console) handleListRelays(w http.ResponseWriter, r *http.Request) {
	links, err := c.relaySvc.Links()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	topology := c.ns.Topology().Snapshot()
	writeJSON(w, http.StatusOK, map[string]any{
		"links":       links,
		"topology":    topology,
		"dedup_count": c.relaySvc.DedupCount(),
	})
}

func (c *Console) handleRebroadcast(w http.ResponseWriter, r *http.Request) {
	link := chi.URLParam(r, "link")
	var req struct {
		MessageID string `json:"message_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	m, err := c.msgs.Get(req.MessageID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	if err := c.relaySvc.Rebroadcast(link, &m); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (c *Console) handleRelayOutbox(w http.ResponseWriter, r *http.Request) {
	link := chi.URLParam(r, "link")
	entries, err := c.relaySvc.Outbox(link)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, entries)
}
