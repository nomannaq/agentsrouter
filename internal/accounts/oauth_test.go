package accounts_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/internal/accounts"
	"app/tests"
)

const (
	testClient   = "https://app.example.com/client.json"
	testRedirect = "https://app.example.com/callback"
)

// signIn is an app that was allowed and hasn't exchanged its code yet.
type signIn struct {
	svc         *accounts.Service
	user, org   int64
	code, proof string
}

func connect(t *testing.T, ctx context.Context, orgID, userID int64, clientID string) signIn {
	t.Helper()

	in := signIn{svc: tests.Accounts(t), user: userID, org: orgID, proof: rand.Text() + rand.Text()}
	sum := sha256.Sum256([]byte(in.proof))
	code, err := in.svc.ConnectApp(ctx, orgID, userID, accounts.AppSignIn{
		ClientID: clientID, Name: "Claude", RedirectURI: testRedirect,
		CodeChallenge: base64.RawURLEncoding.EncodeToString(sum[:]),
	})
	if err != nil {
		t.Fatal(err)
	}
	in.code = code

	return in
}

func (s signIn) exchange(ctx context.Context) (accounts.Tokens, error) {
	return s.svc.ExchangeCode(ctx, accounts.CodeExchange{
		Code: s.code, ClientID: testClient, RedirectURI: testRedirect, Verifier: s.proof,
	})
}

func (s signIn) tokens(t *testing.T, ctx context.Context) accounts.Tokens {
	t.Helper()

	tokens, err := s.exchange(ctx)
	if err != nil {
		t.Fatal(err)
	}

	return tokens
}

// newSignIn connects the test app for a new user in a new org.
func newSignIn(t *testing.T) (context.Context, signIn) {
	t.Helper()

	client := tests.New(t)
	user, orgID := createOrg(t, client.Context(), client, "Ada")

	return client.Context(), connect(t, client.Context(), orgID, user.ID, testClient)
}

func execInOrg(t *testing.T, ctx context.Context, orgID int64, query string, args ...any) {
	t.Helper()

	err := accounts.InOrg(ctx, orgID, func(ctx context.Context) error {
		_, err := db.Exec(ctx, query, args...)

		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func wantToken(t *testing.T, ctx context.Context, svc *accounts.Service, access string, want error) {
	t.Helper()

	if _, _, err := svc.AuthenticateToken(ctx, access); !errors.Is(err, want) {
		t.Fatalf("access token: %v, want %v", err, want)
	}
}

func wantInvalidGrant(t *testing.T, err error) {
	t.Helper()

	if !errors.Is(err, accounts.ErrInvalidGrant) {
		t.Fatalf("error = %v, want ErrInvalidGrant", err)
	}
}

func TestAnAppConnectsAndItsTokenStandsForItsRow(t *testing.T) {
	ctx, in := newSignIn(t)
	tokens := in.tokens(t, ctx)
	if tokens.ExpiresIn != time.Hour {
		t.Fatalf("expires in %s, want 1h", tokens.ExpiresIn)
	}

	orgID, keyID, err := in.svc.AuthenticateToken(ctx, tokens.Access)
	if err != nil {
		t.Fatal(err)
	}
	keys, err := in.svc.Keys(ctx, in.org)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 1 || keys[0].ID != keyID || orgID != in.org {
		t.Fatalf("token = org %d, key %d; want org %d and its one key", orgID, keyID, in.org)
	}
	if keys[0].Kind != accounts.KindApp || keys[0].Name != "Claude" || keys[0].LastUsedAt == nil {
		t.Fatalf("listed as %+v, want a used app named Claude", keys[0])
	}

	event := findEvent(t, auditEvents(t, ctx, in.org), accounts.AuditAppConnected)
	wantEvent(t, event, accounts.AuditAppConnected, in.user, keyID, "")
	wantLabel(t, event.TargetLabel, "Claude")
}

// Each credential works only where it belongs.
func TestTokensAreNotInterchangeable(t *testing.T) {
	ctx, in := newSignIn(t)
	tokens := in.tokens(t, ctx)
	key, _, err := in.svc.CreateKey(ctx, in.org, in.user, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}

	for name, wrong := range map[string]string{"refresh token": tokens.Refresh, "code": in.code, "API key": key, "nothing": ""} {
		if _, _, err := in.svc.AuthenticateToken(ctx, wrong); !errors.Is(err, accounts.ErrInvalidToken) {
			t.Errorf("%s as access token: %v, want ErrInvalidToken", name, err)
		}
	}
	for name, wrong := range map[string]string{"access token": tokens.Access, "refresh token": tokens.Refresh} {
		if _, _, err := in.svc.Authenticate(ctx, wrong, ""); !errors.Is(err, accounts.ErrInvalidKey) {
			t.Errorf("%s as API key: %v, want ErrInvalidKey", name, err)
		}
	}
	_, err = in.svc.RefreshTokens(ctx, tokens.Access, testClient)
	wantInvalidGrant(t, err)
}

func TestExchangeRefusals(t *testing.T) {
	ctx, in := newSignIn(t)
	valid := accounts.CodeExchange{Code: in.code, ClientID: testClient, RedirectURI: testRedirect, Verifier: in.proof}

	for name, change := range map[string]func(*accounts.CodeExchange){
		"malformed code": func(e *accounts.CodeExchange) { e.Code = "nope" },
		"changed code":   func(e *accounts.CodeExchange) { e.Code += "A" },
		"other app":      func(e *accounts.CodeExchange) { e.ClientID = "https://evil.example.com/client.json" },
		"other redirect": func(e *accounts.CodeExchange) { e.RedirectURI = testRedirect + "/" },
		"wrong verifier": func(e *accounts.CodeExchange) { e.Verifier = rand.Text() + rand.Text() },
		"no verifier":    func(e *accounts.CodeExchange) { e.Verifier = "" },
		"challenge as proof": func(e *accounts.CodeExchange) {
			sum := sha256.Sum256([]byte(e.Verifier))
			e.Verifier = base64.RawURLEncoding.EncodeToString(sum[:])
		},
	} {
		t.Run(name, func(t *testing.T) {
			changed := valid
			change(&changed)
			_, err := in.svc.ExchangeCode(ctx, changed)
			wantInvalidGrant(t, err)
		})
	}

	// None of those used the code up, and OAuth 2.1 apps leave the redirect out.
	valid.RedirectURI = ""
	if _, err := in.svc.ExchangeCode(ctx, valid); err != nil {
		t.Fatalf("the right request after the wrong ones: %v", err)
	}
}

func TestAnOldCodeIsRefused(t *testing.T) {
	ctx, in := newSignIn(t)
	execInOrg(t, ctx, in.org, "update oauth_grants set code_expires_at = now() - interval '1 second'")

	_, err := in.exchange(ctx)
	wantInvalidGrant(t, err)
}

func TestUsingACodeTwiceEndsTheSignIn(t *testing.T) {
	ctx, in := newSignIn(t)
	tokens := in.tokens(t, ctx)

	// Someone with only the code can't end it.
	_, err := in.svc.ExchangeCode(ctx, accounts.CodeExchange{Code: in.code, ClientID: testClient, Verifier: "guess"})
	wantInvalidGrant(t, err)
	wantToken(t, ctx, in.svc, tokens.Access, nil)

	_, err = in.exchange(ctx)
	wantInvalidGrant(t, err)
	wantToken(t, ctx, in.svc, tokens.Access, accounts.ErrInvalidToken)
	_, err = in.svc.RefreshTokens(ctx, tokens.Refresh, testClient)
	wantInvalidGrant(t, err)
}

func TestRefreshReplacesTheToken(t *testing.T) {
	ctx, in := newSignIn(t)
	first := in.tokens(t, ctx)

	_, err := in.svc.RefreshTokens(ctx, first.Refresh, "https://evil.example.com/client.json")
	wantInvalidGrant(t, err)

	second, err := in.svc.RefreshTokens(ctx, first.Refresh, testClient)
	if err != nil {
		t.Fatal(err)
	}
	if second.Refresh == first.Refresh || second.Access == first.Access {
		t.Fatal("refresh returned the same token")
	}
	wantToken(t, ctx, in.svc, second.Access, nil)

	// The answer was lost, so the app asks again.
	if _, err := in.svc.RefreshTokens(ctx, first.Refresh, testClient); err != nil {
		t.Fatalf("again within a minute: %v", err)
	}
	// Asking again must not have started the minute anew.
	execInOrg(t, ctx, in.org, "update oauth_tokens set used_at = used_at - interval '50 seconds' where used_at is not null")
	if _, err := in.svc.RefreshTokens(ctx, first.Refresh, testClient); err != nil {
		t.Fatalf("after 50 seconds: %v", err)
	}
	execInOrg(t, ctx, in.org, "update oauth_tokens set used_at = used_at - interval '11 seconds' where used_at is not null")

	_, err = in.svc.RefreshTokens(ctx, first.Refresh, testClient)
	wantInvalidGrant(t, err)
	wantToken(t, ctx, in.svc, second.Access, accounts.ErrInvalidToken)
	_, err = in.svc.RefreshTokens(ctx, second.Refresh, testClient)
	wantInvalidGrant(t, err)
}

func TestExpiredTokens(t *testing.T) {
	ctx, in := newSignIn(t)
	tokens := in.tokens(t, ctx)

	execInOrg(t, ctx, in.org, "update oauth_tokens set expires_at = expires_at - interval '61 minutes'")
	wantToken(t, ctx, in.svc, tokens.Access, accounts.ErrInvalidToken)
	next, err := in.svc.RefreshTokens(ctx, tokens.Refresh, testClient)
	if err != nil {
		t.Fatalf("refresh after the access token expired: %v", err)
	}

	execInOrg(t, ctx, in.org, "update oauth_tokens set expires_at = expires_at - interval '31 days'")
	_, err = in.svc.RefreshTokens(ctx, next.Refresh, testClient)
	wantInvalidGrant(t, err)
}

func TestWhatEndsAnAppsAccess(t *testing.T) {
	for name, end := range map[string]func(t *testing.T, ctx context.Context, in signIn, keyID int64){
		"disconnecting it": func(t *testing.T, ctx context.Context, in signIn, keyID int64) {
			if err := in.svc.RevokeKey(ctx, in.org, in.user, keyID); err != nil {
				t.Fatal(err)
			}
			event := findEvent(t, auditEvents(t, ctx, in.org), accounts.AuditAppDisconnected)
			wantEvent(t, event, accounts.AuditAppDisconnected, in.user, keyID, "")
			if n := countAction(auditEvents(t, ctx, in.org), accounts.AuditKeyRevoked); n != 0 {
				t.Fatal("disconnecting an app was recorded as revoking a key")
			}
		},
		"removing the person": func(t *testing.T, ctx context.Context, in signIn, _ int64) {
			other, err := factories.User.Create(ctx)
			if err != nil {
				t.Fatal(err)
			}
			addMember(t, ctx, in.org, other.ID, accounts.RoleOwner, time.Now())
			if err := in.svc.RemoveMember(ctx, in.org, accounts.Actor{UserID: other.ID, Role: accounts.RoleOwner}, in.user); err != nil {
				t.Fatal(err)
			}
		},
		"deleting the workspace": func(t *testing.T, ctx context.Context, in signIn, _ int64) {
			execInOrg(t, ctx, in.org, "update orgs set deleted_at = now()")
		},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, in := newSignIn(t)
			tokens := in.tokens(t, ctx)
			_, keyID, err := in.svc.AuthenticateToken(ctx, tokens.Access)
			if err != nil {
				t.Fatal(err)
			}
			waiting := connect(t, ctx, in.org, in.user, testClient)

			end(t, ctx, in, keyID)
			_, err = waiting.exchange(ctx)
			wantInvalidGrant(t, err)
			wantToken(t, ctx, in.svc, tokens.Access, accounts.ErrInvalidToken)
			_, err = in.svc.RefreshTokens(ctx, tokens.Refresh, testClient)
			wantInvalidGrant(t, err)
		})
	}
}

func TestSigningOutEndsOnlyThatSignIn(t *testing.T) {
	ctx, in := newSignIn(t)
	tokens := in.tokens(t, ctx)
	other := connect(t, ctx, in.org, in.user, testClient).tokens(t, ctx)

	if err := in.svc.SignOutApp(ctx, tokens.Refresh, testClient); err != nil {
		t.Fatal(err)
	}
	wantToken(t, ctx, in.svc, tokens.Access, accounts.ErrInvalidToken)
	_, err := in.svc.RefreshTokens(ctx, tokens.Refresh, testClient)
	wantInvalidGrant(t, err)
	wantToken(t, ctx, in.svc, other.Access, nil)
}

func TestSignOutIgnoresOtherAppsAndUnknownTokens(t *testing.T) {
	ctx, in := newSignIn(t)
	tokens := in.tokens(t, ctx)

	if err := in.svc.SignOutApp(ctx, tokens.Access, "https://evil.example.com/client.json"); err != nil {
		t.Fatal(err)
	}
	if err := in.svc.SignOutApp(ctx, "nope", testClient); err != nil {
		t.Fatal(err)
	}
	wantToken(t, ctx, in.svc, tokens.Access, nil)

	for range 2 {
		if err := in.svc.SignOutApp(ctx, tokens.Access, testClient); err != nil {
			t.Fatal(err)
		}
		wantToken(t, ctx, in.svc, tokens.Access, accounts.ErrInvalidToken)
	}
}

func TestConnectingAgainKeepsTheRow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	user, orgID := createOrg(t, ctx, client, "Ada")
	other := client.Create(factories.User)
	addMember(t, ctx, orgID, other.ID, accounts.RoleAdmin, time.Now())

	rows := func() []accounts.Key {
		keys, err := svc.Keys(ctx, orgID)
		if err != nil {
			t.Fatal(err)
		}

		return keys
	}
	connect(t, ctx, orgID, user.ID, testClient)
	connect(t, ctx, orgID, user.ID, testClient)
	if n := len(rows()); n != 1 {
		t.Fatalf("rows = %d after connecting twice, want 1", n)
	}
	if n := countAction(auditEvents(t, ctx, orgID), accounts.AuditAppConnected); n != 1 {
		t.Fatalf("app.connected = %d, want 1", n)
	}

	connect(t, ctx, orgID, user.ID, "https://other.example.com/client.json")
	connect(t, ctx, orgID, other.ID, testClient)
	if n := len(rows()); n != 3 {
		t.Fatalf("rows = %d with another app and another person, want 3", n)
	}

	for _, key := range rows() {
		if err := svc.RevokeKey(ctx, orgID, user.ID, key.ID); err != nil {
			t.Fatal(err)
		}
	}
	connect(t, ctx, orgID, user.ID, testClient)
	if n := len(rows()); n != 4 {
		t.Fatalf("rows = %d after disconnecting and connecting again, want a new one", n)
	}
}

func TestOnlyMembersConnectApps(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	_, orgID := createOrg(t, ctx, client, "Ada")
	stranger := client.Create(factories.User)

	_, err := tests.Accounts(t).ConnectApp(ctx, orgID, stranger.ID, accounts.AppSignIn{
		ClientID: testClient, Name: "Claude", RedirectURI: testRedirect, CodeChallenge: testRedirect,
	})
	if !errors.Is(err, accounts.ErrNotMember) {
		t.Fatalf("stranger: %v, want ErrNotMember", err)
	}
}

func TestSignInsAreHiddenFromOtherOrgs(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user, orgA := createOrg(t, ctx, client, "A")
	_, orgB := createOrg(t, ctx, client, "B")
	connect(t, ctx, orgA, user.ID, testClient).tokens(t, ctx)

	see := func(ctx context.Context, grants, tokens int64) {
		t.Helper()
		if n := count(t, ctx, "select count(*) from oauth_grants"); n != grants {
			t.Fatalf("grants = %d, want %d", n, grants)
		}
		if n := count(t, ctx, "select count(*) from oauth_tokens"); n != tokens {
			t.Fatalf("tokens = %d, want %d", n, tokens)
		}
	}
	see(ctx, 0, 0)
	for orgID, want := range map[int64][2]int64{orgA: {1, 2}, orgB: {0, 0}} {
		err := accounts.InOrg(ctx, orgID, func(ctx context.Context) error {
			see(ctx, want[0], want[1])

			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestSecretsAreNotStored(t *testing.T) {
	ctx, in := newSignIn(t)
	tokens := in.tokens(t, ctx)

	err := accounts.InOrg(ctx, in.org, func(ctx context.Context) error {
		for _, secret := range []string{in.code, in.proof, tokens.Access, tokens.Refresh} {
			found, err := db.SelectOne[bool](ctx, `
				select exists (select 1 from oauth_grants where strpos(oauth_grants::text, ?) > 0)
					or exists (select 1 from oauth_tokens where strpos(oauth_tokens::text, ?) > 0)`, secret, secret)
			if err != nil {
				return err
			}
			if found {
				t.Error("a secret is stored as it is")
			}
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestPruneOAuth(t *testing.T) {
	ctx, in := newSignIn(t)
	tokens := in.tokens(t, ctx)
	connect(t, ctx, in.org, in.user, testClient) // never exchanged

	left := func() (grants, tokens int64) {
		if err := in.svc.PruneOAuth(ctx); err != nil {
			t.Fatal(err)
		}
		if err := accounts.InOrg(ctx, in.org, func(ctx context.Context) error {
			grants = count(t, ctx, "select count(*) from oauth_grants")
			tokens = count(t, ctx, "select count(*) from oauth_tokens")

			return nil
		}); err != nil {
			t.Fatal(err)
		}

		return grants, tokens
	}
	if g, n := left(); g != 2 || n != 2 {
		t.Fatalf("fresh: %d sign-ins and %d tokens left, want 2 and 2", g, n)
	}
	execInOrg(t, ctx, in.org, "update oauth_grants set created_at = now() - interval '2 days'")
	if g, n := left(); g != 1 || n != 2 {
		t.Fatalf("after two days: %d sign-ins and %d tokens left, want 1 and 2", g, n)
	}
	execInOrg(t, ctx, in.org, "update oauth_tokens set expires_at = expires_at - interval '30 days 2 hours'")
	if g, n := left(); g != 1 || n != 1 {
		t.Fatalf("access token long gone: %d sign-ins and %d tokens left, want 1 and 1", g, n)
	}
	wantToken(t, ctx, in.svc, tokens.Access, accounts.ErrInvalidToken)
	execInOrg(t, ctx, in.org, "update oauth_tokens set expires_at = expires_at - interval '30 days'")
	if g, n := left(); g != 0 || n != 0 {
		t.Fatalf("all long gone: %d sign-ins and %d tokens left, want none", g, n)
	}
}

func TestKeyKindsMatchTheDatabase(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	_, orgID := createOrg(t, ctx, client, "Ada")

	insert := func(kind string, hash, clientID any) error {
		return accounts.InOrg(ctx, orgID, func(ctx context.Context) error {
			_, err := db.Exec(ctx, `
				insert into api_keys (org_id, name, display_prefix, kind, hash, oauth_client_id, created_at)
				values (?, 'x', '', ?, ?, ?, now())`, orgID, kind, hash, clientID)

			return err
		})
	}
	for _, kind := range []accounts.KeyKind{accounts.KindKey, accounts.KindApp} {
		if got, err := accounts.ParseKeyKind(string(kind)); err != nil || got != kind {
			t.Fatalf("parse %s: %q, %v", kind, got, err)
		}
	}
	if _, err := accounts.ParseKeyKind("robot"); err == nil {
		t.Fatal("parse robot: want an error")
	}

	if err := insert("key", "h1", nil); err != nil {
		t.Fatalf("key: %v", err)
	}
	if err := insert("app", nil, testClient); err != nil {
		t.Fatalf("app: %v", err)
	}
	for name, err := range map[string]error{
		"unknown kind":       insert("robot", "h2", nil),
		"key without a hash": insert("key", nil, nil),
		"key with an app ID": insert("key", "h3", testClient),
		"app with a hash":    insert("app", "h4", testClient),
		"app without its ID": insert("app", nil, nil),
	} {
		var queryErr *db.QueryError
		if !errors.As(err, &queryErr) || queryErr.Code != "23514" {
			t.Errorf("%s: %v, want a check violation", name, err)
		}
	}
}

// Many requests with one code: one gets tokens, and the others end them.
func TestConcurrentExchange(t *testing.T) {
	ctx := tests.Committed(t)
	userID, orgID := tests.CommittedOrg(t, ctx)

	// Several rounds: in the first, the connections are still being opened.
	for range 10 {
		in := connect(t, ctx, orgID, userID, testClient)
		got := make([]accounts.Tokens, 10)
		errs := make([]error, len(got))
		var running sync.WaitGroup
		for i := range got {
			running.Go(func() { got[i], errs[i] = in.exchange(ctx) })
		}
		running.Wait()

		won := 0
		for i, err := range errs {
			if err != nil {
				wantInvalidGrant(t, err)

				continue
			}
			won++
			wantToken(t, ctx, in.svc, got[i].Access, accounts.ErrInvalidToken)
		}
		if won != 1 {
			t.Fatalf("%d exchanges succeeded, want 1", won)
		}
	}
}

// Two windows of one app refresh at once: neither is signed out.
func TestConcurrentRefresh(t *testing.T) {
	ctx := tests.Committed(t)
	userID, orgID := tests.CommittedOrg(t, ctx)
	in := connect(t, ctx, orgID, userID, testClient)
	tokens := in.tokens(t, ctx)

	errs := make([]error, 10)
	var running sync.WaitGroup
	for i := range errs {
		running.Go(func() {
			next, err := in.svc.RefreshTokens(ctx, tokens.Refresh, testClient)
			if err == nil {
				_, _, err = in.svc.AuthenticateToken(ctx, next.Access)
			}
			errs[i] = err
		})
	}
	running.Wait()

	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
}

func TestConcurrentConnectMakesOneRow(t *testing.T) {
	ctx := tests.Committed(t)
	userID, orgID := tests.CommittedOrg(t, ctx)
	svc := tests.Accounts(t)

	errs := make([]error, 10)
	var running sync.WaitGroup
	for i := range errs {
		running.Go(func() {
			_, errs[i] = svc.ConnectApp(ctx, orgID, userID, accounts.AppSignIn{
				ClientID: testClient, Name: "Claude", RedirectURI: testRedirect,
				CodeChallenge: base64.RawURLEncoding.EncodeToString(make([]byte, 32)),
			})
		})
	}
	running.Wait()

	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
	keys, err := svc.Keys(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) != 1 {
		t.Fatalf("rows = %d, want 1", len(keys))
	}
}

// Whichever comes first, someone who was removed keeps no working key or app.
func TestConcurrentAccessAndRemoval(t *testing.T) {
	ctx := tests.Committed(t)
	ownerID, orgID := tests.CommittedOrg(t, ctx)
	svc := tests.Accounts(t)

	for name, add := range map[string]func(userID int64) error{
		"key": func(userID int64) error {
			_, _, err := svc.CreateKey(ctx, orgID, userID, "late", nil)

			return err
		},
		"app": func(userID int64) error {
			_, err := svc.ConnectApp(ctx, orgID, userID, accounts.AppSignIn{
				ClientID: testClient, Name: "late", RedirectURI: testRedirect,
				CodeChallenge: base64.RawURLEncoding.EncodeToString(make([]byte, 32)),
			})

			return err
		},
	} {
		for range 20 {
			user, err := factories.User.Create(ctx)
			if err != nil {
				t.Fatal(err)
			}
			addMember(t, ctx, orgID, user.ID, accounts.RoleAdmin, time.Now())

			var addErr, removeErr error
			var running sync.WaitGroup
			running.Go(func() { addErr = add(user.ID) })
			running.Go(func() {
				removeErr = svc.RemoveMember(ctx, orgID, accounts.Actor{UserID: ownerID, Role: accounts.RoleOwner}, user.ID)
			})
			running.Wait()

			if removeErr != nil {
				t.Fatal(removeErr)
			}
			if addErr != nil && !errors.Is(addErr, accounts.ErrNotMember) {
				t.Fatalf("%s: %v", name, addErr)
			}
		}
	}
	keys, err := svc.Keys(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range keys {
		if key.RevokedAt == nil {
			t.Errorf("%s %d still works after its owner was removed", key.Kind, key.ID)
		}
	}
}

// Both touch the same key and org, and must not wait for each other forever.
func TestConcurrentRevokeAndRemoval(t *testing.T) {
	ctx := tests.Committed(t)
	ownerID, orgID := tests.CommittedOrg(t, ctx)
	svc := tests.Accounts(t)
	for range 5 {
		user, err := factories.User.Create(ctx)
		if err != nil {
			t.Fatal(err)
		}
		addMember(t, ctx, orgID, user.ID, accounts.RoleAdmin, time.Now())
		var running sync.WaitGroup
		for range 6 {
			_, id, err := svc.CreateKey(ctx, orgID, user.ID, "ci", nil)
			if err != nil {
				t.Fatal(err)
			}
			running.Go(func() {
				if err := svc.RevokeKey(ctx, orgID, ownerID, id); err != nil {
					t.Error(err)
				}
			})
		}
		running.Go(func() {
			if err := svc.RemoveMember(ctx, orgID, accounts.Actor{UserID: ownerID, Role: accounts.RoleOwner}, user.ID); err != nil {
				t.Error(err)
			}
		})
		running.Wait()
	}
}
