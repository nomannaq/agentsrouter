package accounts_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/internal/accounts"
	"app/internal/catalog"
	"app/tests"
)

func TestKeyRulesCheck(t *testing.T) {
	search := catalog.Tool{Category: catalog.CategorySearch}
	scrape := catalog.Tool{Category: catalog.CategoryScraping, Exit: true}
	chosen := []catalog.Category{catalog.CategoryScraping}
	for _, tc := range []struct {
		name        string
		only        []catalog.Category
		keepsDataIn bool
		tool        catalog.Tool
		want        error
	}{
		{"every tool", nil, false, search, nil},
		{"every tool, an exit", nil, false, scrape, nil},
		{"every tool, private data", nil, true, search, nil},
		{"every tool, private data, an exit", nil, true, scrape, accounts.ErrSendingOutNotAllowed},
		{"another category", chosen, false, search, accounts.ErrCategoryNotAllowed},
		{"its category, an exit", chosen, false, scrape, nil},
		{"another category, private data", chosen, true, search, accounts.ErrCategoryNotAllowed},
		{"its category, private data, an exit", chosen, true, scrape, accounts.ErrSendingOutNotAllowed},
		{"no category", []catalog.Category{}, false, search, accounts.ErrCategoryNotAllowed},
	} {
		if err := (accounts.KeyRules{Only: tc.only, KeepsDataIn: tc.keepsDataIn}).Check(tc.tool); !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, err, tc.want)
		}
	}
}

func (f linkedFixture) wantRules(t *testing.T, key int64, only []catalog.Category, keepsDataIn bool) {
	t.Helper()
	rules, err := f.svc.KeyRules(f.client.Context(), f.org, key)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(rules.Only, only) || (rules.Only == nil) != (only == nil) || rules.KeepsDataIn != keepsDataIn || rules.Kind != accounts.KindKey {
		t.Errorf("rules %+v, want only %v and keeps data in %v", rules, only, keepsDataIn)
	}
}

func TestLimitKey(t *testing.T) {
	f := link(t, tokens("first", time.Hour))
	ctx, user := f.client.Context(), f.actor.UserID
	plain := createKey(t, ctx, f.svc, f.org, user)
	f.wantRules(t, plain, nil, false)

	if err := f.svc.LimitKey(ctx, f.org, user, plain, []catalog.Category{catalog.CategorySearch, catalog.CategoryCode, catalog.CategorySearch}); err != nil {
		t.Fatal(err)
	}
	want := []catalog.Category{catalog.CategoryCode, catalog.CategorySearch}
	f.wantRules(t, plain, want, false)
	keys, err := f.svc.Keys(ctx, f.org)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range keys {
		if limited := key.ID == plain; limited != (key.Only != nil) || limited && !slices.Equal(key.Only, want) {
			t.Errorf("key %d is listed with %v", key.ID, key.Only)
		}
	}

	// An empty or unknown choice changes nothing: it must never mean every tool.
	for _, only := range [][]catalog.Category{{}, {"everything"}, {catalog.CategorySearch, ""}} {
		if err := f.svc.LimitKey(ctx, f.org, user, plain, only); !errors.Is(err, accounts.ErrInvalidCategories) {
			t.Errorf("%v: %v, want ErrInvalidCategories", only, err)
		}
		if _, _, err := f.svc.CreateKey(ctx, f.org, user, "bad", nil, accounts.OnlyTools(only)); !errors.Is(err, accounts.ErrInvalidCategories) {
			t.Errorf("create with %v: %v, want ErrInvalidCategories", only, err)
		}
	}
	f.wantRules(t, plain, want, false)

	other, otherOrg := tests.VerifiedUser(t, f.client)
	theirs := createKey(t, ctx, f.svc, otherOrg, other.ID)
	revoked := createKey(t, ctx, f.svc, f.org, user)
	if err := f.svc.RevokeKey(ctx, f.org, user, revoked); err != nil {
		t.Fatal(err)
	}
	for _, key := range []int64{theirs, revoked, 0} {
		if err := f.svc.LimitKey(ctx, f.org, user, key, want); !errors.Is(err, accounts.ErrKeyNotFound) {
			t.Errorf("limited key %d: %v", key, err)
		}
	}
	if _, err := f.svc.KeyRules(ctx, f.org, theirs); !errors.Is(err, accounts.ErrKeyNotFound) {
		t.Errorf("read the rules of another workspace's key: %v", err)
	}

	if err := f.svc.LimitKey(ctx, f.org, user, plain, nil); err != nil {
		t.Fatal(err)
	}
	f.wantRules(t, plain, nil, false)
	events, err := f.svc.AuditEvents(ctx, f.org)
	if err != nil || events[0].Action != accounts.AuditKeyToolsChanged || *events[0].TargetLabel != "agent" {
		t.Errorf("newest event %+v, error %v", events[0], err)
	}

	_, limited, err := f.svc.CreateKey(ctx, f.org, user, "limited", nil, accounts.OnlyTools([]catalog.Category{catalog.CategoryPeople}))
	if err != nil {
		t.Fatal(err)
	}
	f.wantRules(t, limited, []catalog.Category{catalog.CategoryPeople}, false)
}

func TestAKeyThatReadsAnAccountKeepsItsDataIn(t *testing.T) {
	f := link(t, tokens("first", time.Hour))
	ctx, user := f.client.Context(), f.actor.UserID
	plain := createKey(t, ctx, f.svc, f.org, user)
	allow := func(account int64, keys, sendOut []int64) {
		t.Helper()
		if err := f.svc.AllowKeys(ctx, f.org, f.actor, account, keys, sendOut); err != nil {
			t.Fatal(err)
		}
	}
	allowed := func() (n int) {
		t.Helper()
		events, err := f.svc.AuditEvents(ctx, f.org)
		if err != nil {
			t.Fatal(err)
		}
		for _, event := range events {
			if event.Action == accounts.AuditSendingOutAllowed {
				n++
			}
		}
		return n
	}
	f.wantRules(t, f.key, nil, true)
	f.wantRules(t, plain, nil, false)

	// Sending out is only for keys that may read the account.
	allow(f.accountID, []int64{f.key}, []int64{f.key, plain})
	f.wantRules(t, f.key, nil, false)
	linked, err := f.svc.LinkedAccounts(ctx, f.org)
	if err != nil || !slices.Equal(linked[0].KeyIDs, []int64{f.key}) || !slices.Equal(linked[0].SendOutKeyIDs, []int64{f.key}) {
		t.Errorf("listed %+v, error %v", linked, err)
	}
	allow(f.accountID, []int64{f.key}, []int64{f.key}) // Saving it again isn't a new event.
	if n := allowed(); n != 1 {
		t.Errorf("%d events, want 1", n)
	}

	// Every account on the key must allow it.
	if err := f.svc.LinkAccount(ctx, f.org, f.actor, "notion", "work", tokens("second", time.Hour)); err != nil {
		t.Fatal(err)
	}
	f.wantRules(t, f.key, nil, false) // The new account isn't on the key yet.
	tests.InOrg(t, ctx, f.org)
	second, err := db.SelectOne[int64](ctx, "select id from linked_accounts where org_id = ? and provider_id = 'notion'", f.org)
	if err != nil {
		t.Fatal(err)
	}
	allow(second, []int64{f.key}, nil)
	f.wantRules(t, f.key, nil, true)
	allow(second, nil, nil)
	f.wantRules(t, f.key, nil, false)

	// Taking the account away and giving it back doesn't bring the permission back.
	allow(f.accountID, nil, []int64{f.key})
	f.wantRules(t, f.key, nil, false)
	allow(f.accountID, []int64{f.key}, nil)
	f.wantRules(t, f.key, nil, true)

	// Signing in to the same account again keeps it, and another account doesn't.
	allow(f.accountID, []int64{f.key}, []int64{f.key})
	linkAs(t, ctx, f.svc, f.org, f.actor, "octocat", tokens("again", time.Hour))
	f.wantRules(t, f.key, nil, false)
	linkAs(t, ctx, f.svc, f.org, f.actor, "hubot", tokens("other", time.Hour))
	allow(f.accountID, []int64{f.key}, nil)
	f.wantRules(t, f.key, nil, true)
}

// Otherwise a limit would last only until the app's next sign-in.
func TestSigningInAgainKeepsAnAppsLimits(t *testing.T) {
	ctx, in := newSignIn(t)
	apps := func() []accounts.Key {
		t.Helper()
		keys, err := in.svc.Keys(ctx, in.org)
		if err != nil || len(keys) != 1 {
			t.Fatalf("%d keys, error %v, want 1 app", len(keys), err)
		}
		return keys
	}
	only := []catalog.Category{catalog.CategorySearch}
	if err := in.svc.LimitKey(ctx, in.org, in.user, apps()[0].ID, only); err != nil {
		t.Fatal(err)
	}
	connect(t, ctx, in.org, in.user, testClient)
	if app := apps()[0]; !slices.Equal(app.Only, only) {
		t.Errorf("the app may use %v, want %v", app.Only, only)
	}
}

func TestAConnectedAppCantHaveAddresses(t *testing.T) {
	ctx, in := newSignIn(t)
	keys, err := in.svc.Keys(ctx, in.org)
	if err != nil || len(keys) != 1 {
		t.Fatalf("%d keys, error %v, want 1 app", len(keys), err)
	}
	if err := in.svc.LimitKeyAddresses(ctx, in.org, in.user, keys[0].ID, []string{"203.0.113.7"}); !errors.Is(err, accounts.ErrKeyNotFound) {
		t.Errorf("%v, want ErrKeyNotFound", err)
	}
	err = accounts.InOrg(ctx, in.org, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "update api_keys set allowed_addresses = '{203.0.113.7}' where id = ?", keys[0].ID)
		return err
	})
	if queryErr, ok := errors.AsType[*db.QueryError](err); !ok || queryErr.Code != "23514" {
		t.Errorf("%v, want a check violation", err)
	}
}

// The api_keys check has to take as many as the code does.
func TestTheLongestAddressList(t *testing.T) {
	f := link(t, tokens("first", time.Hour))
	list := make([]string, accounts.MaxAddresses)
	for i := range list {
		list[i] = fmt.Sprintf("203.0.113.%d", i)
	}
	ctx := f.client.Context()
	if err := f.svc.LimitKeyAddresses(ctx, f.org, f.actor.UserID, f.key, list); err != nil {
		t.Fatal(err)
	}
	for _, set := range []string{"allowed_addresses = '{}'", "allowed_addresses = allowed_addresses || '{203.0.113.99}'"} {
		err := accounts.InOrg(ctx, f.org, func(ctx context.Context) error {
			_, err := db.Exec(ctx, "update api_keys set "+set+" where id = ?", f.key)
			return err
		})
		if queryErr, ok := errors.AsType[*db.QueryError](err); !ok || queryErr.Code != "23514" {
			t.Errorf("%s: %v, want a check violation", set, err)
		}
	}
}

func TestAnExpiredAccountStillKeepsDataIn(t *testing.T) {
	f := link(t, tokens("first", time.Minute))
	f.uses(t, f.org, f.key, func(context.Context, string, []byte) (accounts.AccountTokens, error) {
		return accounts.AccountTokens{}, accounts.ErrAccessRefused
	}, "", accounts.ErrLinkedAccountExpired)
	f.wantRules(t, f.key, nil, true)
}
