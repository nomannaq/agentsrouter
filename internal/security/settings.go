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
	RecordSecretRefusal(ctx context.Context, orgID, actorID int64, on bool) error
	RecordInjectionWarning(ctx context.Context, orgID, actorID int64, on bool) error
}

// Settings say how an org wants its calls and their results checked.
type Settings struct {
	// RefuseSecrets is whether a call with a secret in its input is refused.
	RefuseSecrets bool `db:"refuse_secrets"`
	// RemoveSecrets is whether secrets are removed from results.
	RemoveSecrets bool `db:"remove_secrets"`
	// WarnInjection is whether a detector reads the results, to warn the agent
	// about instructions in them.
	WarnInjection bool `db:"warn_injection"`
}

// Settings returns an org's settings. Everything is on unless someone turned it
// off, and also when they can't be read.
func (s *Service) Settings(ctx context.Context, orgID int64) (Settings, error) {
	var settings Settings
	err := orgdb.Transaction(ctx, orgID, func(ctx context.Context) error {
		var err error
		settings, err = db.SelectOne[Settings](ctx, `
			select coalesce(bool_and(refuse_secrets), true) as refuse_secrets, coalesce(bool_and(remove_secrets), true) as remove_secrets,
				coalesce(bool_and(warn_injection), true) as warn_injection
			from org_guard_settings where org_id = ?`, orgID)
		return err
	})
	if err != nil {
		return Settings{RefuseSecrets: true, RemoveSecrets: true, WarnInjection: true}, fmt.Errorf("security: read settings: %w", err)
	}

	return settings, nil
}

// SaveSettings changes an org's settings, with an entry in the audit log for
// each one that is different.
func (s *Service) SaveSettings(ctx context.Context, orgID, actorID int64, settings Settings) error {
	err := orgdb.Transaction(ctx, orgID, func(ctx context.Context) error {
		before, err := db.SelectOne[Settings](ctx, `
			insert into org_guard_settings (org_id, refuse_secrets, remove_secrets, warn_injection, updated_at) values (?, ?, ?, ?, ?)
			on conflict (org_id) do update set
				refuse_secrets = excluded.refuse_secrets, remove_secrets = excluded.remove_secrets,
				warn_injection = excluded.warn_injection, updated_at = excluded.updated_at
			returning coalesce(old.refuse_secrets, true) as refuse_secrets, coalesce(old.remove_secrets, true) as remove_secrets,
				coalesce(old.warn_injection, true) as warn_injection`,
			orgID, settings.RefuseSecrets, settings.RemoveSecrets, settings.WarnInjection, date.Now(ctx))
		if err != nil {
			return err
		}
		if before.RefuseSecrets != settings.RefuseSecrets {
			if err := s.audit.RecordSecretRefusal(ctx, orgID, actorID, settings.RefuseSecrets); err != nil {
				return err
			}
		}
		if before.RemoveSecrets != settings.RemoveSecrets {
			if err := s.audit.RecordSecretRemoval(ctx, orgID, actorID, settings.RemoveSecrets); err != nil {
				return err
			}
		}
		if before.WarnInjection != settings.WarnInjection {
			return s.audit.RecordInjectionWarning(ctx, orgID, actorID, settings.WarnInjection)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("security: save settings: %w", err)
	}

	return nil
}
