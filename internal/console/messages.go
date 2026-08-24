package console

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"v2xrsu/internal/msg"
)

type messageRequest struct {
	Kind     string       `json:"kind"`
	Priority msg.Priority `json:"priority"`
	Target   string       `json:"target"`
	Payload  string       `json:"payload"`
	EventAt  time.Time    `json:"event_at"`
}

func (c *Console) handleListMessages(w http.ResponseWriter, r *http.Request) {
	items, err := c.msgs.List()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	queued, capacity := c.broadcastSvc.QueueStats()
	writeJSON(w, http.StatusOK, map[string]any{
		"messages": items,
		"queue": map[string]any{
			"queued":    queued,
			"capacity":  capacity,
			"peek":      c.broadcastSvc.PeekQueue(),
			"windows":   c.broadcastSvc.Windows(),
		},
	})
}

func (c *Console) handleCreateMessage(w http.ResponseWriter, r *http.Request) {
	var req messageRequest
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if req.Priority == 0 {
		req.Priority = msg.PriorityNormal
	}
	m := msg.New(req.Kind, req.Priority, req.Target, req.Payload, req.EventAt)
	if err := c.msgs.Enqueue(m); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "message": m})
		return
	}
	drained, err := c.broadcastSvc.Drain(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"message": m, "drained": drained})
}

func (c *Console) handleBatchMessages(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Messages []messageRequest `json:"messages"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	built := make([]*msg.Message, 0, len(req.Messages))
	for _, item := range req.Messages {
		if item.Priority == 0 {
			item.Priority = msg.PriorityNormal
		}
		built = append(built, msg.New(item.Kind, item.Priority, item.Target, item.Payload, item.EventAt))
	}
	written, err := c.msgs.PersistBatch(built)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "written": written})
		return
	}
	for _, m := range built[:written] {
		if err := c.broadcastSvc.SubmitPersisted(r.Context(), m); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "written": written})
			return
		}
	}
	writeJSON(w, http.StatusCreated, map[string]any{"written": written, "messages": built[:written]})
}

func (c *Console) handleAckMessage(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	m, err := c.broadcastSvc.Ack(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (c *Console) handleCancelMessage(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	m, err := c.msgs.Cancel(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (c *Console) handleListReceived(w http.ResponseWriter, r *http.Request) {
	items, err := c.receiver.List()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	pointers := make([]*msg.Message, 0, len(items))
	for i := range items {
		pointers = append(pointers, &items[i])
	}
	c.relaySvc.SortReceived(pointers)
	writeJSON(w, http.StatusOK, pointers)
}

func (c *Console) handleReceiveMessage(w http.ResponseWriter, r *http.Request) {
	var m msg.Message
	if err := readJSON(r, &m); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if err := c.receiver.Receive(&m); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (c *Console) handleVerifyMessage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	m, err := c.msgs.Get(req.ID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
		return
	}
	if err := c.verifier.Verify(&m); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "message": m})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"verified": true, "message": m})
}
