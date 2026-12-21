package accounts

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"math"
	"slices"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// ProviderKey is the metadata shown for a stored provider key.
type ProviderKey struct {
	ID                 int64            `db:"id"`
	ProviderID         string           `db:"provider_id"`
	Hint               string           `db:"hint"`
	State              ProviderKeyState `db:"state"`
	CredentialRevision int64            `db:"credential_revision"`
	CreatedAt          time.Time        `db:"created_at"`
	UpdatedAt          time.Time        `db:"updated_at"`
	LastUsedAt         *time.Time       `db:"last_used_at"`
	VerifiedAt         *time.Time       `db:"verified_at"`
}

// ProviderCredential is a stored key opened for one call.
type ProviderCredential struct {
	ID                 int64
	CredentialRevision int64
	Secret             []byte
}

// Format keeps the secret out of logs and error messages, whatever the verb.
func (c ProviderCredential) Format(f fmt.State, _ rune) {
	_, _ = fmt.Fprintf(f, "accounts.ProviderCredential{ID: %d, CredentialRevision: %d}", c.ID, c.CredentialRevision)
}

// PutProviderKey saves or replaces the org's key for an approved provider.
func (s *Service) PutProviderKey(ctx context.Context, orgID int64, actor Actor, providerID string, key []byte) (int64, error) {
	if !s.ownKeyAllowed(providerID) {
		return 0, fmt.Errorf("accounts: put provider key: %w", ErrProviderNotAllowed)
	}
	if !actor.Role.atLeast(RoleAdmin) {
		return 0, fmt.Errorf("accounts: put provider key: %w", ErrRoleTooHigh)
	}
	if !validProviderKey(key) {
		return 0, fmt.Errorf("accounts: put provider key: %w", ErrInvalidProviderKey)
	}

	var kid [16]byte
	if _, err := rand.Read(kid[:]); err != nil {
		return 0, fmt.Errorf("accounts: put provider key: %w", err)
	}
	version, ciphertext, err := s.providerKeys.seal(providerKeyAAD(orgID, providerID, kid[:]), key)
	if err != nil {
		return 0, fmt.Errorf("accounts: put provider key: %w", err)
	}

	var row struct {
		ID       int64 `db:"id"`
		Inserted bool  `db:"inserted"`
	}
	err = inOrg(ctx, orgID, func(ctx context.Context) error {
		now := date.Now(ctx)
		// In this PostgreSQL upsert xmax is zero on insert and nonzero on
		// conflict update, so the audit action needs no separate lookup.
		err := db.SelectOneInto(ctx, &row, `
			insert into provider_keys (org_id, provider_id, kid, ciphertext, key_version, hint, state, created_by, created_at, updated_at)
			values (?, ?, ?, ?, ?, ?, 'unverified', ?, ?, ?)
			on conflict (org_id, provider_id) do update set
				kid = excluded.kid,
				ciphertext = excluded.ciphertext,
				key_version = excluded.key_version,
				hint = excluded.hint,
				credential_revision = provider_keys.credential_revision + 1,
				state = case when provider_keys.state = any(?) then 'unverified' else provider_keys.state end,
				verified_at = null,
				updated_at = excluded.updated_at
			returning id, (xmax = 0) as inserted`,
			orgID, providerID, kid[:], ciphertext, int16(version), providerKeyHint(key), actor.UserID, now, now, replaceFrom())
		if err != nil {
			return err
		}

		action := AuditProviderKeyReplaced
		if row.Inserted {
			action = AuditProviderKeyCreated
		}
		return recordProviderKey(ctx, orgID, actor.UserID, action, row.ID, providerID)
	})
	if err != nil {
		return 0, fmt.Errorf("accounts: put provider key: %w", err)
	}
	return row.ID, nil
}

func validProviderKey(key []byte) bool {
	if len(key) == 0 || len(key) > 4096 || !utf8.Valid(key) {
		return false
	}
	for _, b := range key {
		if b <= ' ' || b == 0x7f {
			return false
		}
	}
	// These characters force the relay's fast scrubber to fall back to a regexp whose cost grows with response size × key length.
	return !bytes.ContainsAny(key, "%\\\uFFFD")
}

// replaceFrom lists the states a replaced key leaves for unverified: the table's
// moves to unverified except re-enabling, because a replacement keeps a disabled
// key disabled. An unverified key stays unverified.
func replaceFrom() []string {
	return slices.DeleteFunc(providerKeyFrom(ProviderKeyUnverified), func(state string) bool {
		return state == string(ProviderKeyDisabled)
	})
}

// providerKeyHint shows the last 4 characters only of long keys, so the hint
// never gives away a meaningful part of a short one.
func providerKeyHint(key []byte) string {
	characters := []rune(string(key))
	if len(characters) < 32 {
		return ""
	}
	return "…" + string(characters[len(characters)-4:])
}

// ProviderKeys returns the org's key metadata in provider ID order.
func (s *Service) ProviderKeys(ctx context.Context, orgID int64) ([]ProviderKey, error) {
	var keys []ProviderKey
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		var err error
		keys, err = db.Table("provider_keys").
			Select("id", "provider_id", "hint", "state", "credential_revision", "created_at", "updated_at", "last_used_at", "verified_at").
			WhereEq("org_id", orgID).
			OrderBy("provider_id").
			Get[ProviderKey](ctx)
		if err != nil {
			return err
		}
		for i := range keys {
			state, err := ParseProviderKeyState(string(keys[i].State))
			if err != nil {
				return err
			}
			keys[i].State = state
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("accounts: provider keys: %w", err)
	}
	return keys, nil
}

// DisableProviderKey moves the org's key to disabled.
func (s *Service) DisableProviderKey(ctx context.Context, orgID int64, actor Actor, id int64) error {
	to := ProviderKeyDisabled
	err := changeProviderKeyState(ctx, orgID, actor, id, to, providerKeyFrom(to), AuditProviderKeyDisabled)
	if err != nil {
		return fmt.Errorf("accounts: disable provider key: %w", err)
	}
	return nil
}

// EnableProviderKey moves a disabled key back to unverified.
func (s *Service) EnableProviderKey(ctx context.Context, orgID int64, actor Actor, id int64) error {
	to := ProviderKeyUnverified
	// The other transitions to unverified are replacements.
	from := slices.DeleteFunc(providerKeyFrom(to), func(state string) bool {
		return state != string(ProviderKeyDisabled)
	})
	err := changeProviderKeyState(ctx, orgID, actor, id, to, from, AuditProviderKeyEnabled)
	if err != nil {
		return fmt.Errorf("accounts: enable provider key: %w", err)
	}
	return nil
}

func changeProviderKeyState(ctx context.Context, orgID int64, actor Actor, id int64, to ProviderKeyState, from []string, action AuditAction) error {
	if !actor.Role.atLeast(RoleAdmin) {
		return ErrRoleTooHigh
	}
	return inOrg(ctx, orgID, func(ctx context.Context) error {
		providerID, err := db.SelectOne[string](ctx, `
			update provider_keys set state = ?, updated_at = ?
			where id = ? and org_id = ? and state = any(?)
			returning provider_id`, string(to), date.Now(ctx), id, orgID, from)
		if err == nil {
			return recordProviderKey(ctx, orgID, actor.UserID, action, id, providerID)
		}
		if !db.IsNotFound(err) {
			return err
		}

		stored, err := db.SelectOne[string](ctx, "select state from provider_keys where id = ? and org_id = ?", id, orgID)
		if db.IsNotFound(err) {
			return ErrProviderKeyNotFound
		}
		if err != nil {
			return err
		}
		state, err := ParseProviderKeyState(stored)
		if err != nil {
			return err
		}
		if state == to {
			return nil
		}
		return ErrProviderKeyTransition
	})
}

// DeleteProviderKey removes the row and its sealed credential, crypto-shredding the stored key.
func (s *Service) DeleteProviderKey(ctx context.Context, orgID int64, actor Actor, id int64) error {
	if !actor.Role.atLeast(RoleAdmin) {
		return fmt.Errorf("accounts: delete provider key: %w", ErrRoleTooHigh)
	}
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		providerID, err := db.SelectOne[string](ctx, `
			delete from provider_keys where id = ? and org_id = ? returning provider_id`, id, orgID)
		if db.IsNotFound(err) {
			return ErrProviderKeyNotFound
		}
		if err != nil {
			return err
		}
		return recordProviderKey(ctx, orgID, actor.UserID, AuditProviderKeyDeleted, id, providerID)
	})
	if err != nil {
		return fmt.Errorf("accounts: delete provider key: %w", err)
	}
	return nil
}

// ProviderKeyForCall opens the org's usable key for an approved provider.
func (s *Service) ProviderKeyForCall(ctx context.Context, orgID int64, providerID string) (ProviderCredential, error) {
	if !s.ownKeyAllowed(providerID) {
		return ProviderCredential{}, fmt.Errorf("accounts: provider key for call: %w", ErrProviderNotAllowed)
	}

	var row struct {
		ID                 int64  `db:"id"`
		CredentialRevision int64  `db:"credential_revision"`
		State              string `db:"state"`
		Kid                []byte `db:"kid"`
		Ciphertext         []byte `db:"ciphertext"`
		KeyVersion         int16  `db:"key_version"`
	}
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		err := db.SelectOneInto(ctx, &row, `
			select id, credential_revision, state, kid, ciphertext, key_version
			from provider_keys where org_id = ? and provider_id = ?`, orgID, providerID)
		if db.IsNotFound(err) {
			return ErrProviderKeyNotFound
		}
		return err
	})
	if err != nil {
		return ProviderCredential{}, fmt.Errorf("accounts: provider key for call: %w", err)
	}

	state, err := ParseProviderKeyState(row.State)
	if err != nil {
		return ProviderCredential{}, fmt.Errorf("accounts: provider key for call: %w", err)
	}
	switch state {
	case ProviderKeyUnverified, ProviderKeyActive:
	case ProviderKeyInvalid, ProviderKeyDisabled:
		return ProviderCredential{}, fmt.Errorf("accounts: provider key for call: %w", ErrProviderKeyUnusable)
	}
	secret, err := s.openProviderKey(orgID, providerID, row.Kid, row.KeyVersion, row.Ciphertext)
	if err != nil {
		return ProviderCredential{}, fmt.Errorf("accounts: provider key for call: %w", err)
	}
	return ProviderCredential{ID: row.ID, CredentialRevision: row.CredentialRevision, Secret: secret}, nil
}

// openProviderKey decrypts a stored key. It opens only with the org, provider
// and kid it was sealed for.
func (s *Service) openProviderKey(orgID int64, providerID string, kid []byte, keyVersion int16, ciphertext []byte) ([]byte, error) {
	if keyVersion < 1 || keyVersion > math.MaxUint8 {
		return nil, ErrSealedKey
	}
	return s.providerKeys.open(uint8(keyVersion), providerKeyAAD(orgID, providerID, kid), ciphertext)
}
