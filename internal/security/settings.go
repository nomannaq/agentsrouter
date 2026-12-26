package security

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/internal/orgdb"
)

// AuditLog records who changed a setting. It joins the transaction on ctx.
type AuditLog interface {
	RecordSecretRemoval(ctx context.Context, orgID, actorID int64, on bool) error
}

// RemovesSecrets says whether the org wants secrets removed from its results.
// It does unless someone turned that off.
func (s *Service) RemovesSecrets(ctx context.Context, orgID int64) (bool, error) {
	on := true
	err := orgdb.Transaction(ctx, orgID, func(ctx context.Context) error {
		var err error
		on, err = db.SelectOne[bool](ctx, "select coalesce((select remove_secrets from org_guard_settings where org_id = ?), true)", orgID)
		return err
	})
	if err != nil {
		return true, fmt.Errorf("security: read settings: %w", err)
	}

	return on, nil
}

// SetRemoveSecrets turns the removal on or off, with an entry in the audit log.
func (s *Service) SetRemoveSecrets(ctx context.Context, orgID, actorID int64, on bool) error {
	err := orgdb.Transaction(ctx, orgID, func(ctx context.Context) error {
		before, err := db.SelectOne[bool](ctx, `
			insert into org_guard_settings (org_id, remove_secrets, updated_at) values (?, ?, ?)
			on conflict (org_id) do update set remove_secrets = excluded.remove_secrets, updated_at = excluded.updated_at
			returning coalesce(old.remove_secrets, true)`, orgID, on, date.Now(ctx))
		if err != nil || before == on {
			return err
		}

		return s.audit.RecordSecretRemoval(ctx, orgID, actorID, on)
	})
	if err != nil {
		return fmt.Errorf("security: set secret removal: %w", err)
	}

	return nil
}
