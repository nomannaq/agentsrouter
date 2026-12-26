package relay_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"app/internal/catalog"
	"app/internal/money"
	"app/internal/relay"
	"app/tests"
)

// recorded is a row of calls. Zero fields get a priced call that succeeded.
type recorded struct {
	org, key        int64
	provider        string
	outcome         string
	status          any
	currency        money.Currency
	actual, counted any
	at              time.Time
}

func record(t *testing.T, ctx context.Context, call recorded) int64 {
	t.Helper()
	tests.InOrg(t, ctx, call.org)
	if call.provider == "" {
		call.provider = providerID
	}
	if call.outcome == "" {
		call.outcome, call.status = "completed", 200
	}
	if call.currency == "" {
		call.currency = money.USD
	}
	id, err := db.SelectOne[int64](ctx, `
		insert into calls (org_id, api_key_id, provider_id, tool_id, credential_source, outcome, provider_status, duration_ms,
			currency, price_lines, pricing_verified_at, max_charge_micro, actual_charge_micro, counted_micro, guard_action, created_at)
		values (?, nullif(?, 0), ?, 'search', 'own', ?, ?, 12, ?, '[{"name":"call","amount_micro":70}]', '2026-12-21', 100, ?, ?, 'pass', ?)
		returning id`,
		call.org, call.key, call.provider, call.outcome, call.status, call.currency, call.actual, call.counted, call.at)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func ids(page *pagination.CursorPaginator[relay.RecordedCall]) []int64 {
	var ids []int64
	for _, call := range page.Items() {
		ids = append(ids, call.ID)
	}
	return ids
}

func TestCallsFilterAndAddUp(t *testing.T) {
	client, req, _ := fixture(t)
	ctx := client.Context()
	other, otherOrg := tests.VerifiedUser(t, client)
	_, otherKey, err := tests.Accounts(t).CreateKey(ctx, otherOrg, other.ID, "other", nil)
	if err != nil {
		t.Fatal(err)
	}
	now := date.Now(ctx)
	ago := func(d time.Duration) time.Time { return now.Add(-d) }
	org, key := req.OrgID, req.APIKeyID

	fine := record(t, ctx, recorded{org: org, key: key, actual: 70, counted: 70, at: ago(1 * time.Minute)})
	notFound := record(t, ctx, recorded{org: org, key: key, provider: "exa", outcome: "completed", status: 404, counted: 100, at: ago(2 * time.Minute)})
	redirect := record(t, ctx, recorded{org: org, key: key, outcome: "completed", status: 302, counted: 100, at: ago(3 * time.Minute)})
	timeout := record(t, ctx, recorded{org: org, outcome: "timeout", currency: money.EUR, counted: 100, at: ago(4 * time.Minute)})
	unsent := record(t, ctx, recorded{org: org, outcome: "unreachable", currency: money.EUR, counted: 0, at: ago(5 * time.Minute)})
	oldPriced := record(t, ctx, recorded{org: org, key: key, actual: 30, at: ago(6 * time.Minute)})
	oldUnpriced := record(t, ctx, recorded{org: org, key: key, at: ago(48 * time.Hour)})
	foreign := record(t, ctx, recorded{org: otherOrg, key: otherKey, actual: 70, counted: 70, at: ago(1 * time.Minute)})

	svc := relay.New([]catalog.Provider{provider()}, nil, nil, nil, 1)
	for _, tc := range []struct {
		name   string
		filter relay.CallFilter
		want   []int64
		totals []relay.CallTotals
	}{
		{"all", relay.CallFilter{}, []int64{fine, notFound, redirect, timeout, unsent, oldPriced, oldUnpriced}, []relay.CallTotals{
			{Currency: money.EUR, Calls: 2, Failed: 2, Counted: 100}, {Currency: money.USD, Calls: 5, Failed: 2, Counted: 300},
		}},
		{"recent", relay.CallFilter{Since: ago(24 * time.Hour)}, []int64{fine, notFound, redirect, timeout, unsent, oldPriced}, []relay.CallTotals{
			{Currency: money.EUR, Calls: 2, Failed: 2, Counted: 100}, {Currency: money.USD, Calls: 4, Failed: 2, Counted: 300},
		}},
		{"failed", relay.CallFilter{FailedOnly: true}, []int64{notFound, redirect, timeout, unsent}, []relay.CallTotals{
			{Currency: money.EUR, Calls: 2, Failed: 2, Counted: 100}, {Currency: money.USD, Calls: 2, Failed: 2, Counted: 200},
		}},
		{"failed, by key and provider", relay.CallFilter{FailedOnly: true, APIKeyID: key, ProviderID: "exa"}, []int64{notFound}, []relay.CallTotals{
			{Currency: money.USD, Calls: 1, Failed: 1, Counted: 100},
		}},
		{"another org's key", relay.CallFilter{APIKeyID: otherKey}, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page, err := svc.Calls(ctx, org, tc.filter, pagination.Page{Size: 50})
			if err != nil {
				t.Fatal(err)
			}
			if got := ids(page); !slices.Equal(got, tc.want) {
				t.Errorf("calls %v, want %v", got, tc.want)
			}
			totals, err := svc.CallTotals(ctx, org, tc.filter)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(totals, tc.totals) {
				t.Errorf("totals %+v, want %+v", totals, tc.totals)
			}
			// The query and Succeeded must agree on what failed.
			failed := int64(0)
			for _, call := range page.Items() {
				if !call.Succeeded() {
					failed++
				}
			}
			for _, total := range totals {
				failed -= total.Failed
			}
			if failed != 0 {
				t.Errorf("the list and the totals differ by %d failed calls", failed)
			}
		})
	}

	// The provider called last comes first, and currencies are never added together.
	providers, err := svc.ProviderTotals(ctx, org, relay.CallFilter{Since: ago(24 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	want := []relay.ProviderTotals{
		{ProviderID: providerID, CallTotals: relay.CallTotals{Currency: money.USD, Calls: 3, Failed: 1, Counted: 200}, LastCallAt: ago(1 * time.Minute)},
		{ProviderID: "exa", CallTotals: relay.CallTotals{Currency: money.USD, Calls: 1, Failed: 1, Counted: 100}, LastCallAt: ago(2 * time.Minute)},
		{ProviderID: providerID, CallTotals: relay.CallTotals{Currency: money.EUR, Calls: 2, Failed: 2, Counted: 100}, LastCallAt: ago(4 * time.Minute)},
	}
	if !slices.EqualFunc(providers, want, func(a, b relay.ProviderTotals) bool {
		return a.ProviderID == b.ProviderID && a.CallTotals == b.CallTotals && a.LastCallAt.Sub(b.LastCallAt).Abs() < time.Second
	}) {
		t.Errorf("provider totals %+v, want %+v", providers, want)
	}

	newest, err := svc.LatestCalls(ctx, org, relay.CallFilter{}, 2)
	if err != nil {
		t.Fatal(err)
	}
	byProvider := map[string][]int64{}
	for _, call := range newest {
		byProvider[call.ProviderID] = append(byProvider[call.ProviderID], call.ID)
	}
	if !slices.Equal(byProvider[providerID], []int64{fine, redirect}) || !slices.Equal(byProvider["exa"], []int64{notFound}) {
		t.Errorf("latest calls %v, want two of each provider at most, newest first", byProvider)
	}

	call, lines, err := svc.Call(ctx, org, oldPriced)
	if err != nil {
		t.Fatal(err)
	}
	if call.ID != oldPriced || call.Counted == nil || *call.Counted != 30 || len(lines) != 1 || lines[0].AmountMicro != 70 {
		t.Errorf("call = %+v, lines = %+v", call, lines)
	}
	if call, _, err = svc.Call(ctx, org, oldUnpriced); err != nil || call.Counted != nil {
		t.Errorf("an old call without a price must stay unknown: %+v, %v", call, err)
	}
	if _, _, err := svc.Call(ctx, org, foreign); !errors.Is(err, relay.ErrCallNotFound) {
		t.Errorf("another org's call: %v, want ErrCallNotFound", err)
	}
}

// Calls made at the same moment are neither repeated nor skipped, also when new
// ones arrive between two pages.
func TestCallsPagesStayStill(t *testing.T) {
	client, req, _ := fixture(t)
	ctx := client.Context()
	at := date.Now(ctx).Add(-time.Hour)
	var want []int64
	for range 5 {
		want = append(want, record(t, ctx, recorded{org: req.OrgID, at: at}))
	}
	slices.Reverse(want)

	svc := relay.New([]catalog.Provider{provider()}, nil, nil, nil, 1)
	var got []int64
	var cursor pagination.Cursor
	for {
		page, err := svc.Calls(ctx, req.OrgID, relay.CallFilter{}, pagination.Page{Size: 2, Cursor: cursor})
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, ids(page)...)
		if !page.HasMorePages() {
			break
		}
		record(t, ctx, recorded{org: req.OrgID, at: at.Add(time.Minute)})
		cursor = page.NextCursor()
	}
	if !slices.Equal(got, want) {
		t.Errorf("pages held %v, want %v", got, want)
	}
}
