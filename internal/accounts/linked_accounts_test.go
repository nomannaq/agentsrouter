package accounts_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/internal/accounts"
	"app/internal/catalog"
	"app/tests"
)

const github = "github"

// linkedFixture is a person with a linked account that one key may use.
type linkedFixture struct {
	svc       *accounts.Service
	client    *laraveltest.Client
	actor     accounts.Actor
	org, key  int64
	accountID int64
}

func tokens(name string, expiresIn time.Duration) accounts.AccountTokens {
	return accounts.AccountTokens{Access: []byte(name + "-access"), Refresh: []byte(name + "-refresh"), ExpiresIn: expiresIn}
}

func link(t *testing.T, given accounts.AccountTokens) linkedFixture {
	t.Helper()
	client := tests.New(t)
	user, org := tests.VerifiedUser(t, client)
	f := linkedFixture{svc: tests.Accounts(t), client: client, org: org, actor: accounts.Actor{UserID: user.ID, Role: accounts.RoleOwner}}
	f.key = createKey(t, client.Context(), f.svc, org, user.ID)
	f.accountID = linkAs(t, client.Context(), f.svc, org, f.actor, "octocat", given)
	if err := f.svc.AllowKeys(client.Context(), org, f.actor, f.accountID, []int64{f.key}, nil); err != nil {
		t.Fatal(err)
	}
	return f
}

func createKey(t *testing.T, ctx context.Context, svc *accounts.Service, org, user int64) int64 {
	t.Helper()
	_, id, err := svc.CreateKey(ctx, org, user, "agent", nil)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func linkAs(t *testing.T, ctx context.Context, svc *accounts.Service, org int64, actor accounts.Actor, label string, given accounts.AccountTokens) int64 {
	t.Helper()
	if err := svc.LinkAccount(ctx, org, actor, github, label, given); err != nil {
		t.Fatal(err)
	}
	linked, err := svc.LinkedAccounts(ctx, org)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(linked, func(a accounts.LinkedAccount) bool { return a.UserID == actor.UserID })
	if i < 0 {
		t.Fatal("the linked account isn't listed")
	}
	return linked[i].ID
}

func noRefresh(t *testing.T) accounts.RefreshAccess {
	return func(context.Context, string, []byte) (accounts.AccountTokens, error) {
		t.Error("refreshed a token that was still good")
		return accounts.AccountTokens{}, errors.New("not expected")
	}
}

// uses asks for the account as a call with key would, and wants this token or error.
func (f linkedFixture) uses(t *testing.T, org, key int64, refresh accounts.RefreshAccess, token string, want error) accounts.ProviderCredential {
	t.Helper()
	cred, err := f.svc.LinkedAccountForCall(f.client.Context(), org, key, github, refresh)
	if !errors.Is(err, want) || string(cred.Secret) != token {
		t.Errorf("key %d got the wrong token or error %v, want %q and %v", key, err, token, want)
	}
	return cred
}

func TestOnlyChosenKeysOfTheSamePersonUseALinkedAccount(t *testing.T) {
	f := link(t, tokens("first", time.Hour))
	ctx := f.client.Context()
	f.uses(t, f.org, f.key, noRefresh(t), "first-access", nil)

	notChosen := createKey(t, ctx, f.svc, f.org, f.actor.UserID)
	f.uses(t, f.org, notChosen, noRefresh(t), "", accounts.ErrLinkedAccountNotFound)

	colleague := newMember(t, f.client, f.org, accounts.RoleAdmin)
	theirs := createKey(t, ctx, f.svc, f.org, colleague)
	if err := f.svc.AllowKeys(ctx, f.org, f.actor, f.accountID, []int64{f.key, theirs}, nil); !errors.Is(err, accounts.ErrKeyNotFound) {
		t.Errorf("allowing a colleague's key: %v, want ErrKeyNotFound", err)
	}
	f.uses(t, f.org, f.key, noRefresh(t), "first-access", nil) // The refused change changed nothing.
	if err := f.svc.AllowKeys(ctx, f.org, accounts.Actor{UserID: colleague, Role: accounts.RoleAdmin}, f.accountID, nil, nil); !errors.Is(err, accounts.ErrLinkedAccountNotFound) {
		t.Errorf("a colleague changed the keys: %v, want ErrLinkedAccountNotFound", err)
	}

	// Even a row that shouldn't exist gives a colleague's key nothing.
	tests.InOrg(t, ctx, f.org)
	if _, err := db.Exec(ctx, "insert into linked_account_keys (org_id, linked_account_id, api_key_id) values (?, ?, ?)", f.org, f.accountID, theirs); err != nil {
		t.Fatal(err)
	}
	f.uses(t, f.org, theirs, noRefresh(t), "", accounts.ErrLinkedAccountNotFound)

	ids, err := f.svc.LinkedProviders(ctx, f.org, f.key)
	if err != nil || !slices.Equal(ids, []string{github}) {
		t.Errorf("the key's providers = %v, %v", ids, err)
	}
	for _, key := range []int64{notChosen, theirs} {
		if ids, err := f.svc.LinkedProviders(ctx, f.org, key); err != nil || len(ids) != 0 {
			t.Errorf("key %d has %v, %v, want nothing", key, ids, err)
		}
	}
}

func TestOnePersonInTwoWorkspacesHasTwoAccounts(t *testing.T) {
	f := link(t, tokens("first", time.Hour))
	ctx := f.client.Context()
	second, err := f.svc.CreateOrg(ctx, f.actor.UserID, "Second")
	if err != nil {
		t.Fatal(err)
	}
	key := createKey(t, ctx, f.svc, second, f.actor.UserID)
	f.uses(t, second, key, noRefresh(t), "", accounts.ErrLinkedAccountNotFound)
	f.uses(t, second, f.key, noRefresh(t), "", accounts.ErrLinkedAccountNotFound)

	other := linkAs(t, ctx, f.svc, second, f.actor, "octocat", tokens("second", time.Hour))
	if err := f.svc.AllowKeys(ctx, second, f.actor, other, []int64{key}, nil); err != nil {
		t.Fatal(err)
	}
	cancelled := ""
	err = f.svc.UnlinkAccount(ctx, f.org, f.actor, f.accountID, func(_ context.Context, _ string, access []byte) error {
		cancelled = string(access)
		return errors.New("the app is down") // It is gone here all the same.
	})
	if err != nil || cancelled != "first-access" {
		t.Errorf("unlink: %v, cancelled %q", err, cancelled)
	}
	f.uses(t, f.org, f.key, noRefresh(t), "", accounts.ErrLinkedAccountNotFound)
	f.uses(t, second, key, noRefresh(t), "second-access", nil)
}

func TestLinkingAgain(t *testing.T) {
	f := link(t, tokens("first", time.Hour))
	ctx := f.client.Context()
	linkAs(t, ctx, f.svc, f.org, f.actor, "octocat", tokens("again", time.Hour))
	if cred := f.uses(t, f.org, f.key, noRefresh(t), "again-access", nil); cred.CredentialRevision != 2 {
		t.Errorf("revision = %d, want 2", cred.CredentialRevision)
	}
	// Another account at the app is another decision about what may use it.
	linkAs(t, ctx, f.svc, f.org, f.actor, "octocat-at-work", tokens("work", time.Hour))
	f.uses(t, f.org, f.key, noRefresh(t), "", accounts.ErrLinkedAccountNotFound)

	member := newMember(t, f.client, f.org, accounts.RoleMember)
	err := f.svc.LinkAccount(ctx, f.org, accounts.Actor{UserID: member, Role: accounts.RoleMember}, github, "m", tokens("m", 0))
	if !errors.Is(err, accounts.ErrRoleTooHigh) {
		t.Errorf("a member linked an account: %v", err)
	}
	_, outsideOrg := tests.VerifiedUser(t, f.client)
	if err := f.svc.LinkAccount(ctx, outsideOrg, f.actor, github, "m", tokens("m", 0)); !errors.Is(err, accounts.ErrNotMember) {
		t.Errorf("someone linked an account in a workspace they aren't in: %v", err)
	}
}

func TestLeavingDeletesLinkedAccounts(t *testing.T) {
	f := link(t, tokens("first", time.Hour))
	ctx := f.client.Context()
	colleague := accounts.Actor{UserID: newMember(t, f.client, f.org, accounts.RoleAdmin), Role: accounts.RoleAdmin}
	linkAs(t, ctx, f.svc, f.org, colleague, "hubot", tokens("theirs", time.Hour))
	if err := f.svc.RemoveMember(ctx, f.org, f.actor, colleague.UserID); err != nil {
		t.Fatal(err)
	}
	linked, err := f.svc.LinkedAccounts(ctx, f.org)
	if err != nil || len(linked) != 1 || linked[0].Label != "octocat" || !slices.Equal(linked[0].KeyIDs, []int64{f.key}) {
		t.Errorf("accounts left: %+v, %v", linked, err)
	}
}

func TestWhoMayUnlinkAndWhatIsRecorded(t *testing.T) {
	f := link(t, tokens("first", time.Hour))
	ctx := f.client.Context()
	cancel := func(context.Context, string, []byte) error { return nil }
	member := accounts.Actor{UserID: newMember(t, f.client, f.org, accounts.RoleMember), Role: accounts.RoleMember}
	if err := f.svc.UnlinkAccount(ctx, f.org, member, f.accountID, cancel); !errors.Is(err, accounts.ErrLinkedAccountNotFound) {
		t.Errorf("a member unlinked someone's account: %v", err)
	}
	admin := accounts.Actor{UserID: newMember(t, f.client, f.org, accounts.RoleAdmin), Role: accounts.RoleAdmin}
	if err := f.svc.UnlinkAccount(ctx, f.org, admin, f.accountID, cancel); err != nil {
		t.Fatal(err)
	}

	events := auditEvents(t, ctx, f.org)
	linked := findEvent(t, events, accounts.AuditAccountLinked)
	wantLabel(t, linked.TargetLabel, github)
	if linked.OwnerName != nil {
		t.Errorf("linking your own account names an owner: %q", *linked.OwnerName)
	}
	unlinked := findEvent(t, events, accounts.AuditAccountUnlinked)
	if unlinked.OwnerName == nil || unlinked.ActorID == nil || *unlinked.ActorID != admin.UserID {
		t.Errorf("an admin's change is recorded as %+v", unlinked)
	}
}

func TestLinkedAccountTokensAreSealedForOnePerson(t *testing.T) {
	f := link(t, tokens("first", time.Hour))
	ctx := f.client.Context()
	colleague := accounts.Actor{UserID: newMember(t, f.client, f.org, accounts.RoleAdmin), Role: accounts.RoleAdmin}
	linkAs(t, ctx, f.svc, f.org, colleague, "hubot", tokens("theirs", time.Hour))
	tests.InOrg(t, ctx, f.org)
	raw, err := db.SelectOne[[]byte](ctx, "select ciphertext from linked_accounts where id = ?", f.accountID)
	if err != nil || strings.Contains(string(raw), "first") {
		t.Fatalf("the tokens are readable in the database, %v", err)
	}
	if _, err := db.Exec(ctx, `
		update linked_accounts set kid = other.kid, ciphertext = other.ciphertext
		from linked_accounts other where linked_accounts.id = ? and other.user_id = ?`, f.accountID, colleague.UserID); err != nil {
		t.Fatal(err)
	}
	f.uses(t, f.org, f.key, noRefresh(t), "", accounts.ErrSealedKey)
}

func TestRefresh(t *testing.T) {
	down := errors.New("the app is down")
	for name, tc := range map[string]struct {
		given     accounts.AccountTokens
		answer    accounts.AccountTokens
		err       error
		token     string
		want      error
		state     accounts.LinkedAccountState
		refreshes int
	}{
		"not due":                      {given: tokens("old", time.Hour), token: "old-access", state: accounts.LinkedAccountActive},
		"never ends":                   {given: tokens("old", 0), token: "old-access", state: accounts.LinkedAccountActive},
		"due soon":                     {given: tokens("old", time.Minute), answer: tokens("new", time.Hour), token: "new-access", state: accounts.LinkedAccountActive, refreshes: 1},
		"due soon, app down":           {given: tokens("old", time.Minute), err: down, token: "old-access", state: accounts.LinkedAccountActive, refreshes: 1},
		"ended":                        {given: tokens("old", time.Nanosecond), answer: tokens("new", time.Second), token: "new-access", state: accounts.LinkedAccountActive, refreshes: 1},
		"ended, app down":              {given: tokens("old", time.Nanosecond), err: down, want: accounts.ErrRefreshFailed, state: accounts.LinkedAccountActive, refreshes: 1},
		"refused":                      {given: tokens("old", time.Minute), err: accounts.ErrAccessRefused, want: accounts.ErrLinkedAccountExpired, state: accounts.LinkedAccountExpired, refreshes: 1},
		"ended, no refresh token":      {given: accounts.AccountTokens{Access: []byte("old"), ExpiresIn: time.Nanosecond}, want: accounts.ErrLinkedAccountExpired, state: accounts.LinkedAccountExpired},
		"due soon, no refresh token":   {given: accounts.AccountTokens{Access: []byte("old"), ExpiresIn: time.Minute}, token: "old", state: accounts.LinkedAccountActive},
		"answer without a new refresh": {given: tokens("old", time.Minute), answer: accounts.AccountTokens{Access: []byte("new")}, token: "new", state: accounts.LinkedAccountActive, refreshes: 1},
	} {
		t.Run(name, func(t *testing.T) {
			f := link(t, tc.given)
			refreshes := 0
			f.uses(t, f.org, f.key, func(_ context.Context, provider string, refresh []byte) (accounts.AccountTokens, error) {
				refreshes++
				if provider != github || string(refresh) != "old-refresh" {
					t.Errorf("refreshed %s with %q", provider, refresh)
				}
				return tc.answer, tc.err
			}, tc.token, tc.want)
			linked, err := f.svc.LinkedAccounts(f.client.Context(), f.org)
			if err != nil || linked[0].State != tc.state || refreshes != tc.refreshes {
				t.Errorf("state %s, %d refreshes, %v, want %s and %d", linked[0].State, refreshes, err, tc.state, tc.refreshes)
			}
			if tc.want == nil {
				return
			}
			// Signing in again, or the app coming back, makes it work.
			linkAs(t, f.client.Context(), f.svc, f.org, f.actor, "octocat", tokens("again", time.Hour))
			f.uses(t, f.org, f.key, noRefresh(t), "again-access", nil)
		})
	}
}

func TestARefreshFinishesWhenTheCallerHangsUp(t *testing.T) {
	f := link(t, tokens("old", time.Minute))
	ctx, hangUp := context.WithCancel(f.client.Context())
	_, err := f.svc.LinkedAccountForCall(ctx, f.org, f.key, github, func(ctx context.Context, _ string, _ []byte) (accounts.AccountTokens, error) {
		hangUp()
		return tokens("new", time.Hour), ctx.Err()
	})
	if err != nil {
		t.Error(err)
	}
	f.uses(t, f.org, f.key, noRefresh(t), "new-access", nil)
}

func TestARejectedTokenIsRefreshedNextTime(t *testing.T) {
	f := link(t, tokens("old", 0))
	ctx := f.client.Context()
	report := func(revision int64, status catalog.KeyStatus) {
		t.Helper()
		if err := f.svc.RecordLinkedAccountUse(ctx, f.org, f.accountID, revision, status); err != nil {
			t.Fatal(err)
		}
	}
	report(1, catalog.KeyValid)
	report(1, catalog.KeyUnknown)
	f.uses(t, f.org, f.key, noRefresh(t), "old-access", nil)
	report(1, catalog.KeyRejected)
	f.uses(t, f.org, f.key, func(context.Context, string, []byte) (accounts.AccountTokens, error) {
		return tokens("new", time.Hour), nil
	}, "new-access", nil)
	report(1, catalog.KeyRejected) // A slow call with the old token says nothing about the new one.
	f.uses(t, f.org, f.key, noRefresh(t), "new-access", nil)

	linked, err := f.svc.LinkedAccounts(ctx, f.org)
	if err != nil || linked[0].LastUsedAt == nil {
		t.Errorf("last use not recorded: %v", err)
	}
}

func TestManyCallsRefreshOnce(t *testing.T) {
	ctx := tests.Committed(t)
	user, org := tests.CommittedOrg(t, ctx)
	svc := tests.Accounts(t)
	actor := accounts.Actor{UserID: user, Role: accounts.RoleOwner}
	key := createKey(t, ctx, svc, org, user)
	id := linkAs(t, ctx, svc, org, actor, "octocat", tokens("old", time.Minute))
	if err := svc.AllowKeys(ctx, org, actor, id, []int64{key}, nil); err != nil {
		t.Fatal(err)
	}

	var refreshes atomic.Int64
	refresh := func(context.Context, string, []byte) (accounts.AccountTokens, error) {
		refreshes.Add(1)
		time.Sleep(300 * time.Millisecond)
		return tokens("new", time.Hour), nil
	}
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			cred, err := svc.LinkedAccountForCall(ctx, org, key, github, refresh)
			if err != nil || string(cred.Secret) != "new-access" || cred.CredentialRevision != 2 {
				t.Errorf("revision %d, %v", cred.CredentialRevision, err)
			}
		})
	}
	wg.Wait()
	if n := refreshes.Load(); n != 1 {
		t.Errorf("refreshed %d times, want once", n)
	}
}

func TestWaitingForARefreshEndsWithTheCall(t *testing.T) {
	ctx := tests.Committed(t)
	user, org := tests.CommittedOrg(t, ctx)
	svc := tests.Accounts(t)
	actor := accounts.Actor{UserID: user, Role: accounts.RoleOwner}
	key := createKey(t, ctx, svc, org, user)
	id := linkAs(t, ctx, svc, org, actor, "octocat", tokens("old", time.Minute))
	if err := svc.AllowKeys(ctx, org, actor, id, []int64{key}, nil); err != nil {
		t.Fatal(err)
	}
	// The one who refreshes is slow, and the account is unlinked before the app answers.
	_, err := svc.LinkedAccountForCall(ctx, org, key, github, func(context.Context, string, []byte) (accounts.AccountTokens, error) {
		waiting, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
		defer cancel()
		if _, err := svc.LinkedAccountForCall(waiting, org, key, github, noRefresh(t)); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("the waiting call: %v, want its deadline", err)
		}
		return tokens("new", time.Hour), svc.UnlinkAccount(ctx, org, actor, id, func(context.Context, string, []byte) error { return nil })
	})
	if !errors.Is(err, accounts.ErrLinkedAccountNotFound) {
		t.Errorf("a call after unlinking: %v, want ErrLinkedAccountNotFound", err)
	}
}

func TestLinkedAccountStateCheckMatchesGo(t *testing.T) {
	ctx := tests.New(t).Context()
	def, err := db.SelectOne[string](ctx, "select pg_get_constraintdef(oid) from pg_constraint where conname = 'linked_accounts_state_check'")
	if err != nil {
		t.Fatal(err)
	}
	if got := quoted(def); len(got) != 2 || !got[string(accounts.LinkedAccountActive)] || !got[string(accounts.LinkedAccountExpired)] {
		t.Errorf("check %s doesn't match the states in Go", def)
	}
}

func newMember(t *testing.T, client *laraveltest.Client, org int64, role accounts.Role) int64 {
	t.Helper()
	user := client.Create(factories.User)
	addMember(t, client.Context(), org, user.ID, role, time.Now())
	return user.ID
}

// The page saves what it was shown, so a revoked key there would fail every save.
func TestARevokedKeyLeavesALinkedAccount(t *testing.T) {
	f := link(t, tokens("one", 0))
	ctx := f.client.Context()
	other := createKey(t, ctx, f.svc, f.org, f.actor.UserID)
	if err := f.svc.AllowKeys(ctx, f.org, f.actor, f.accountID, []int64{f.key, other}, nil); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.RevokeKey(ctx, f.org, f.actor.UserID, f.key); err != nil {
		t.Fatal(err)
	}
	linked, err := f.svc.LinkedAccounts(ctx, f.org)
	if err != nil {
		t.Fatal(err)
	}
	if got := linked[0].KeyIDs; !slices.Equal(got, []int64{other}) {
		t.Errorf("keys %v, want only %d", got, other)
	}
	if err := f.svc.AllowKeys(ctx, f.org, f.actor, f.accountID, linked[0].KeyIDs, nil); err != nil {
		t.Errorf("save what was shown: %v", err)
	}
}
