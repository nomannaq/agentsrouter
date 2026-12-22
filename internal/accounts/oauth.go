package accounts

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

const (
	// codeTTL is how long an app has to exchange the code from the browser.
	codeTTL = time.Minute
	// accessTTL is short because a stolen access token works until it ends.
	accessTTL = time.Hour
	// refreshTTL starts again with every refresh, so only an unused app is signed out.
	refreshTTL = 30 * 24 * time.Hour
	// refreshGrace is how long a refresh token that was just replaced works again.
	// Without it, one lost answer or two refreshes at once would sign the app out.
	refreshGrace = time.Minute
)

// AppSignIn is an app that someone allowed on the consent page. The caller has
// checked that RedirectURI belongs to ClientID.
type AppSignIn struct {
	ClientID    string
	Name        string
	RedirectURI string
	// CodeChallenge is the S256 challenge the app sent.
	CodeChallenge string
}

// CodeExchange is an app's request to turn its code into tokens.
type CodeExchange struct {
	Code     string
	ClientID string
	// RedirectURI may be empty: OAuth 2.1 dropped it here, and older apps still send it.
	RedirectURI string
	Verifier    string
}

// Tokens is what an app gets once. Only their hashes are stored.
type Tokens struct {
	Access    string
	Refresh   string
	ExpiresIn time.Duration
}

// ConnectApp connects the app to the org for userID and returns a code for it to
// exchange. Someone who connects the same app again keeps its row and budget.
// The caller checks that their role may connect apps. Someone outside the org
// gets ErrNotMember.
func (s *Service) ConnectApp(ctx context.Context, orgID, userID int64, app AppSignIn) (string, error) {
	code := newCredential(codePrefix, rand.Text())
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		// RemoveMember locks this row too. Without it, an app connected while its
		// owner is being removed would stay connected.
		_, err := db.SelectOne[int64](ctx, "select id from orgs where id = ? and deleted_at is null for no key update", orgID)
		if db.IsNotFound(err) {
			return ErrNotMember
		}
		if err != nil {
			return err
		}
		if _, err := memberRole(ctx, orgID, userID); err != nil {
			return err
		}
		keyID, err := saveApp(ctx, orgID, userID, app)
		if err != nil {
			return err
		}

		now := date.Now(ctx)
		return db.Table("oauth_grants").Insert(ctx, db.Values{
			"org_id":          orgID,
			"api_key_id":      keyID,
			"code_hash":       hashKey(s.keySecret, code),
			"code_challenge":  app.CodeChallenge,
			"redirect_uri":    app.RedirectURI,
			"code_expires_at": now.Add(codeTTL),
			"created_at":      now,
		})
	})
	if err != nil {
		return "", fmt.Errorf("accounts: connect app: %w", err)
	}

	return code, nil
}

// saveApp returns the user's row for this app, new or existing. The org lock
// keeps two requests from both adding it.
func saveApp(ctx context.Context, orgID, userID int64, app AppSignIn) (int64, error) {
	id, err := db.SelectOne[int64](ctx, `
		update api_keys set name = ?
		where org_id = ? and created_by = ? and oauth_client_id = ? and kind = ? and revoked_at is null
		returning id`, app.Name, orgID, userID, app.ClientID, string(KindApp))
	if err == nil || !db.IsNotFound(err) {
		return id, err
	}

	id, err = db.Table("api_keys").InsertGetID(ctx, db.Values{
		"org_id":          orgID,
		"kind":            string(KindApp),
		"name":            app.Name,
		"display_prefix":  "",
		"oauth_client_id": app.ClientID,
		"created_by":      userID,
		"created_at":      date.Now(ctx),
	})
	if err != nil {
		return 0, err
	}

	return id, record(ctx, orgID, &userID, AuditAppConnected, id, "")
}

// ExchangeCode turns a code into tokens, once. Every refusal is ErrInvalidGrant.
// Using a code a second time also ends the sign-in, because one of the two
// users stole it.
func (s *Service) ExchangeCode(ctx context.Context, in CodeExchange) (Tokens, error) {
	if !validCredential(codePrefix, in.Code) {
		return Tokens{}, fmt.Errorf("accounts: exchange code: %w", ErrInvalidGrant)
	}
	found, err := db.SelectOne[struct {
		GrantID int64 `db:"grant_id"`
		OrgID   int64 `db:"org_id"`
	}](ctx, "select * from oauth_code_lookup(?)", hashKey(s.keySecret, in.Code))
	if db.IsNotFound(err) {
		return Tokens{}, fmt.Errorf("accounts: exchange code: %w", ErrInvalidGrant)
	}
	if err != nil {
		return Tokens{}, fmt.Errorf("accounts: exchange code: %w", err)
	}

	var tokens Tokens
	reused := false
	err = inOrg(ctx, found.OrgID, func(ctx context.Context) error {
		grant, err := lockGrant(ctx, found.GrantID, in.ClientID)
		if err != nil {
			return err
		}
		if in.RedirectURI != "" && in.RedirectURI != grant.RedirectURI {
			return ErrInvalidGrant
		}
		// Before the check for a second use: someone who only has the code must
		// not be able to end the sign-in with it.
		if !verifies(in.Verifier, grant.CodeChallenge) {
			return ErrInvalidGrant
		}
		if grant.CodeUsedAt != nil {
			reused = true

			return endGrant(ctx, grant.ID)
		}
		now := date.Now(ctx)
		if !grant.CodeExpiresAt.After(now) {
			return ErrInvalidGrant
		}
		if _, err := db.Exec(ctx, "update oauth_grants set code_used_at = ? where id = ?", now, grant.ID); err != nil {
			return err
		}
		tokens, err = s.issueTokens(ctx, found.OrgID, grant.ID)

		return err
	})
	if err != nil {
		return Tokens{}, fmt.Errorf("accounts: exchange code: %w", err)
	}
	if reused {
		return Tokens{}, fmt.Errorf("accounts: exchange code: used twice: %w", ErrInvalidGrant)
	}

	return tokens, nil
}

// RefreshTokens replaces a refresh token with new tokens. Every refusal is
// ErrInvalidGrant. A token that was replaced more than refreshGrace ago also
// ends the sign-in: the app and a thief both have it, and we can't tell which
// one is asking.
func (s *Service) RefreshTokens(ctx context.Context, refresh, clientID string) (Tokens, error) {
	if !validCredential(refreshPrefix, refresh) {
		return Tokens{}, fmt.Errorf("accounts: refresh tokens: %w", ErrInvalidGrant)
	}
	found, err := s.findToken(ctx, refresh)
	if db.IsNotFound(err) {
		return Tokens{}, fmt.Errorf("accounts: refresh tokens: %w", ErrInvalidGrant)
	}
	if err != nil {
		return Tokens{}, fmt.Errorf("accounts: refresh tokens: %w", err)
	}
	if !found.Usable {
		return Tokens{}, fmt.Errorf("accounts: refresh tokens: %w", ErrInvalidGrant)
	}

	var tokens Tokens
	reused := false
	err = inOrg(ctx, found.OrgID, func(ctx context.Context) error {
		// The grant is locked before its token is read, so refreshes take turns.
		grant, err := lockGrant(ctx, found.GrantID, clientID)
		if err != nil {
			return err
		}
		now := date.Now(ctx)
		usedAt, err := db.SelectOne[*time.Time](ctx, "select used_at from oauth_tokens where id = ?", found.TokenID)
		if err != nil {
			return err
		}
		if usedAt != nil && now.Sub(*usedAt) > refreshGrace {
			reused = true

			return endGrant(ctx, grant.ID)
		}
		// The first use counts: using it again must not extend the grace period.
		if _, err := db.Exec(ctx, "update oauth_tokens set used_at = ? where id = ? and used_at is null", now, found.TokenID); err != nil {
			return err
		}
		tokens, err = s.issueTokens(ctx, found.OrgID, grant.ID)

		return err
	})
	if err != nil {
		return Tokens{}, fmt.Errorf("accounts: refresh tokens: %w", err)
	}
	if reused {
		return Tokens{}, fmt.Errorf("accounts: refresh tokens: used twice: %w", ErrInvalidGrant)
	}

	return tokens, nil
}

// AuthenticateToken returns the org and key IDs for an access token, which stand
// for the connected app everywhere a key's do. ErrTokenEnded is a token that was
// ours, so the caller shouldn't count it as a guess.
func (s *Service) AuthenticateToken(ctx context.Context, access string) (orgID, keyID int64, err error) {
	if !validCredential(accessPrefix, access) {
		return 0, 0, fmt.Errorf("accounts: authenticate token: %w", ErrInvalidToken)
	}
	found, err := s.findToken(ctx, access)
	if db.IsNotFound(err) {
		return 0, 0, fmt.Errorf("accounts: authenticate token: %w", ErrInvalidToken)
	}
	if err != nil {
		return 0, 0, fmt.Errorf("accounts: authenticate token: %w", err)
	}
	if !found.Usable {
		return 0, 0, fmt.Errorf("accounts: authenticate token: %w", ErrTokenEnded)
	}
	if err := markUsed(ctx, found.OrgID, found.KeyID); err != nil {
		return 0, 0, fmt.Errorf("accounts: authenticate token: %w", err)
	}

	return found.OrgID, found.KeyID, nil
}

// SignOutApp ends the sign-in that an access or refresh token belongs to, when
// the app asks for it. The app stays connected, and so does its budget. A token
// that is unknown or already ended is success, and another app's changes nothing.
func (s *Service) SignOutApp(ctx context.Context, token, clientID string) error {
	if !validCredential(accessPrefix, token) && !validCredential(refreshPrefix, token) {
		return nil
	}
	found, err := s.findToken(ctx, token)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("accounts: sign out app: %w", err)
	}

	err = inOrg(ctx, found.OrgID, func(ctx context.Context) error {
		grant, err := lockGrant(ctx, found.GrantID, clientID)
		if err != nil {
			return err
		}

		return endGrant(ctx, grant.ID)
	})
	if err != nil && !errors.Is(err, ErrInvalidGrant) {
		return fmt.Errorf("accounts: sign out app: %w", err)
	}

	return nil
}

// PruneOAuth deletes tokens long after they ended, and sign-ins without any.
func (s *Service) PruneOAuth(ctx context.Context) error {
	if _, err := db.Exec(ctx, "select prune_oauth()"); err != nil {
		return fmt.Errorf("accounts: prune oauth: %w", err)
	}

	return nil
}

type tokenLookup struct {
	TokenID int64 `db:"token_id"`
	GrantID int64 `db:"grant_id"`
	KeyID   int64 `db:"key_id"`
	OrgID   int64 `db:"org_id"`
	Usable  bool  `db:"usable"`
}

func (s *Service) findToken(ctx context.Context, token string) (tokenLookup, error) {
	return db.SelectOne[tokenLookup](ctx, "select * from oauth_token_lookup(?)", hashKey(s.keySecret, token))
}

type oauthGrant struct {
	ID            int64      `db:"id"`
	CodeChallenge string     `db:"code_challenge"`
	RedirectURI   string     `db:"redirect_uri"`
	CodeExpiresAt time.Time  `db:"code_expires_at"`
	CodeUsedAt    *time.Time `db:"code_used_at"`
}

// lockGrant locks a sign-in that is still open and belongs to clientID, for the
// rest of the transaction. Anything else is ErrInvalidGrant.
func lockGrant(ctx context.Context, grantID int64, clientID string) (oauthGrant, error) {
	grant, err := db.SelectOne[oauthGrant](ctx, `
		select oauth_grants.id, code_challenge, redirect_uri, code_expires_at, code_used_at
		from oauth_grants
		join api_keys on api_keys.id = oauth_grants.api_key_id
		where oauth_grants.id = ? and oauth_grants.revoked_at is null
			and api_keys.oauth_client_id = ? and api_keys.revoked_at is null
		for no key update of oauth_grants`, grantID, clientID)
	if db.IsNotFound(err) {
		return oauthGrant{}, ErrInvalidGrant
	}

	return grant, err
}

func endGrant(ctx context.Context, grantID int64) error {
	_, err := db.Exec(ctx, "update oauth_grants set revoked_at = ? where id = ? and revoked_at is null", date.Now(ctx), grantID)

	return err
}

func (s *Service) issueTokens(ctx context.Context, orgID, grantID int64) (Tokens, error) {
	tokens := Tokens{
		Access:    newCredential(accessPrefix, rand.Text()),
		Refresh:   newCredential(refreshPrefix, rand.Text()),
		ExpiresIn: accessTTL,
	}
	now := date.Now(ctx)
	_, err := db.Exec(ctx, `
		insert into oauth_tokens (org_id, grant_id, hash, expires_at, created_at)
		values (?, ?, ?, ?, ?), (?, ?, ?, ?, ?)`,
		orgID, grantID, hashKey(s.keySecret, tokens.Access), now.Add(accessTTL), now,
		orgID, grantID, hashKey(s.keySecret, tokens.Refresh), now.Add(refreshTTL), now)
	if err != nil {
		return Tokens{}, err
	}

	return tokens, nil
}

// verifies reports whether verifier is the secret behind an S256 challenge.
func verifies(verifier, challenge string) bool {
	sum := sha256.Sum256([]byte(verifier))
	got := base64.RawURLEncoding.EncodeToString(sum[:])

	return subtle.ConstantTimeCompare([]byte(got), []byte(challenge)) == 1
}
