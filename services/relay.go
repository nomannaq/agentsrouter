package services

import (
	"context"
	"errors"
	"fmt"

	"app/internal/accounts"
	"app/internal/billing"
	"app/internal/catalog"
	"app/internal/money"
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

// RelayBudgets adapts billing's reservations to the relay's budgets port.
func RelayBudgets(b *billing.Service) relay.Budgets {
	return relayBudgets{billing: b}
}

type relayBudgets struct {
	billing *billing.Service
}

func (b relayBudgets) Reserve(ctx context.Context, req relay.ReserveRequest) (int64, error) {
	id, err := b.billing.Reserve(ctx, billing.ReserveRequest(req))
	if exceeded, ok := errors.AsType[*billing.ExceededError](err); ok {
		return 0, new(relay.BudgetExceededError(*exceeded))
	}
	return id, err
}

func (b relayBudgets) Settle(ctx context.Context, orgID, reservationID int64, charge money.Micro) error {
	return reservationError(b.billing.Settle(ctx, orgID, reservationID, charge))
}

func (b relayBudgets) Release(ctx context.Context, orgID, reservationID int64) error {
	return reservationError(b.billing.Release(ctx, orgID, reservationID))
}

func reservationError(err error) error {
	if errors.Is(err, billing.ErrReservationClosed) {
		return fmt.Errorf("%w: %w", relay.ErrReservationClosed, err)
	}
	return err
}
