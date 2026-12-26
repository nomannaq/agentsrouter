package services

import (
	"context"
	"errors"
	"fmt"

	"app/internal/accounts"
	"app/internal/billing"
	"app/internal/catalog"
	"app/internal/linking"
	"app/internal/money"
	"app/internal/relay"
)

// RelayCredentials adapts stored workspace keys and linked accounts to the relay's credential port.
func RelayCredentials(a *accounts.Service, l *linking.Service) relay.Credentials {
	return relayCredentials{accounts: a, refresh: refreshAccess(l)}
}

type relayCredentials struct {
	accounts *accounts.Service
	refresh  accounts.RefreshAccess
}

func (c relayCredentials) Allow(ctx context.Context, orgID, apiKeyID int64, tool catalog.Tool, args catalog.Args) error {
	rules, err := c.accounts.KeyRules(ctx, orgID, apiKeyID)
	if err != nil {
		return err
	}
	if err := CheckTool(rules, tool); err != nil {
		return err
	}
	err = rules.CheckSites(tool, args)
	if refused, ok := errors.AsType[*catalog.SiteError](err); ok {
		return &relay.SiteNotAllowedError{App: rules.Kind == accounts.KindApp, Site: refused.Site, Input: refused.Input}
	}
	return err
}

// CheckTool returns a *relay.ToolNotAllowedError when the rules forbid the tool.
// Calls, search and tool details all use it, so they always agree.
func CheckTool(rules accounts.KeyRules, tool catalog.Tool) error {
	err := rules.Check(tool)
	if err == nil {
		return nil
	}
	return &relay.ToolNotAllowedError{
		App: rules.Kind == accounts.KindApp, SendsOut: errors.Is(err, accounts.ErrSendingOutNotAllowed),
	}
}

func (c relayCredentials) Credential(ctx context.Context, orgID, apiKeyID int64, provider catalog.Provider) (relay.Credential, error) {
	if provider.UsesAccount() {
		return c.linkedAccount(ctx, orgID, apiKeyID, provider.ID)
	}
	key, err := c.accounts.ProviderKeyForCall(ctx, orgID, provider.ID)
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

func (c relayCredentials) linkedAccount(ctx context.Context, orgID, apiKeyID int64, providerID string) (relay.Credential, error) {
	account, err := c.accounts.LinkedAccountForCall(ctx, orgID, apiKeyID, providerID, c.refresh)
	switch {
	case errors.Is(err, accounts.ErrLinkedAccountNotFound), errors.Is(err, accounts.ErrLinkedAccountExpired):
		return relay.Credential{}, relay.ErrNoCredential
	case errors.Is(err, accounts.ErrRefreshFailed):
		return relay.Credential{}, fmt.Errorf("%w: %w", relay.ErrProviderUnreachable, err)
	case err != nil:
		return relay.Credential{}, err
	}
	return relay.Credential{ID: account.ID, Revision: account.CredentialRevision, Account: true, Secret: account.Secret}, nil
}

func (c relayCredentials) ReportUse(ctx context.Context, orgID int64, cred relay.Credential, status catalog.KeyStatus) error {
	if cred.Account {
		return c.accounts.RecordLinkedAccountUse(ctx, orgID, cred.ID, cred.Revision, status)
	}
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
