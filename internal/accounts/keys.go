package accounts

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

const hashVersion = 1

// Key is an API key as listed. The key itself is not stored.
type Key struct {
	ID            int64      `db:"id"`
	Name          string     `db:"name"`
	DisplayPrefix string     `db:"display_prefix"`
	CreatedBy     *int64     `db:"created_by"`
	CreatedAt     time.Time  `db:"created_at"`
	LastUsedAt    *time.Time `db:"last_used_at"`
	ExpiresAt     *time.Time `db:"expires_at"`
	RevokedAt     *time.Time `db:"revoked_at"`
}

type keyLookup struct {
	KeyID int64 `db:"key_id"`
	OrgID int64 `db:"org_id"`
}

// CreateKey makes a key for orgID and returns it once. The stored row keeps
// the display prefix and an HMAC, with hash_version 1.
func (s *Service) CreateKey(ctx context.Context, orgID, userID int64, name string, expiresAt *time.Time) (string, int64, error) {
	key := newKey(rand.Text())
	if !validFormat(key) {
		return "", 0, fmt.Errorf("accounts: create key: generated key has an unexpected shape")
	}

	var id int64
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		values := db.Values{
			"org_id":         orgID,
			"name":           name,
			"display_prefix": displayPrefix(key),
			"hash":           hashKey(s.keySecret, key),
			"hash_version":   hashVersion,
			"created_by":     userID,
			"created_at":     date.Now(ctx),
		}
		if expiresAt != nil {
			values["expires_at"] = *expiresAt
		}
		var err error
		id, err = db.Table("api_keys").InsertGetID(ctx, values)
		if err != nil {
			return err
		}

		return record(ctx, orgID, &userID, AuditKeyCreated, id, "")
	})
	if err != nil {
		return "", 0, fmt.Errorf("accounts: create key: %w", err)
	}

	return key, id, nil
}

// Keys returns the org's keys, newest first, including revoked ones.
func (s *Service) Keys(ctx context.Context, orgID int64) ([]Key, error) {
	var keys []Key
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		var err error
		keys, err = db.Table("api_keys").
			Select("id", "name", "display_prefix", "created_by", "created_at", "last_used_at", "expires_at", "revoked_at").
			WhereEq("org_id", orgID).
			OrderByDesc("created_at").
			OrderByDesc("id").
			Get[Key](ctx)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("accounts: keys: %w", err)
	}

	return keys, nil
}

// RevokeKey sets revoked_at. Revoking a key that is already revoked is success.
// A key that is not in the org is ErrKeyNotFound.
func (s *Service) RevokeKey(ctx context.Context, orgID, actorID, keyID int64) error {
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		n, err := db.Table("api_keys").
			WhereEq("id", keyID).
			WhereEq("org_id", orgID).
			WhereNull("revoked_at").
			Update(ctx, db.Values{"revoked_at": db.Raw("now()")})
		if err != nil {
			return err
		}
		if n > 0 {
			return record(ctx, orgID, &actorID, AuditKeyRevoked, keyID, "")
		}

		var row struct {
			RevokedAt *time.Time `db:"revoked_at"`
		}
		err = db.SelectOneInto(ctx, &row, "select revoked_at from api_keys where id = ? and org_id = ?", keyID, orgID)
		if db.IsNotFound(err) {
			return ErrKeyNotFound
		}
		if err != nil {
			return err
		}
		if row.RevokedAt != nil {
			return nil
		}

		return fmt.Errorf("key %d was not revoked", keyID)
	})
	if err != nil {
		return fmt.Errorf("accounts: revoke key: %w", err)
	}

	return nil
}

// Authenticate returns the org and key IDs for a key that is still usable.
// A key with the wrong shape is refused before any query.
func (s *Service) Authenticate(ctx context.Context, key string) (int64, int64, error) {
	if !validFormat(key) {
		return 0, 0, fmt.Errorf("accounts: authenticate: %w", ErrInvalidKey)
	}

	row, err := db.SelectOne[keyLookup](ctx, "select * from api_key_lookup(?)", hashKey(s.keySecret, key))
	if db.IsNotFound(err) {
		return 0, 0, fmt.Errorf("accounts: authenticate: %w", ErrInvalidKey)
	}
	if err != nil {
		return 0, 0, fmt.Errorf("accounts: authenticate: %w", err)
	}

	// At most once a minute, so a busy key does not write on every call.
	err = inOrg(ctx, row.OrgID, func(ctx context.Context) error {
		_, err := db.Exec(ctx, `
			update api_keys
			set last_used_at = now()
			where id = ? and (last_used_at is null or last_used_at < now() - interval '1 minute')`,
			row.KeyID)

		return err
	})
	if err != nil {
		return 0, 0, fmt.Errorf("accounts: authenticate: %w", err)
	}

	return row.OrgID, row.KeyID, nil
}
