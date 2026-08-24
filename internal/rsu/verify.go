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
	certs   *cert.Manager
	revoked *cert.RevocationList
}

// NewVerifier wires the verifier to the current certificate and revocation
// sources.
func NewVerifier(certs *cert.Manager, revoked *cert.RevocationList) *Verifier {
	return &Verifier{certs: certs, revoked: revoked}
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
	if v.revoked.IsRevoked(key.ID) {
		return ErrRevokedCert
	}
	if !cert.VerifySignature(key, msg.SignaturePayload(m), m.Signature) {
		return ErrBadSignature
	}
	return nil
}
