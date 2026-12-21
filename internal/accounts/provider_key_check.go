package accounts

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/internal/catalog"
)

// CheckKey asks the provider whether secret works. relay implements it.
type CheckKey func(ctx context.Context, providerID string, secret []byte) (catalog.KeyStatus, error)

// VerifyProviderKey checks an unverified key with its provider and records the
// answer on the revision it checked: active if the provider accepted it,
// invalid if it rejected it, unchanged otherwise. Safe to run twice.
//
// The provider call happens outside any transaction, so a slow provider holds
// no database connection. A key replaced, disabled or deleted meanwhile is
// left alone: the update matches nothing, and a replacement gets its own check.
func (s *Service) VerifyProviderKey(ctx context.Context, orgID, id int64, check CheckKey) error {
	var row struct {
		ProviderID         string `db:"provider_id"`
		CredentialRevision int64  `db:"credential_revision"`
		State              string `db:"state"`
		Kid                []byte `db:"kid"`
		Ciphertext         []byte `db:"ciphertext"`
		KeyVersion         int16  `db:"key_version"`
	}
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		err := db.SelectOneInto(ctx, &row, `
			select provider_id, credential_revision, state, kid, ciphertext, key_version
			from provider_keys where id = ? and org_id = ?`, id, orgID)
		if db.IsNotFound(err) {
			return ErrProviderKeyNotFound
		}
		return err
	})
	if errors.Is(err, ErrProviderKeyNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("accounts: verify provider key: %w", err)
	}

	state, err := ParseProviderKeyState(row.State)
	if err != nil {
		return fmt.Errorf("accounts: verify provider key: %w", err)
	}
	if state != ProviderKeyUnverified || !s.ownKeyAllowed(row.ProviderID) {
		return nil
	}

	secret, err := s.openProviderKey(orgID, row.ProviderID, row.Kid, row.KeyVersion, row.Ciphertext)
	if err != nil {
		return fmt.Errorf("accounts: verify provider key: %w", err)
	}
	status, err := check(ctx, row.ProviderID, secret)
	clear(secret)
	if err != nil {
		return fmt.Errorf("accounts: verify provider key: %w", err)
	}

	log := slog.With("org_id", orgID, "provider_key_id", id, "provider_id", row.ProviderID, "status", string(status))
	var to ProviderKeyState
	var verifiedAt *time.Time
	switch status {
	case catalog.KeyValid:
		to = ProviderKeyActive
		now := date.Now(ctx)
		verifiedAt = &now
	case catalog.KeyRejected:
		to = ProviderKeyInvalid
	case catalog.KeyUnknown:
		log.InfoContext(ctx, "provider key check inconclusive")
		return nil
	default:
		return fmt.Errorf("accounts: verify provider key: unknown key status %q", status)
	}

	err = inOrg(ctx, orgID, func(ctx context.Context) error {
		// The from state is the one we checked, not the table's whole list:
		// the answer is about this revision while it was unverified.
		_, err := db.Exec(ctx, `
			update provider_keys
			set state = ?, verified_at = coalesce(?, verified_at), updated_at = ?
			where id = ? and org_id = ? and credential_revision = ? and state = any(?)`,
			string(to), verifiedAt, date.Now(ctx), id, orgID, row.CredentialRevision, []string{string(ProviderKeyUnverified)})
		return err
	})
	if err != nil {
		return fmt.Errorf("accounts: verify provider key: %w", err)
	}
	log.InfoContext(ctx, "provider key checked")
	return nil
}

// RecordProviderKeyUse records a completed tool call against the revision it
// used: KeyValid activates an unverified key, KeyRejected invalidates a usable
// one, KeyUnknown changes no state. Every call sets last_used_at, at most once
// a minute.
func (s *Service) RecordProviderKeyUse(ctx context.Context, orgID, id, revision int64, status catalog.KeyStatus) error {
	now := date.Now(ctx)
	var to ProviderKeyState
	var verifiedAt *time.Time
	switch status {
	case catalog.KeyValid:
		to = ProviderKeyActive
		verifiedAt = &now
	case catalog.KeyRejected:
		to = ProviderKeyInvalid
	case catalog.KeyUnknown:
		// The call still counts as use.
	default:
		return fmt.Errorf("accounts: record provider key use: unknown key status %q", status)
	}

	var changed int64
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		if to != "" {
			// The answer is advice about one revision: a stale report or a
			// retry matches no row, which is fine.
			result, err := db.Exec(ctx, `
				update provider_keys
				set state = ?, verified_at = coalesce(verified_at, ?), updated_at = ?
				where id = ? and org_id = ? and credential_revision = ? and state = any(?)`,
				string(to), verifiedAt, now, id, orgID, revision, providerKeyFrom(to))
			if err != nil {
				return err
			}
			if changed, err = result.RowsAffected(); err != nil {
				return err
			}
		}
		_, err := db.Exec(ctx, `
			update provider_keys set last_used_at = ?
			where id = ? and org_id = ? and credential_revision = ?
			and (last_used_at is null or last_used_at < ?)`,
			now, id, orgID, revision, now.Add(-time.Minute))
		return err
	})
	if err != nil {
		return fmt.Errorf("accounts: record provider key use: %w", err)
	}
	if changed > 0 {
		slog.InfoContext(ctx, "provider key state changed after use",
			"org_id", orgID, "provider_key_id", id, "to", string(to))
	}
	return nil
}
