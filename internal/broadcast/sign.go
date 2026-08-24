package broadcast

import (
	"fmt"

	"v2xrsu/internal/cert"
	"v2xrsu/internal/msg"
)

// Signer stamps messages with the certificate that is currently active.
type Signer struct {
	certs *cert.Manager
}

// NewSigner wires the broadcaster to the certificate manager.
func NewSigner(certs *cert.Manager) *Signer {
	return &Signer{certs: certs}
}

// Sign computes the signature with the active certificate.
func (s *Signer) Sign(m *msg.Message) error {
	active := s.certs.SigningCert()
	if active == nil {
		return fmt.Errorf("no active certificate available")
	}
	m.CertVersion = active.ID
	m.Signature = active.Sign(msg.SignaturePayload(m))
	return nil
}
