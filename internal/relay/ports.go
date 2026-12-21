package relay

import (
	"context"
	"fmt"
	"io"
)

// Credential is a provider key opened for one call.
type Credential struct {
	ID       int64
	Revision int64
	Secret   []byte
}

// Format keeps the secret out of every fmt verb.
func (c Credential) Format(w fmt.State, _ rune) {
	_, _ = io.WriteString(w, "relay.Credential{Secret:[REDACTED]}")
}

// Credentials finds an org's usable key for an approved provider.
// It returns ErrNoCredential when no usable and approved key exists.
type Credentials interface {
	ProviderKey(ctx context.Context, orgID int64, providerID string) (Credential, error)
}
