package accounts

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"maps"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/internal/catalog"
)

const hashVersion = 1

// KeyKind says what a row in api_keys is. The api_keys check allows these values.
type KeyKind string

const (
	// KindKey is an API key that someone created and copied.
	KindKey KeyKind = "key"
	// KindApp is an app that someone connected by signing in. It has no key.
	KindApp KeyKind = "app"
)

// ParseKeyKind checks a kind read from outside the program.
func ParseKeyKind(s string) (KeyKind, error) {
	switch kind := KeyKind(s); kind {
	case KindKey, KindApp:
		return kind, nil
	default:
		return "", fmt.Errorf("accounts: parse key kind: %q", s)
	}
}

// Key is an API key or a connected app, as listed. The key itself is not stored.
type Key struct {
	ID            int64   `db:"id"`
	Kind          KeyKind `db:"kind"`
	Name          string  `db:"name"`
	DisplayPrefix string  `db:"display_prefix"`
	// ClientID is the web address of a connected app's details, and nil for a key.
	ClientID      *string    `db:"oauth_client_id"`
	CreatedBy     *int64     `db:"created_by"`
	CreatedByName *string    `db:"created_by_name"`
	CreatedAt     time.Time  `db:"created_at"`
	LastUsedAt    *time.Time `db:"last_used_at"`
	State         KeyState   `db:"state"`
	ExpiresAt     *time.Time `db:"expires_at"`
	// RevokedAt is set exactly when State is KeyRevoked.
	RevokedAt *time.Time `db:"revoked_at"`
	// Only holds the categories of tools it may use. Nil means all of them.
	Only []catalog.Category `db:"tool_categories"`
	// Addresses holds where a key may be used from. Nil means anywhere, and for
	// an app it always is.
	Addresses []string `db:"allowed_addresses"`
	// Sites holds the only sites it may send data to. Nil means every site.
	Sites []string `db:"allowed_sites"`
}

// Label tells keys and apps apart in a list. Two people can connect the same
// app, so an app's label says whose it is.
func (k Key) Label() string {
	if k.Kind == KindApp && k.CreatedByName != nil {
		return k.Name + " (" + *k.CreatedByName + ")"
	}

	return k.Name
}

// KeyStatus is what people see of a key: its state, and whether its time is up.
type KeyStatus string

const (
	KeyStatusActive   KeyStatus = "active"
	KeyStatusDisabled KeyStatus = "disabled"
	KeyStatusExpired  KeyStatus = "expired"
	KeyStatusDeleted  KeyStatus = "deleted"
)

// Status says whether the key works, and if not, why. A disabled key whose time
// is up is expired, because enabling it wouldn't help.
func (k Key) Status(now time.Time) KeyStatus {
	switch {
	case k.State == KeyRevoked:
		return KeyStatusDeleted
	case k.ExpiresAt != nil && !k.ExpiresAt.After(now):
		return KeyStatusExpired
	case k.State == KeyActive:
		return KeyStatusActive
	default:
		return KeyStatusDisabled
	}
}

type keyLookup struct {
	KeyID int64 `db:"key_id"`
	OrgID int64 `db:"org_id"`
}

// KeyOption limits a new key. Without one it can use every tool, from anywhere.
type KeyOption func(db.Values) error

// OnlyTools is LimitKey for a new key.
func OnlyTools(only []catalog.Category) KeyOption {
	return func(values db.Values) (err error) {
		values["tool_categories"], err = storedCategories(only)
		return err
	}
}

// OnlyFrom is LimitKeyAddresses for a new key.
func OnlyFrom(addresses []string) KeyOption {
	return func(values db.Values) (err error) {
		values["allowed_addresses"], err = storedAddresses(addresses)
		return err
	}
}

// OnlySites is LimitKeySites for a new key.
func OnlySites(sites []string) KeyOption {
	return func(values db.Values) (err error) {
		values["allowed_sites"], err = storedSites(sites)
		return err
	}
}

// CreateKey makes a key for orgID and returns it once. The stored row keeps
// the display prefix and an HMAC, with hash_version 1. Someone outside the org
// gets ErrNotMember.
func (s *Service) CreateKey(ctx context.Context, orgID, userID int64, name string, expiresAt *time.Time, options ...KeyOption) (string, int64, error) {
	limits := db.Values{}
	for _, limit := range options {
		if err := limit(limits); err != nil {
			return "", 0, fmt.Errorf("accounts: create key: %w", err)
		}
	}
	key := newKey(rand.Text())
	if !validFormat(key) {
		return "", 0, fmt.Errorf("accounts: create key: generated key has an unexpected shape")
	}

	var id int64
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		if err := lockMembership(ctx, orgID, userID); err != nil {
			return err
		}
		values := db.Values{
			"org_id":         orgID,
			"name":           name,
			"display_prefix": displayPrefix(key),
			"hash":           hashKey(s.keySecret, key),
			"hash_version":   hashVersion,
			"created_by":     userID,
			"created_at":     date.Now(ctx),
		}
		maps.Copy(values, limits)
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

// Keys returns the org's keys and connected apps, newest first, including revoked ones.
func (s *Service) Keys(ctx context.Context, orgID int64) ([]Key, error) {
	var keys []Key
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		var err error
		keys, err = db.Select[Key](ctx, `
			select api_keys.id, kind, api_keys.name, display_prefix, oauth_client_id, created_by, users.name as created_by_name,
				api_keys.created_at, last_used_at, state, expires_at, revoked_at, tool_categories, allowed_addresses, allowed_sites
			from api_keys
			left join users on users.id = api_keys.created_by
			where org_id = ?
			order by api_keys.created_at desc, api_keys.id desc`, orgID)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("accounts: keys: %w", err)
	}
	for _, key := range keys {
		if _, err := ParseKeyKind(string(key.Kind)); err != nil {
			return nil, fmt.Errorf("accounts: keys: %w", err)
		}
		if _, err := ParseKeyState(string(key.State)); err != nil {
			return nil, fmt.Errorf("accounts: keys: %w", err)
		}
	}

	return keys, nil
}

// EnableKey turns a disabled API key on again. An expired key stays off:
// ErrInvalidTransition.
func (s *Service) EnableKey(ctx context.Context, orgID, actorID, keyID int64) error {
	if err := switchKey(ctx, orgID, actorID, keyID, KeyActive, AuditKeyEnabled); err != nil {
		return fmt.Errorf("accounts: enable key: %w", err)
	}

	return nil
}

// DisableKey turns an API key off, until EnableKey.
func (s *Service) DisableKey(ctx context.Context, orgID, actorID, keyID int64) error {
	if err := switchKey(ctx, orgID, actorID, keyID, KeyDisabled, AuditKeyDisabled); err != nil {
		return fmt.Errorf("accounts: disable key: %w", err)
	}

	return nil
}

// switchKey turns an API key on or off. A key that is already there is success.
// A connected app, a revoked key and another org's key are ErrKeyNotFound. The
// caller checks that the actor may manage keys.
func switchKey(ctx context.Context, orgID, actorID, keyID int64, to KeyState, action AuditAction) error {
	return inOrg(ctx, orgID, func(ctx context.Context) error {
		now := date.Now(ctx)
		n, err := execCount(ctx, `
			update api_keys set state = ?
			where id = ? and org_id = ? and kind = 'key' and state = any(?)
				and (expires_at is null or expires_at > ?)`, string(to), keyID, orgID, keyFrom(to), now)
		if err != nil {
			return err
		}
		if n == 1 {
			return record(ctx, orgID, &actorID, action, keyID, "")
		}

		var key Key
		err = db.SelectOneInto(ctx, &key, "select state, expires_at from api_keys where id = ? and org_id = ? and kind = 'key'", keyID, orgID)
		if db.IsNotFound(err) {
			return ErrKeyNotFound
		}
		if err != nil {
			return err
		}
		switch status := key.Status(now); {
		case status == KeyStatusDeleted:
			return ErrKeyNotFound
		case status != KeyStatusExpired && key.State == to:
			return nil
		default:
			return ErrInvalidTransition
		}
	})
}

// RevokeKey ends an API key or a connected app for good. An app's tokens stop
// working with it. Revoking a key that is already revoked is success.
// A key that is not in the org is ErrKeyNotFound.
func (s *Service) RevokeKey(ctx context.Context, orgID, actorID, keyID int64) error {
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		kind, err := db.SelectOne[string](ctx, `
			update api_keys set state = 'revoked', revoked_at = now()
			where id = ? and org_id = ? and state = any(?)
			returning kind`, keyID, orgID, keyFrom(KeyRevoked))
		if err == nil {
			return recordRevoked(ctx, orgID, actorID, keyID, kind)
		}
		if !db.IsNotFound(err) {
			return err
		}

		state, err := db.SelectOne[string](ctx, "select state from api_keys where id = ? and org_id = ?", keyID, orgID)
		if db.IsNotFound(err) {
			return ErrKeyNotFound
		}
		if err != nil {
			return err
		}
		if state == string(KeyRevoked) {
			return nil
		}

		return fmt.Errorf("key %d was not revoked", keyID)
	})
	if err != nil {
		return fmt.Errorf("accounts: revoke key: %w", err)
	}

	return nil
}

func recordRevoked(ctx context.Context, orgID, actorID, keyID int64, rawKind string) error {
	kind, err := ParseKeyKind(rawKind)
	if err != nil {
		return err
	}
	action := AuditKeyRevoked
	if kind == KindApp {
		action = AuditAppDisconnected
	}

	return record(ctx, orgID, &actorID, action, keyID, "")
}

// Authenticate returns the org and key IDs for a key that is still usable, and
// may be used from this IP address. Otherwise the error is ErrInvalidKey or
// ErrAddressNotAllowed. A key with the wrong shape is refused before any query.
func (s *Service) Authenticate(ctx context.Context, key, ip string) (int64, int64, error) {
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

	err = inOrg(ctx, row.OrgID, func(ctx context.Context) error {
		if err := checkAddress(ctx, row.KeyID, ip); err != nil {
			return err
		}
		return markUsed(ctx, row.KeyID)
	})
	if errors.Is(err, ErrAddressNotAllowed) {
		recordRefusedUse(ctx, row.OrgID, row.KeyID, ip) // Outside the transaction, which was rolled back.
	}
	if err != nil {
		return 0, 0, fmt.Errorf("accounts: authenticate: %w", err)
	}

	return row.OrgID, row.KeyID, nil
}

// markUsed sets last_used_at at most once a minute, so a busy key does not write on every call.
// The caller runs it inside inOrg.
func markUsed(ctx context.Context, keyID int64) error {
	_, err := db.Exec(ctx, `
		update api_keys
		set last_used_at = now()
		where id = ? and (last_used_at is null or last_used_at < now() - interval '1 minute')`,
		keyID)

	return err
}
