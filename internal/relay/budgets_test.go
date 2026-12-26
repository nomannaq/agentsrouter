package relay_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/pagination"

	"app/internal/catalog"
	"app/internal/money"
	"app/internal/relay"
	"app/tests"
)

// used returns what the workspace has reserved and spent in EUR, the test provider's currency.
func used(t *testing.T, client *laraveltest.Client, orgID int64) (reserved, spent money.Micro) {
	t.Helper()
	budgets, err := tests.Billing(t).Budgets(client.Context(), orgID)
	if err != nil {
		t.Fatal(err)
	}
	for _, budget := range budgets {
		if budget.APIKeyID == 0 && budget.Currency == money.EUR {
			return budget.Reserved, budget.Spent
		}
	}
	return 0, 0
}

func wantUsed(t *testing.T, client *laraveltest.Client, orgID int64, reserved, spent money.Micro) {
	t.Helper()
	if r, s := used(t, client, orgID); r != reserved || s != spent {
		t.Errorf("reserved %d, spent %d, want %d, %d", r, s, reserved, spent)
	}
}

func setLimit(t *testing.T, client *laraveltest.Client, orgID int64, limit money.Micro) {
	t.Helper()
	ctx := client.Context()
	members, err := tests.Accounts(t).Members(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	if err := tests.Billing(t).SetBudget(ctx, orgID, members[0].UserID, 0, money.EUR, limit); err != nil {
		t.Fatal(err)
	}
}

// The test tool costs 10 for each result and at most 5 results, so 50 at most.
func TestForwardCountsAgainstBudgets(t *testing.T) {
	const maximum = 50
	answer := func(status int, body string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, body)
		}
	}
	for _, tc := range []struct {
		name    string
		handler http.HandlerFunc
		setup   func(*relay.Service, *httptest.Server)
		cancel  bool // the caller hangs up once the provider has the request
		want    money.Micro
	}{
		{name: "priced answer", handler: answer(http.StatusOK, `{"results":[1,2]}`), want: 20},
		{name: "priced error", handler: answer(http.StatusBadRequest, `{"results":[1]}`), want: 10},
		{name: "answer without a price", handler: answer(http.StatusInternalServerError, "failed"), want: maximum},
		{name: "refused 401", handler: answer(http.StatusUnauthorized, `{"results":[1]}`)},
		{name: "refused 403", handler: answer(http.StatusForbidden, "no")},
		{name: "refused 429", handler: answer(http.StatusTooManyRequests, "slow down")},
		{name: "refused 503", handler: answer(http.StatusServiceUnavailable, "later")},
		{
			name:    "timeout",
			handler: func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() },
			want:    maximum,
		},
		{
			name:    "connection dropped after sending",
			handler: func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) },
			want:    maximum,
		},
		{
			name:    "never connected",
			handler: answer(http.StatusOK, ""),
			setup:   func(_ *relay.Service, upstream *httptest.Server) { upstream.Close() },
		},
		{
			name:    "answer too large",
			handler: answer(http.StatusOK, strings.Repeat("x", 100)),
			setup:   func(svc *relay.Service, _ *httptest.Server) { relay.SetResponseCap(svc, 10) },
			want:    maximum,
		},
		{
			name:    "caller hangs up",
			handler: func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() },
			cancel:  true,
			want:    maximum,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, req, cred := fixture(t)
			ctx, cancel := context.WithCancel(client.Context())
			defer cancel()
			p := provider()
			p.Tools[0].Timeout = 300 * time.Millisecond
			svc, upstream := server(t, p, cred, func(w http.ResponseWriter, r *http.Request) {
				if tc.cancel {
					cancel()
				}
				tc.handler(w, r)
			})
			if tc.setup != nil {
				tc.setup(svc, upstream)
			}
			_, _ = svc.Forward(ctx, req)
			tests.InOrg(t, client.Context(), req.OrgID)
			assertCount(t, client.Context(), 1)
			wantUsed(t, client, req.OrgID, 0, tc.want)
			// Activity shows what the budget counted.
			page, err := svc.Calls(client.Context(), req.OrgID, relay.CallFilter{}, pagination.Page{Size: 1})
			if err != nil {
				t.Fatal(err)
			}
			if got := page.Items()[0].Counted; got == nil || *got != tc.want {
				t.Errorf("recorded as counted: %v, want %d", got, tc.want)
			}
		})
	}
}

func TestForwardRefusesOverBudget(t *testing.T) {
	client, req, cred := fixture(t)
	ctx := client.Context()
	var requests atomic.Int64
	svc, _ := serverWithLimit(t, provider(), cred, 1, func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		_, _ = io.WriteString(w, `{"results":[1,2]}`)
	})
	setLimit(t, client, req.OrgID, 60)

	// 50 fits and settles at 20, so the next 50 doesn't fit in the 40 left.
	if _, err := svc.Forward(ctx, req); err != nil {
		t.Fatal(err)
	}
	for range 2 { // The refused call gives its slot back, and leaves a record.
		_, err := svc.Forward(ctx, req)
		exceeded, ok := errors.AsType[*relay.BudgetExceededError](err)
		if !ok || !errors.Is(err, relay.ErrBudgetExceeded) {
			t.Fatalf("error = %v, want BudgetExceededError", err)
		}
		if exceeded.APIKeyID != 0 || exceeded.Currency != money.EUR || exceeded.Limit != 60 || !exceeded.ResetsAt.After(time.Now()) {
			t.Errorf("exceeded = %+v, want the workspace's 60 EUR", exceeded)
		}
		assertRefused(t, ctx, svc, req, err, "over_budget")
	}
	if got := requests.Load(); got != 1 {
		t.Errorf("provider requests = %d, want 1", got)
	}
	wantUsed(t, client, req.OrgID, 0, 20)
	tests.InOrg(t, ctx, req.OrgID)
	assertCount(t, ctx, 3)
}

// assertRefused checks the record of a call that was never sent.
func assertRefused(t *testing.T, ctx context.Context, svc *relay.Service, req relay.ForwardRequest, err error, outcome string) {
	t.Helper()
	refused, ok := errors.AsType[*relay.CallError](err)
	if !ok {
		t.Fatalf("error = %v, want one with the recorded call's ID", err)
	}
	call, lines, err := svc.Call(ctx, req.OrgID, refused.CallID)
	if err != nil {
		t.Fatal(err)
	}
	if string(call.Outcome) != outcome || call.Succeeded() || call.Status != nil || call.Actual != nil ||
		call.Counted == nil || *call.Counted != 0 || call.Maximum != 50 || len(lines) != 1 ||
		call.APIKeyID == nil || *call.APIKeyID != req.APIKeyID {
		t.Errorf("recorded %+v, want %s that counts nothing", call, outcome)
	}
}

func TestForwardRecordsACallWithoutAProviderKey(t *testing.T) {
	client, req, cred := fixture(t)
	cred.err = relay.ErrNoCredential
	svc, _ := server(t, provider(), cred, func(http.ResponseWriter, *http.Request) {
		t.Error("provider called without a key")
	})
	_, err := svc.Forward(client.Context(), req)
	if !errors.Is(err, relay.ErrCredentialRequired) {
		t.Fatalf("error = %v, want ErrCredentialRequired", err)
	}
	assertRefused(t, client.Context(), svc, req, err, "no_provider_key")
	wantUsed(t, client, req.OrgID, 0, 0)
}

// Recording is only a note for people. The agent still learns why it was refused.
func TestForwardRefusesWithoutARecord(t *testing.T) {
	client, req, cred := fixture(t)
	cred.err = relay.ErrNoCredential
	req.APIKeyID = -1 // breaks the foreign key
	svc, _ := server(t, provider(), cred, func(http.ResponseWriter, *http.Request) {
		t.Error("provider called without a key")
	})
	_, err := svc.Forward(client.Context(), req)
	if _, recorded := errors.AsType[*relay.CallError](err); recorded || !errors.Is(err, relay.ErrCredentialRequired) {
		t.Errorf("error = %v, want ErrCredentialRequired without a call ID", err)
	}
	tests.InOrg(t, client.Context(), req.OrgID)
	assertCount(t, client.Context(), 0)
}

// An agent that keeps retrying a rate limit spends nothing.
func TestForwardRateLimitLoopKeepsTheBudget(t *testing.T) {
	client, req, cred := fixture(t)
	var refuse atomic.Bool
	refuse.Store(true)
	svc, _ := server(t, provider(), cred, func(w http.ResponseWriter, _ *http.Request) {
		if refuse.Load() {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = io.WriteString(w, `{"results":[]}`)
	})
	setLimit(t, client, req.OrgID, 50)
	for range 10 {
		if got, err := svc.Forward(client.Context(), req); err != nil || got.Status != http.StatusTooManyRequests {
			t.Fatalf("status %d, error %v, want 429", got.Status, err)
		}
	}
	refuse.Store(false)
	if _, err := svc.Forward(client.Context(), req); err != nil {
		t.Errorf("call after the rate limit: %v", err)
	}
}

// stubBudgets replaces parts of the real budgets.
type stubBudgets struct {
	relay.Budgets
	reserve func(context.Context, relay.ReserveRequest) (int64, error)
	settle  func(context.Context, int64, int64, money.Micro) error
}

func (s stubBudgets) Reserve(ctx context.Context, req relay.ReserveRequest) (int64, error) {
	if s.reserve != nil {
		return s.reserve(ctx, req)
	}
	return s.Budgets.Reserve(ctx, req)
}

func (s stubBudgets) Settle(ctx context.Context, orgID, id int64, charge money.Micro) error {
	if s.settle != nil {
		return s.settle(ctx, orgID, id, charge)
	}
	return s.Budgets.Settle(ctx, orgID, id, charge)
}

func TestForwardBudgetFailures(t *testing.T) {
	broken := errors.New("test settle failed")
	for _, tc := range []struct {
		name         string
		budgets      stubBudgets
		want         error
		called       bool
		calls        int64
		reservedLeft money.Micro
	}{
		{
			// Never let a call through unchecked.
			name: "check too slow",
			budgets: stubBudgets{reserve: func(ctx context.Context, _ relay.ReserveRequest) (int64, error) {
				<-ctx.Done()
				return 0, ctx.Err()
			}},
			want: relay.ErrBusy,
		},
		{
			name: "check fails",
			budgets: stubBudgets{reserve: func(context.Context, relay.ReserveRequest) (int64, error) {
				return 0, broken
			}},
			want: broken,
		},
		{
			// The sweep counted the call already. Its record and answer survive.
			name: "answer after the sweep",
			budgets: stubBudgets{settle: func(context.Context, int64, int64, money.Micro) error {
				return relay.ErrReservationClosed
			}},
			called: true, calls: 1, reservedLeft: 50,
		},
		{
			// The record and the settle are saved together or not at all. The sweep ends the reservation.
			name: "settle fails",
			budgets: stubBudgets{settle: func(context.Context, int64, int64, money.Micro) error {
				return broken
			}},
			want: broken, called: true, reservedLeft: 50,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, req, cred := fixture(t)
			var called atomic.Bool
			tc.budgets.Budgets = tests.RelayBudgets(t)
			svc, _ := serverWithBudgets(t, provider(), cred, tc.budgets, 1, func(w http.ResponseWriter, _ *http.Request) {
				called.Store(true)
				_, _ = io.WriteString(w, `{"results":[]}`)
			})
			svc.SetTestTimeouts(250*time.Millisecond, 100*time.Millisecond)
			if _, err := svc.Forward(client.Context(), req); !errors.Is(err, tc.want) {
				t.Errorf("error = %v, want %v", err, tc.want)
			}
			if called.Load() != tc.called {
				t.Errorf("provider called = %v, want %v", called.Load(), tc.called)
			}
			tests.InOrg(t, client.Context(), req.OrgID)
			assertCount(t, client.Context(), tc.calls)
			wantUsed(t, client, req.OrgID, tc.reservedLeft, 0)
		})
	}
}

// Go sends a GET again by itself when a reused HTTP/1 connection drops, which
// could cost twice. Over HTTP/2, which every approved provider with GET tools
// speaks, it doesn't. A failure here means Go changed that.
func TestForwardSendsOnceOverHTTP2(t *testing.T) {
	client, req, cred := fixture(t)
	var requests atomic.Int64
	upstream := httptest.NewUnstartedServer(nil)
	upstream.EnableHTTP2 = true
	upstream.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.ProtoMajor != 2 {
			t.Errorf("protocol = %s, want HTTP/2", r.Proto)
		}
		if requests.Add(1) == 2 {
			upstream.CloseClientConnections()
			return
		}
		_, _ = io.WriteString(w, `{"results":[]}`)
	})
	upstream.StartTLS()
	t.Cleanup(upstream.Close)
	p := provider()
	p.BaseURL = upstream.URL + "/v1"
	svc := relay.New([]catalog.Provider{p}, cred, tests.RelayBudgets(t), noSecrets{}, 1)
	svc.TrustRoots(p.ID, upstream.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs)
	t.Cleanup(svc.Wait)

	if _, err := svc.Forward(client.Context(), req); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Forward(client.Context(), req); !errors.Is(err, relay.ErrProviderUnreachable) {
		t.Errorf("dropped call error = %v, want ErrProviderUnreachable", err)
	}
	if got := requests.Load(); got != 2 {
		t.Errorf("provider saw %d requests for 2 calls", got)
	}
	wantUsed(t, client, req.OrgID, 0, 50)
}

// A deadline or a hang-up during the commit: Reserve fails, but the reservation
// was saved. The provider is never called, so nothing may stay held or counted.
func TestForwardUndoesAReservationItLost(t *testing.T) {
	for _, tc := range []struct {
		name   string
		hangUp bool
		saved  bool
		want   error
	}{
		{name: "deadline, saved", saved: true, want: relay.ErrBusy},
		{name: "deadline, not saved", want: relay.ErrBusy},
		{name: "hang-up, saved", hangUp: true, saved: true, want: relay.ErrCanceled},
		{name: "hang-up, not saved", hangUp: true, want: relay.ErrCanceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, req, cred := fixture(t)
			ctx, cancel := context.WithCancel(client.Context())
			defer cancel()
			real := tests.RelayBudgets(t)
			attempts := 0
			budgets := stubBudgets{Budgets: real}
			budgets.reserve = func(ctx context.Context, request relay.ReserveRequest) (int64, error) {
				attempts++
				if attempts > 1 {
					return real.Reserve(ctx, request)
				}
				if tc.saved {
					if _, err := real.Reserve(context.WithoutCancel(ctx), request); err != nil {
						t.Error(err)
					}
				}
				if tc.hangUp {
					cancel()
				}
				<-ctx.Done()
				return 0, ctx.Err()
			}
			svc, _ := serverWithBudgets(t, provider(), cred, budgets, 1, func(http.ResponseWriter, *http.Request) {
				t.Error("provider called without a reservation")
			})
			svc.SetTestTimeouts(250*time.Millisecond, 500*time.Millisecond)

			if _, err := svc.Forward(ctx, req); !errors.Is(err, tc.want) {
				t.Errorf("error = %v, want %v", err, tc.want)
			}
			wantUsed(t, client, req.OrgID, 0, 0)
			if n, err := tests.Billing(t).ExpireReservations(client.Context()); err != nil || n != 0 {
				t.Errorf("the sweep found %d reservations, %v, want none", n, err)
			}
			wantUsed(t, client, req.OrgID, 0, 0)
		})
	}
}

// The caller leaves between the reservation and the request: nothing was sent.
func TestForwardReleasesWhenTheCallerLeavesBeforeSending(t *testing.T) {
	client, req, cred := fixture(t)
	ctx, cancel := context.WithCancel(client.Context())
	defer cancel()
	budgets := stubBudgets{Budgets: tests.RelayBudgets(t)}
	budgets.reserve = func(ctx context.Context, request relay.ReserveRequest) (int64, error) {
		defer cancel()
		return budgets.Budgets.Reserve(ctx, request)
	}
	svc, _ := serverWithBudgets(t, provider(), cred, budgets, 1, func(http.ResponseWriter, *http.Request) {
		t.Error("provider called after the caller left")
	})
	if _, err := svc.Forward(ctx, req); !errors.Is(err, relay.ErrCanceled) {
		t.Errorf("error = %v, want ErrCanceled", err)
	}
	wantUsed(t, client, req.OrgID, 0, 0)
}
