package services

import (
	"context"
	"errors"

	"app/internal/accounts"
	"app/internal/catalog"
	"app/internal/relay"
)

// RelayCredentials adapts stored workspace keys to the relay's credential port.
func RelayCredentials(a *accounts.Service) relay.Credentials {
	return relayCredentials{accounts: a}
}

type relayCredentials struct {
	accounts *accounts.Service
}

func (c relayCredentials) ProviderKey(ctx context.Context, orgID int64, providerID string) (relay.Credential, error) {
	key, err := c.accounts.ProviderKeyForCall(ctx, orgID, providerID)
	switch {
	case errors.Is(err, accounts.ErrProviderKeyNotFound),
		errors.Is(err, accounts.ErrProviderKeyUnusable),
		errors.Is(err, accounts.ErrProviderNotAllowed):
		return relay.Credential{}, relay.ErrNoCredential
	case err != nil:
		return relay.Credential{}, err
	}
	return relay.Credential{ID: key.ID, Revision: key.CredentialRevision, Secret: key.Secret}, nil
}

func (c relayCredentials) ReportUse(ctx context.Context, orgID int64, cred relay.Credential, status catalog.KeyStatus) error {
	return c.accounts.RecordProviderKeyUse(ctx, orgID, cred.ID, cred.Revision, status)
}
