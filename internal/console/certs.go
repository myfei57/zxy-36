package console

import (
	"net/http"
	"time"

	"github.com/google/uuid"

	"v2xrsu/internal/cert"
)

func (c *Console) handleListCerts(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"state":      c.certs.State(),
		"active_id":  certID(c.certs.SigningCert()),
		"pending_id": certID(c.certs.PendingCert()),
		"certs":      c.certs.List(),
		"revoked":    c.revoked.List(),
	})
}

func certID(c *cert.Cert) string {
	if c == nil {
		return ""
	}
	return c.ID
}

func (c *Console) handleIssueCert(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RSUID string `json:"rsu_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	issued, err := c.certs.Issue(req.RSUID, 30*24*time.Hour)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, issued)
}

func (c *Console) handleRotateCert(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RSUID string `json:"rsu_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	next := &cert.Cert{
		ID:        uuid.NewString(),
		Version:   "v2-" + req.RSUID,
		RSUID:     req.RSUID,
		Secret:    uuid.NewString() + uuid.NewString(),
		ExpiresAt: c.clk.Now().Add(30 * 24 * time.Hour),
	}
	if err := c.certs.Rotate(next); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, next)
}

func (c *Console) handleStageCert(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RSUID string `json:"rsu_id"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	next := &cert.Cert{
		ID:        uuid.NewString(),
		Version:   "staged-" + req.RSUID,
		RSUID:     req.RSUID,
		Secret:    uuid.NewString() + uuid.NewString(),
		ExpiresAt: c.clk.Now().Add(30 * 24 * time.Hour),
	}
	if err := c.certs.Stage(next); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, next)
}

func (c *Console) handleApplyCert(w http.ResponseWriter, r *http.Request) {
	if err := c.certs.Apply(); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"applied": true, "active_id": certID(c.certs.SigningCert())})
}

func (c *Console) handleRevokeCert(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CertID string `json:"cert_id"`
		Reason string `json:"reason"`
	}
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if req.Reason == "" {
		req.Reason = "compromised key"
	}
	version, err := c.revoked.Revoke(req.CertID, req.Reason)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"revoked": req.CertID, "version": version})
}

func (c *Console) handleListRevoked(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, c.revoked.List())
}
