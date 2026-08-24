package rsu

import (
	"errors"
	"fmt"

	"v2xrsu/internal/cert"
	"v2xrsu/internal/msg"
)

// ErrRevokedCert is returned when the signing certificate is revoked.
var ErrRevokedCert = errors.New("message signed by a revoked certificate")

// ErrBadSignature is returned when the signature does not match the payload.
var ErrBadSignature = errors.New("message signature verification failed")

// Verifier checks incoming messages against the certificate catalog and the
// live revocation list.
type Verifier struct {
	certs        *cert.Manager
	revoked      *cert.RevocationList
	cacheVersion int64
	cache        map[string]string
}

// NewVerifier wires the verifier to the current certificate and revocation
// sources.
func NewVerifier(certs *cert.Manager, revoked *cert.RevocationList) *Verifier {
	v := &Verifier{certs: certs, revoked: revoked, cache: map[string]string{}}
	v.refreshCache()
	return v
}

func (v *Verifier) refreshCache() {
	v.cacheVersion = v.revoked.Version()
	v.cache = map[string]string{}
	for _, rev := range v.revoked.List() {
		v.cache[rev.CertID] = rev.Reason
	}
}

// Verify rejects messages with unknown, revoked or mismatched certificates.
func (v *Verifier) Verify(m *msg.Message) error {
	if m.CertVersion == "" {
		return fmt.Errorf("message has no certificate version")
	}
	key, err := v.certs.Lookup(m.CertVersion)
	if err != nil {
		return err
	}
	if _, revoked := v.cache[key.ID]; revoked {
		return ErrRevokedCert
	}
	if !cert.VerifySignature(key, msg.SignaturePayload(m), m.Signature) {
		return ErrBadSignature
	}
	return nil
}
