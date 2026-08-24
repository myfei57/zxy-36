package console

import (
	"encoding/json"
	"net/http"

	"v2xrsu/internal/seq"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func readJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(r.Body)
	return decoder.Decode(target)
}

func (c *Console) handleStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":    true,
		"time":  c.clk.Now(),
		"data":  c.root.Dir(),
		"queue": seqState(c),
	})
}

func seqState(c *Console) map[string]any {
	report := seq.BuildReport(c.alloc, c.window)
	return map[string]any{
		"next":  report.Next,
		"last":  report.Last,
		"space": report.Space,
	}
}

func (c *Console) handleSeq(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, seqState(c))
}

func (c *Console) handleQuota(w http.ResponseWriter, r *http.Request) {
	targets := c.quota.Targets()
	rows := make([]map[string]any, 0, len(targets))
	for _, target := range targets {
		used, limit := c.quota.Usage(target)
		rows = append(rows, map[string]any{"target": target, "used": used, "limit": limit})
	}
	writeJSON(w, http.StatusOK, rows)
}

func (c *Console) handleQuotaLimit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Limit int `json:"limit"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if err := c.quota.SetLimit(req.Limit); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"limit": req.Limit})
}

func (c *Console) handleAudit(w http.ResponseWriter, r *http.Request) {
	events, err := c.auditSvc.Recent(200)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, events)
}
