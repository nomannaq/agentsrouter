package accounts

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/internal/catalog"
)

const (
	// refreshEarly is how long before it ends an access token is replaced.
	refreshEarly = 5 * time.Minute
	// refreshTimeout is for one refresh. It is well within refreshLease, the time
	// others leave it alone, so that two never use the same refresh token.
	refreshTimeout = 15 * time.Second
	refreshLease   = 30 * time.Second
	refreshPoll    = 200 * time.Millisecond
)

// LinkedAccount is a person's own account at an app, as listed. The person's
// keys use it only when they are in KeyIDs.
type LinkedAccount struct {
	ID         int64              `db:"id"`
	UserID     int64              `db:"user_id"`
	UserName   string             `db:"user_name"`
	ProviderID string             `db:"provider_id"`
	Label      string             `db:"label"`
	State      LinkedAccountState `db:"state"`
	CreatedAt  time.Time          `db:"created_at"`
	LastUsedAt *time.Time         `db:"last_used_at"`
	// KeyIDs leaves out revoked keys: AllowKeys refuses them.
	KeyIDs []int64 `db:"-"`
	// SendOutKeyIDs are those of KeyIDs that may also send data out.
	SendOutKeyIDs []int64 `db:"-"`
}

// AccountTokens is the access an app gave us. Refresh is empty and ExpiresIn
// zero when the app says nothing about them.
type AccountTokens struct {
	Access, Refresh []byte
	ExpiresIn       time.Duration
}

// Format keeps the tokens out of logs and error messages, whatever the verb.
func (AccountTokens) Format(f fmt.State, _ rune) {
	_, _ = io.WriteString(f, "accounts.AccountTokens{[REDACTED]}")
}

func (t AccountTokens) expiresAt(now time.Time) *time.Time {
	if t.ExpiresIn <= 0 {
		return nil
	}
	return new(now.Add(t.ExpiresIn))
}

// RefreshAccess asks the app for new tokens. ErrAccessRefused means the person
// must sign in again; any other error may pass by itself.
type RefreshAccess func(ctx context.Context, providerID string, refresh []byte) (AccountTokens, error)

// CancelAccess ends an access token at the app.
type CancelAccess func(ctx context.Context, providerID string, access []byte) error

// LinkAccount saves the account a person signed in to, or replaces the one they
// had at that provider. Their keys can't use it until they choose which may:
// a different account starts without any.
func (s *Service) LinkAccount(ctx context.Context, orgID int64, actor Actor, providerID, label string, tokens AccountTokens) error {
	if !actor.Role.atLeast(RoleAdmin) {
		return fmt.Errorf("accounts: link account: %w", ErrRoleTooHigh)
	}
	sealed, err := s.sealTokens(orgID, actor.UserID, providerID, tokens)
	if err != nil {
		return fmt.Errorf("accounts: link account: %w", err)
	}

	err = inOrg(ctx, orgID, func(ctx context.Context) error {
		if err := lockMembership(ctx, orgID, actor.UserID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `
			delete from linked_account_keys using linked_accounts
			where linked_accounts.org_id = ? and user_id = ? and provider_id = ? and label <> ?
				and linked_account_keys.org_id = linked_accounts.org_id
				and linked_account_id = linked_accounts.id`, orgID, actor.UserID, providerID, label); err != nil {
			return err
		}
		now := date.Now(ctx)
		// Signing in again is how an expired account becomes active, so both states may.
		_, err := db.Exec(ctx, `
			insert into linked_accounts (
				org_id, user_id, provider_id, label, state, kid, ciphertext, key_version, access_expires_at, created_at, updated_at
			) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			on conflict (org_id, user_id, provider_id) do update set
				label = excluded.label,
				state = excluded.state,
				kid = excluded.kid,
				ciphertext = excluded.ciphertext,
				key_version = excluded.key_version,
				credential_revision = linked_accounts.credential_revision + 1,
				access_expires_at = excluded.access_expires_at,
				refreshing_until = null,
				updated_at = excluded.updated_at`,
			orgID, actor.UserID, providerID, label, string(LinkedAccountActive),
			sealed.Kid, sealed.Ciphertext, sealed.KeyVersion, tokens.expiresAt(now), now, now)
		if err != nil {
			return err
		}

		return recordProvider(ctx, orgID, actor.UserID, AuditAccountLinked, actor.UserID, providerID)
	})
	if err != nil {
		return fmt.Errorf("accounts: link account: %w", err)
	}
	return nil
}

// LinkedAccounts returns the accounts people in the org linked, by provider and person.
func (s *Service) LinkedAccounts(ctx context.Context, orgID int64) ([]LinkedAccount, error) {
	var linked []LinkedAccount
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		var err error
		linked, err = db.Select[LinkedAccount](ctx, `
			select linked_accounts.id, user_id, users.name as user_name, provider_id, label, state,
				linked_accounts.created_at, last_used_at
			from linked_accounts join users on users.id = user_id
			where org_id = ?
			order by provider_id, users.name, linked_accounts.id`, orgID)
		if err != nil {
			return err
		}
		allowed, err := db.Select[struct {
			AccountID int64 `db:"linked_account_id"`
			KeyID     int64 `db:"api_key_id"`
			SendOut   bool  `db:"may_send_out"`
		}](ctx, `
			select linked_account_id, api_key_id, may_send_out
			from linked_account_keys join api_keys on api_keys.org_id = linked_account_keys.org_id and api_keys.id = api_key_id
			where linked_account_keys.org_id = ? and revoked_at is null
			order by api_key_id`, orgID)
		if err != nil {
			return err
		}
		for i := range linked {
			if linked[i].State, err = ParseLinkedAccountState(string(linked[i].State)); err != nil {
				return err
			}
			for _, row := range allowed {
				if row.AccountID != linked[i].ID {
					continue
				}
				linked[i].KeyIDs = append(linked[i].KeyIDs, row.KeyID)
				if row.SendOut {
					linked[i].SendOutKeyIDs = append(linked[i].SendOutKeyIDs, row.KeyID)
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("accounts: linked accounts: %w", err)
	}
	return linked, nil
}

// AllowKeys lets exactly these keys and connected apps use a person's own
// linked account. They must be the person's own too. Those of them in
// sendOutIDs may also use tools that could carry data out, see KeyRules.
func (s *Service) AllowKeys(ctx context.Context, orgID int64, actor Actor, id int64, keyIDs, sendOutIDs []int64) error {
	keyIDs = slices.Compact(slices.Sorted(slices.Values(keyIDs)))
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		if err := lockMembership(ctx, orgID, actor.UserID); err != nil {
			return err
		}
		_, err := db.SelectOne[int64](ctx, `
			select id from linked_accounts where id = ? and org_id = ? and user_id = ? for update`, id, orgID, actor.UserID)
		if db.IsNotFound(err) {
			return ErrLinkedAccountNotFound
		}
		if err != nil {
			return err
		}
		before, err := db.Select[int64](ctx, `
			select api_key_id from linked_account_keys
			where org_id = ? and linked_account_id = ? and may_send_out`, orgID, id)
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "delete from linked_account_keys where org_id = ? and linked_account_id = ?", orgID, id); err != nil {
			return err
		}
		n, err := execCount(ctx, `
			insert into linked_account_keys (org_id, linked_account_id, api_key_id)
			select org_id, ?, id from api_keys
			where org_id = ? and created_by = ? and revoked_at is null and id = any(?)`, id, orgID, actor.UserID, keyIDs)
		if err != nil {
			return err
		}
		if n != int64(len(keyIDs)) {
			return ErrKeyNotFound
		}
		return allowSendingOut(ctx, orgID, actor.UserID, id, before, sendOutIDs)
	})
	if err != nil {
		return fmt.Errorf("accounts: allow keys: %w", err)
	}
	return nil
}

// allowSendingOut marks those of an account's keys that may send data out, and
// records the ones that couldn't before.
func allowSendingOut(ctx context.Context, orgID, userID, accountID int64, before, sendOutIDs []int64) error {
	allowed, err := db.Select[int64](ctx, `
		update linked_account_keys set may_send_out = true
		where org_id = ? and linked_account_id = ? and api_key_id = any(?)
		returning api_key_id`, orgID, accountID, sendOutIDs)
	if err != nil {
		return err
	}
	for _, keyID := range allowed {
		if slices.Contains(before, keyID) {
			continue
		}
		if err := record(ctx, orgID, &userID, AuditSendingOutAllowed, keyID, ""); err != nil {
			return err
		}
	}
	return nil
}

// UnlinkAccount deletes a linked account with its tokens, and then cancels the
// access at the app. People unlink their own; owners and admins anyone's. When
// the app can't be reached the account is gone here all the same.
func (s *Service) UnlinkAccount(ctx context.Context, orgID int64, actor Actor, id int64, cancel CancelAccess) error {
	var row linkedAccountRow
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		err := db.SelectOneInto(ctx, &row, `
			delete from linked_accounts where id = ? and org_id = ? and (user_id = ? or ?)
			returning `+linkedAccountColumns, id, orgID, actor.UserID, actor.Role.atLeast(RoleAdmin))
		if db.IsNotFound(err) {
			return ErrLinkedAccountNotFound
		}
		if err != nil {
			return err
		}
		return recordProvider(ctx, orgID, actor.UserID, AuditAccountUnlinked, row.UserID, row.ProviderID)
	})
	if err != nil {
		return fmt.Errorf("accounts: unlink account: %w", err)
	}

	ctx, stop := context.WithTimeout(context.WithoutCancel(ctx), refreshTimeout)
	defer stop()
	tokens, err := s.openTokens(row)
	if err == nil {
		defer tokens.clear()
		err = cancel(ctx, row.ProviderID, tokens.Access)
	}
	if err != nil {
		slog.WarnContext(ctx, "cancel access of unlinked account", "org_id", orgID, "provider_id", row.ProviderID, "error", err)
	}
	return nil
}

// LinkedProviders returns the providers whose accounts this key can use now.
func (s *Service) LinkedProviders(ctx context.Context, orgID, keyID int64) ([]string, error) {
	var ids []string
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		var err error
		ids, err = db.Select[string](ctx, `
			select provider_id from linked_accounts `+usableByKey+`
			where linked_accounts.org_id = ? and api_keys.id = ? and linked_accounts.state = ?
			order by provider_id`, orgID, keyID, string(LinkedAccountActive))
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("accounts: linked providers: %w", err)
	}
	return ids, nil
}

// LinkedAccountForCall opens the account a key may use at a provider: the one
// its creator linked, if they chose this key. It first replaces an access token
// that is about to end. Only one caller at a time does that; the others wait
// for it, until ctx ends.
func (s *Service) LinkedAccountForCall(ctx context.Context, orgID, keyID int64, providerID string, refresh RefreshAccess) (ProviderCredential, error) {
	for {
		cred, ready, err := s.linkedAccountForCall(ctx, orgID, keyID, providerID, refresh)
		if err != nil {
			return ProviderCredential{}, fmt.Errorf("accounts: linked account for call: %w", err)
		}
		if ready {
			return cred, nil
		}
		select {
		case <-ctx.Done():
			return ProviderCredential{}, fmt.Errorf("accounts: linked account for call: %w", ctx.Err())
		case <-time.After(refreshPoll):
		}
	}
}

// linkedAccountForCall is one attempt. It isn't ready while someone else refreshes.
func (s *Service) linkedAccountForCall(ctx context.Context, orgID, keyID int64, providerID string, refresh RefreshAccess) (ProviderCredential, bool, error) {
	var row linkedAccountRow
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		err := db.SelectOneInto(ctx, &row, `
			select `+linkedAccountColumns+` from linked_accounts `+usableByKey+`
			where linked_accounts.org_id = ? and api_keys.id = ? and provider_id = ?`, orgID, keyID, providerID)
		if db.IsNotFound(err) {
			return ErrLinkedAccountNotFound
		}
		return err
	})
	if err != nil {
		return ProviderCredential{}, false, err
	}
	state, err := ParseLinkedAccountState(row.State)
	if err != nil {
		return ProviderCredential{}, false, err
	}
	if state == LinkedAccountExpired {
		return ProviderCredential{}, false, ErrLinkedAccountExpired
	}
	tokens, err := s.openTokens(row)
	if err != nil {
		return ProviderCredential{}, false, err
	}
	current := ProviderCredential{ID: row.ID, CredentialRevision: row.CredentialRevision, Secret: tokens.Access}

	now := date.Now(ctx)
	if row.AccessExpiresAt == nil || now.Before(row.AccessExpiresAt.Add(-refreshEarly)) {
		clear(tokens.Refresh)
		return current, true, nil
	}
	usable := now.Before(*row.AccessExpiresAt)
	if len(tokens.Refresh) == 0 {
		if usable {
			return current, true, nil
		}
		return ProviderCredential{}, false, errors.Join(ErrLinkedAccountExpired, expireAccount(ctx, row))
	}
	claimed, err := claimRefresh(ctx, row, now)
	if err != nil || !claimed {
		tokens.clear()
		return ProviderCredential{}, false, err
	}

	defer clear(tokens.Refresh)
	fresh, stored, err := s.refreshAccount(ctx, row, tokens.Refresh, refresh)
	if err != nil && usable && !errors.Is(err, ErrLinkedAccountExpired) {
		slog.WarnContext(ctx, "refresh linked account", "org_id", orgID, "provider_id", providerID, "error", err)
		return current, true, nil
	}
	clear(tokens.Access)
	return fresh, stored, err
}

// refreshAccount trades the refresh token for new tokens and stores them. It
// finishes even when the caller hangs up: the old tokens may be dead already.
// stored is false when the account was replaced or unlinked meanwhile.
func (s *Service) refreshAccount(ctx context.Context, row linkedAccountRow, old []byte, refresh RefreshAccess) (cred ProviderCredential, stored bool, err error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), refreshTimeout)
	defer cancel()

	tokens, err := refresh(ctx, row.ProviderID, old)
	if errors.Is(err, ErrAccessRefused) {
		return ProviderCredential{}, false, errors.Join(ErrLinkedAccountExpired, expireAccount(ctx, row))
	}
	if err != nil {
		return ProviderCredential{}, false, errors.Join(ErrRefreshFailed, err, releaseRefresh(ctx, row))
	}
	if len(tokens.Refresh) == 0 {
		tokens.Refresh = old // The app didn't replace it.
	}
	sealed, err := s.sealTokens(row.OrgID, row.UserID, row.ProviderID, tokens)
	if err != nil {
		return ProviderCredential{}, false, err
	}
	err = inOrg(ctx, row.OrgID, func(ctx context.Context) error {
		now := date.Now(ctx)
		n, err := execCount(ctx, `
			update linked_accounts set
				kid = ?, ciphertext = ?, key_version = ?, access_expires_at = ?,
				credential_revision = credential_revision + 1, refreshing_until = null, updated_at = ?
			where id = ? and org_id = ? and credential_revision = ? and state = ?`,
			sealed.Kid, sealed.Ciphertext, sealed.KeyVersion, tokens.expiresAt(now), now,
			row.ID, row.OrgID, row.CredentialRevision, string(LinkedAccountActive))
		stored = n > 0
		return err
	})
	if err != nil {
		return ProviderCredential{}, false, err
	}
	return ProviderCredential{ID: row.ID, CredentialRevision: row.CredentialRevision + 1, Secret: tokens.Access}, stored, nil
}

// RecordLinkedAccountUse records a completed call against the revision it used.
// A rejected token is refreshed before the next call; without a way to refresh
// it, that call finds the account expired.
func (s *Service) RecordLinkedAccountUse(ctx context.Context, orgID, id, revision int64, status catalog.KeyStatus) error {
	now := date.Now(ctx)
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		if status == catalog.KeyRejected {
			if _, err := db.Exec(ctx, `
				update linked_accounts set access_expires_at = ?, updated_at = ?
				where id = ? and org_id = ? and credential_revision = ?`, now, now, id, orgID, revision); err != nil {
				return err
			}
		}
		_, err := db.Exec(ctx, `
			update linked_accounts set last_used_at = ?
			where id = ? and org_id = ? and (last_used_at is null or last_used_at < ?)`,
			now, id, orgID, now.Add(-time.Minute))
		return err
	})
	if err != nil {
		return fmt.Errorf("accounts: record linked account use: %w", err)
	}
	return nil
}

// claimRefresh reports whether the caller may use the refresh token now.
func claimRefresh(ctx context.Context, row linkedAccountRow, now time.Time) (claimed bool, err error) {
	err = inOrg(ctx, row.OrgID, func(ctx context.Context) error {
		n, err := execCount(ctx, `
			update linked_accounts set refreshing_until = ?
			where id = ? and org_id = ? and credential_revision = ? and state = ?
				and (refreshing_until is null or refreshing_until <= ?)`,
			now.Add(refreshLease), row.ID, row.OrgID, row.CredentialRevision, string(LinkedAccountActive), now)
		claimed = n > 0
		return err
	})
	return claimed, err
}

func releaseRefresh(ctx context.Context, row linkedAccountRow) error {
	return inOrg(ctx, row.OrgID, func(ctx context.Context) error {
		_, err := db.Exec(ctx, `
			update linked_accounts set refreshing_until = null
			where id = ? and org_id = ? and credential_revision = ?`, row.ID, row.OrgID, row.CredentialRevision)
		return err
	})
}

// expireAccount marks the account as needing a new sign-in, unless it had one meanwhile.
func expireAccount(ctx context.Context, row linkedAccountRow) error {
	return inOrg(ctx, row.OrgID, func(ctx context.Context) error {
		_, err := db.Exec(ctx, `
			update linked_accounts set state = ?, refreshing_until = null, updated_at = ?
			where id = ? and org_id = ? and credential_revision = ? and state = any(?)`,
			string(LinkedAccountExpired), date.Now(ctx), row.ID, row.OrgID, row.CredentialRevision,
			linkedAccountFrom(LinkedAccountExpired))
		return err
	})
}

// usableByKey joins an account to the keys that may use it. The creator is
// compared again here, not only when the person chose the key.
const usableByKey = `
	join linked_account_keys on linked_account_keys.org_id = linked_accounts.org_id
		and linked_account_keys.linked_account_id = linked_accounts.id
	join api_keys on api_keys.org_id = linked_account_keys.org_id
		and api_keys.id = linked_account_keys.api_key_id
		and api_keys.created_by = linked_accounts.user_id`

const linkedAccountColumns = `linked_accounts.id, linked_accounts.org_id, user_id, provider_id, linked_accounts.state,
	credential_revision, access_expires_at, kid, ciphertext, key_version`

type linkedAccountRow struct {
	ID                 int64      `db:"id"`
	OrgID              int64      `db:"org_id"`
	UserID             int64      `db:"user_id"`
	ProviderID         string     `db:"provider_id"`
	State              string     `db:"state"`
	CredentialRevision int64      `db:"credential_revision"`
	AccessExpiresAt    *time.Time `db:"access_expires_at"`
	sealedTokens
}

type sealedTokens struct {
	Kid        []byte `db:"kid"`
	Ciphertext []byte `db:"ciphertext"`
	KeyVersion int16  `db:"key_version"`
}

// storedTokens is what is sealed. Its fields are part of what is stored: don't rename them.
type storedTokens struct {
	Access  []byte `json:"access"`
	Refresh []byte `json:"refresh,omitempty"`
}

func (t storedTokens) clear() {
	clear(t.Access)
	clear(t.Refresh)
}

func (s *Service) sealTokens(orgID, userID int64, providerID string, tokens AccountTokens) (sealedTokens, error) {
	if len(tokens.Access) == 0 {
		return sealedTokens{}, ErrInvalidProviderKey
	}
	plaintext, err := json.Marshal(storedTokens{Access: tokens.Access, Refresh: tokens.Refresh})
	if err != nil {
		return sealedTokens{}, err
	}
	defer clear(plaintext)
	kid := make([]byte, 16)
	if _, err := rand.Read(kid); err != nil {
		return sealedTokens{}, err
	}
	version, ciphertext, err := s.providerKeys.seal(linkedAccountAAD(orgID, userID, providerID, kid), plaintext)
	if err != nil {
		return sealedTokens{}, err
	}
	return sealedTokens{Kid: kid, Ciphertext: ciphertext, KeyVersion: int16(version)}, nil
}

// openTokens decrypts an account's tokens. They open only with the org, person,
// provider and kid they were sealed for.
func (s *Service) openTokens(row linkedAccountRow) (storedTokens, error) {
	if row.KeyVersion < 1 || row.KeyVersion > math.MaxUint8 {
		return storedTokens{}, ErrSealedKey
	}
	plaintext, err := s.providerKeys.open(uint8(row.KeyVersion), linkedAccountAAD(row.OrgID, row.UserID, row.ProviderID, row.Kid), row.Ciphertext)
	if err != nil {
		return storedTokens{}, err
	}
	defer clear(plaintext)
	var tokens storedTokens
	if json.Unmarshal(plaintext, &tokens) != nil { // The error could quote a token.
		return storedTokens{}, ErrSealedKey
	}
	return tokens, nil
}

// linkedAccountAAD encodes the permanent binding between a ciphertext and its row.
func linkedAccountAAD(orgID, userID int64, providerID string, kid []byte) []byte {
	return []byte("agentsrouter/linked-account/v1\x00" + strconv.FormatInt(orgID, 10) + "\x00" + strconv.FormatInt(userID, 10) +
		"\x00" + providerID + "\x00" + hex.EncodeToString(kid))
}
