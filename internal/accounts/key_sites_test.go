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
)

func TestCheckSites(t *testing.T) {
	params := []catalog.Param{
		{Name: "url", Type: catalog.ParamString, Address: catalog.AddressPage, MaxLength: new(100)},
		{Name: "email", Type: catalog.ParamString, Address: catalog.AddressEmail, MaxLength: new(100)},
	}
	exit, search := catalog.Tool{Exit: true, Params: params}, catalog.Tool{Params: params}
	list := []string{"example.com", "xn--bcher-kva.example", "amazonaws.com"}
	for _, tc := range []struct {
		name  string
		sites []string
		tool  catalog.Tool
		args  string
		want  *catalog.SiteError
	}{
		{"no list", nil, exit, `{"url":"nonsense"}`, nil},
		{"on the list", list, exit, `{"url":"https://example.com/a"}`, nil},
		{"under it", list, exit, `{"url":"https://docs.example.com/a"}`, nil},
		{"another alphabet", list, exit, `{"url":"https://XN--bcher-kva.example"}`, nil},
		{"above it", list, exit, `{"url":"https://com.example"}`, &catalog.SiteError{Site: "com.example"}},
		{"ends the same", list, exit, `{"url":"https://notexample.com"}`, &catalog.SiteError{Site: "notexample.com"}},
		{"starts the same", list, exit, `{"url":"https://example.com.evil.com"}`, &catalog.SiteError{Site: "example.com.evil.com"}},
		{"a shared name", list, exit, `{"url":"https://evil.s3.amazonaws.com"}`, &catalog.SiteError{Site: "evil.s3.amazonaws.com"}},
		{"one of two", list, exit, `{"url":"https://example.com","email":"a@evil.com"}`, &catalog.SiteError{Site: "evil.com"}},
		{"unclear", list, exit, `{"url":"https://example.com@evil.com"}`, &catalog.SiteError{Input: "url"}},
		{"none", list, exit, `{}`, &catalog.SiteError{}},
		{"an empty list", []string{}, exit, `{"url":"https://example.com"}`, &catalog.SiteError{Site: "example.com"}},
		{"a tool that sends nothing out", list, search, `{"url":"https://evil.com"}`, nil},
	} {
		args, err := tc.tool.ParseArgs([]byte(tc.args))
		if err != nil {
			t.Fatal(err)
		}
		err = accounts.KeyRules{Sites: tc.sites}.CheckSites(tc.tool, args)
		refused, ok := errors.AsType[*catalog.SiteError](err)
		if ok != (tc.want != nil) || ok && *refused != *tc.want || !ok && err != nil {
			t.Errorf("%s: %#v, want %#v", tc.name, err, tc.want)
		}
	}
}

func TestLimitKeySites(t *testing.T) {
	f := link(t, tokens("first", time.Hour))
	ctx, user := f.client.Context(), f.actor.UserID
	key := createKey(t, ctx, f.svc, f.org, user)
	want := func(sites []string) {
		t.Helper()
		rules, err := f.svc.KeyRules(ctx, f.org, key)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(rules.Sites, sites) || (rules.Sites == nil) != (sites == nil) {
			t.Errorf("rules have %v, want %v", rules.Sites, sites)
		}
		keys, err := f.svc.Keys(ctx, f.org)
		if err != nil {
			t.Fatal(err)
		}
		for _, listed := range keys {
			if listed.ID == key && !slices.Equal(listed.Sites, sites) || listed.ID != key && listed.Sites != nil {
				t.Errorf("key %d is listed with %v", listed.ID, listed.Sites)
			}
		}
	}
	want(nil)
	saved := []string{"example.com", "xn--bcher-kva.example"}
	if err := f.svc.LimitKeySites(ctx, f.org, user, key, []string{"Bücher.example", "Example.com.", "example.com"}); err != nil {
		t.Fatal(err)
	}
	want(saved)

	// Nothing that is empty or wrong may change the list.
	tooMany := make([]string, accounts.MaxSites+1)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("s%d.example", i)
	}
	for _, tc := range []struct {
		sites  []string
		entry  string
		shared bool
	}{
		{[]string{}, "", false},
		{tooMany, "", false},
		{[]string{"example.com", ""}, "", false},
		{[]string{"example.com", "https://example.com"}, "https://example.com", false},
		{[]string{"*.example.com"}, "*.example.com", false},
		{[]string{"example.com/docs"}, "example.com/docs", false},
		{[]string{"203.0.113.7"}, "203.0.113.7", false},
		{[]string{"com"}, "com", false},
		{[]string{"co.uk"}, "co.uk", true},
		{[]string{"GitHub.io"}, "GitHub.io", true},
	} {
		invalid, ok := errors.AsType[*accounts.SiteEntryError](f.svc.LimitKeySites(ctx, f.org, user, key, tc.sites))
		if !ok || invalid.Entry != tc.entry || invalid.Shared != tc.shared {
			t.Errorf("%.60v: %#v", tc.sites, invalid)
		}
		if _, _, err := f.svc.CreateKey(ctx, f.org, user, "bad", nil, accounts.OnlySites(tc.sites)); err == nil {
			t.Errorf("created a key with %.60v", tc.sites)
		}
	}
	want(saved)

	other, otherOrg := createOrg(t, ctx, f.client, "Other")
	theirs := createKey(t, ctx, f.svc, otherOrg, other.ID)
	revoked := createKey(t, ctx, f.svc, f.org, user)
	if err := f.svc.RevokeKey(ctx, f.org, user, revoked); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{theirs, revoked, 0} {
		if err := f.svc.LimitKeySites(ctx, f.org, user, id, saved); !errors.Is(err, accounts.ErrKeyNotFound) {
			t.Errorf("limited key %d: %v", id, err)
		}
	}

	// The same list again isn't a change.
	for _, sites := range [][]string{saved, nil} {
		if err := f.svc.LimitKeySites(ctx, f.org, user, key, sites); err != nil {
			t.Fatal(err)
		}
	}
	want(nil)
	events, err := f.svc.AuditEvents(ctx, f.org)
	if err != nil {
		t.Fatal(err)
	}
	var changes []*accounts.ListChange
	for _, event := range events {
		if event.Action == accounts.AuditKeySitesChanged {
			changes = append(changes, event.List)
			if event.TargetLabel == nil || *event.TargetLabel != "agent" {
				t.Errorf("event %+v doesn't name the key", event)
			}
		}
	}
	if len(changes) != 2 || changes[0].After != nil || !slices.Equal(changes[0].Before, saved) ||
		changes[1].Before != nil || !slices.Equal(changes[1].After, saved) {
		t.Errorf("recorded %+v", changes)
	}
}

func TestAConnectedAppKeepsItsSites(t *testing.T) {
	ctx, in := newSignIn(t)
	keys, err := in.svc.Keys(ctx, in.org)
	if err != nil || len(keys) != 1 {
		t.Fatalf("%d keys, error %v, want 1 app", len(keys), err)
	}
	if err := in.svc.LimitKeySites(ctx, in.org, in.user, keys[0].ID, []string{"example.com"}); err != nil {
		t.Fatal(err)
	}
	connect(t, ctx, in.org, in.user, testClient)
	rules, err := in.svc.KeyRules(ctx, in.org, keys[0].ID)
	if err != nil || rules.Kind != accounts.KindApp || !slices.Equal(rules.Sites, []string{"example.com"}) {
		t.Errorf("rules %+v, error %v", rules, err)
	}
}

// The api_keys check has to take as many as the code does.
func TestTheLongestSiteList(t *testing.T) {
	f := link(t, tokens("first", time.Hour))
	ctx, list := f.client.Context(), make([]string, accounts.MaxSites)
	for i := range list {
		list[i] = fmt.Sprintf("s%d.example", i)
	}
	if err := f.svc.LimitKeySites(ctx, f.org, f.actor.UserID, f.key, list); err != nil {
		t.Fatal(err)
	}
	for _, set := range []string{"allowed_sites = '{}'", "allowed_sites = allowed_sites || '{more.example}'"} {
		err := accounts.InOrg(ctx, f.org, func(ctx context.Context) error {
			_, err := db.Exec(ctx, "savepoint before")
			if err != nil {
				return err
			}
			_, wrong := db.Exec(ctx, "update api_keys set "+set+" where id = ?", f.key)
			_, err = db.Exec(ctx, "rollback to savepoint before")
			return errors.Join(wrong, err)
		})
		if queryErr, ok := errors.AsType[*db.QueryError](err); !ok || queryErr.Code != "23514" {
			t.Errorf("%s: %v, want a check violation", set, err)
		}
	}
}
