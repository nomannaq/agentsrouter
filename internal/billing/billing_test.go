package billing_test

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/internal/accounts"
	"app/internal/billing"
	"app/internal/money"
	"app/internal/orgdb"
	"app/tests"
)

type fixture struct {
	*billing.Service
	ctx              context.Context
	user, org, key   int64
	reservationCount *atomic.Int64
}

func setup(t *testing.T) (*laraveltest.Client, fixture) {
	t.Helper()
	client := tests.New(t)
	user, org := tests.VerifiedUser(t, client)
	return client, newFixture(t, client.Context(), user.ID, org)
}

func setupCommitted(t *testing.T) fixture {
	t.Helper()
	ctx := tests.Committed(t)
	user, org := tests.CommittedOrg(t, ctx)
	return newFixture(t, ctx, user, org)
}

func newFixture(t *testing.T, ctx context.Context, user, org int64) fixture {
	t.Helper()
	f := fixture{billing.New(tests.Accounts(t)), ctx, user, org, 0, new(atomic.Int64)}
	f.key = f.newKey(t)
	return f
}

func (f fixture) newKey(t *testing.T) int64 {
	t.Helper()
	_, key, err := tests.Accounts(t).CreateKey(f.ctx, f.org, f.user, "test", nil)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func (f fixture) request(key int64, amount money.Micro) billing.ReserveRequest {
	return billing.ReserveRequest{
		OrgID: f.org, APIKeyID: key, IdempotencyKey: strconv.FormatInt(f.reservationCount.Add(1), 10),
		Currency: money.USD, MaxCharge: amount, Timeout: time.Minute,
	}
}

func (f fixture) reserve(t *testing.T, key int64, amount money.Micro) int64 {
	t.Helper()
	id, err := f.Reserve(f.ctx, f.request(key, amount))
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func (f fixture) limit(t *testing.T, key int64, currency money.Currency, limit money.Micro) {
	t.Helper()
	if err := f.SetBudget(f.ctx, f.org, f.user, key, currency, limit); err != nil {
		t.Fatal(err)
	}
}

// used returns what is reserved and spent this month. key 0 is the workspace.
func (f fixture) used(t *testing.T, key int64, currency money.Currency) (reserved, spent money.Micro) {
	t.Helper()
	budgets, err := f.Budgets(f.ctx, f.org)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range budgets {
		if b.APIKeyID == key && b.Currency == currency {
			return b.Reserved, b.Spent
		}
	}
	return 0, 0
}

func (f fixture) wantUsed(t *testing.T, key int64, reserved, spent money.Micro) {
	t.Helper()
	if r, s := f.used(t, key, money.USD); r != reserved || s != spent {
		t.Errorf("key %d: reserved %d, spent %d, want %d, %d", key, r, s, reserved, spent)
	}
}

func wantExceeded(t *testing.T, err error, key int64, limit money.Micro) {
	t.Helper()
	exceeded, ok := errors.AsType[*billing.ExceededError](err)
	if !ok || !errors.Is(err, billing.ErrBudgetExceeded) {
		t.Fatalf("error = %v, want ExceededError", err)
	}
	if exceeded.APIKeyID != key || exceeded.Limit != limit {
		t.Errorf("refused by key %d at %d, want key %d at %d", exceeded.APIKeyID, exceeded.Limit, key, limit)
	}
}

func TestReserveThenSettleOrRelease(t *testing.T) {
	_, f := setup(t)
	first := f.reserve(t, f.key, 1000)
	second := f.reserve(t, f.key, 500)
	noKey := f.reserve(t, 0, 50)
	f.wantUsed(t, f.key, 1500, 0)
	f.wantUsed(t, 0, 1550, 0)

	if err := f.Settle(f.ctx, f.org, first, 300); err != nil {
		t.Fatal(err)
	}
	if err := f.Release(f.ctx, f.org, second); err != nil {
		t.Fatal(err)
	}
	if err := f.Settle(f.ctx, f.org, noKey, 0); err != nil {
		t.Fatal(err)
	}
	f.wantUsed(t, f.key, 0, 300)
	f.wantUsed(t, 0, 0, 300)
}

func TestLimits(t *testing.T) {
	_, f := setup(t)

	// The month's first call is checked too, and may use the whole limit.
	f.limit(t, f.key, money.USD, 1000)
	_, err := f.Reserve(f.ctx, f.request(f.key, 1001))
	wantExceeded(t, err, f.key, 1000)
	f.wantUsed(t, f.key, 0, 0)
	id := f.reserve(t, f.key, 1000)
	_, err = f.Reserve(f.ctx, f.request(f.key, 1))
	wantExceeded(t, err, f.key, 1000)

	// Settling for less makes room again.
	if err := f.Settle(f.ctx, f.org, id, 400); err != nil {
		t.Fatal(err)
	}
	_, err = f.Reserve(f.ctx, f.request(f.key, 601))
	wantExceeded(t, err, f.key, 1000)
	f.reserve(t, f.key, 600)

	// Another key has no limit of its own, but shares the workspace's. A
	// refusal there takes back what the key's row already held.
	other := f.newKey(t)
	f.limit(t, 0, money.USD, 1500)
	_, err = f.Reserve(f.ctx, f.request(other, 501))
	wantExceeded(t, err, 0, 1500)
	f.wantUsed(t, other, 0, 0)
	f.wantUsed(t, 0, 600, 400)
	f.reserve(t, other, 500)

	// A limit below what is used stops new calls and never shows less than 0.
	f.limit(t, 0, money.USD, 100)
	_, err = f.Reserve(f.ctx, f.request(other, 1))
	wantExceeded(t, err, 0, 100)
	if _, err := f.Reserve(f.ctx, f.request(other, 0)); err != nil {
		t.Errorf("a free call over the limit: %v", err)
	}
	budgets, err := f.KeyBudgets(f.ctx, f.org, other)
	if err != nil || len(budgets) != 1 || *budgets[0].Remaining() != 0 {
		t.Errorf("budgets of the other key = %+v, %v, want the workspace's with 0 left", budgets, err)
	}
}

// A connected app has no key of its own, but its limit works like a key's and
// stays when the same person connects it again.
func TestAnAppsLimit(t *testing.T) {
	_, f := setup(t)
	connect := func() int64 {
		_, err := tests.Accounts(t).ConnectApp(f.ctx, f.org, f.user, accounts.AppSignIn{
			ClientID: "https://app.example.com/client.json", Name: "Claude",
			RedirectURI: "https://app.example.com/callback", CodeChallenge: strings.Repeat("A", 43),
		})
		if err != nil {
			t.Fatal(err)
		}
		keys, err := tests.Accounts(t).Keys(f.ctx, f.org)
		if err != nil {
			t.Fatal(err)
		}

		return keys[0].ID
	}

	app := connect()
	f.limit(t, app, money.USD, 1000)
	f.reserve(t, app, 900)
	_, err := f.Reserve(f.ctx, f.request(connect(), 101))
	wantExceeded(t, err, app, 1000)
	f.wantUsed(t, app, 900, 0)
}

func TestKeyRevokedDuringACall(t *testing.T) {
	_, f := setup(t)
	id := f.reserve(t, f.key, 1000)
	if err := tests.Accounts(t).RevokeKey(f.ctx, f.org, f.user, f.key); err != nil {
		t.Fatal(err)
	}
	if err := f.Settle(f.ctx, f.org, id, 300); err != nil {
		t.Fatal(err)
	}
	f.wantUsed(t, f.key, 0, 300)
	f.wantUsed(t, 0, 0, 300)
}

func TestLimitOfZeroBlocksPaidCalls(t *testing.T) {
	_, f := setup(t)
	f.limit(t, 0, money.USD, 0)
	_, err := f.Reserve(f.ctx, f.request(f.key, 1))
	wantExceeded(t, err, 0, 0)
}

func TestCurrenciesNeverMix(t *testing.T) {
	_, f := setup(t)
	f.limit(t, 0, money.USD, 1000)
	euros := f.request(f.key, 5000)
	euros.Currency = money.EUR
	id, err := f.Reserve(f.ctx, euros)
	if err != nil {
		t.Fatalf("a USD limit refused a EUR call: %v", err)
	}
	if err := f.Settle(f.ctx, f.org, id, 5000); err != nil {
		t.Fatal(err)
	}
	// The month's later calls take another path through the limit check.
	euros.IdempotencyKey = "second"
	if _, err := f.Reserve(f.ctx, euros); err != nil {
		t.Fatalf("a USD limit refused the second EUR call: %v", err)
	}
	f.reserve(t, f.key, 1000)
	f.wantUsed(t, 0, 1000, 0)
	if reserved, spent := f.used(t, 0, money.EUR); reserved != 5000 || spent != 5000 {
		t.Errorf("EUR: reserved %d, spent %d, want 5000, 5000", reserved, spent)
	}
}

func TestReserveIsIdempotent(t *testing.T) {
	_, f := setup(t)
	req := f.request(f.key, 1000)
	first, err := f.Reserve(f.ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	again, err := f.Reserve(f.ctx, req)
	if err != nil || again != first {
		t.Fatalf("same request = %d, %v, want %d", again, err, first)
	}
	f.wantUsed(t, 0, 1000, 0)

	different := req
	different.MaxCharge = 2000
	if _, err := f.Reserve(f.ctx, different); !errors.Is(err, billing.ErrIdempotencyKeyReused) {
		t.Errorf("different amount: %v, want ErrIdempotencyKeyReused", err)
	}
	if err := f.Settle(f.ctx, f.org, first, 1); err != nil {
		t.Fatal(err)
	}
	// The call already ran, so its key can't start another one.
	if _, err := f.Reserve(f.ctx, req); !errors.Is(err, billing.ErrIdempotencyKeyReused) {
		t.Errorf("finished reservation: %v, want ErrIdempotencyKeyReused", err)
	}
	f.wantUsed(t, 0, 0, 1)
}

// Every way to end a reservation twice. Only a repeat of the same ending works,
// and nothing counts twice.
func TestReservationEndsOnce(t *testing.T) {
	_, f := setup(t)
	settle := func(id int64) error { return f.Settle(f.ctx, f.org, id, 300) }
	release := func(id int64) error { return f.Release(f.ctx, f.org, id) }
	expire := func(id int64) error {
		if err := orgdb.Transaction(f.ctx, f.org, func(ctx context.Context) error {
			_, err := db.Exec(ctx, "update reservations set expires_at = now() - interval '1 second' where id = ?", id)
			return err
		}); err != nil {
			return err
		}
		_, err := f.ExpireReservations(f.ctx)
		return err
	}
	var spent money.Micro
	for _, tc := range []struct {
		name          string
		first, second func(int64) error
		want          error
		counted       money.Micro
	}{
		{"settle, settle", settle, settle, nil, 300},
		{"settle, settle for less", settle, func(id int64) error { return f.Settle(f.ctx, f.org, id, 299) }, billing.ErrReservationClosed, 300},
		{"settle, release", settle, release, billing.ErrReservationClosed, 300},
		{"settle, expire", settle, expire, nil, 300},
		{"release, release", release, release, nil, 0},
		{"release, settle", release, settle, billing.ErrReservationClosed, 0},
		{"release, expire", release, expire, nil, 0},
		{"expire, expire", expire, expire, nil, 1000},
		{"expire, settle", expire, settle, billing.ErrReservationClosed, 1000},
		{"expire, release", expire, release, billing.ErrReservationClosed, 1000},
	} {
		id := f.reserve(t, f.key, 1000)
		if err := tc.first(id); err != nil {
			t.Fatalf("%s: first: %v", tc.name, err)
		}
		if err := tc.second(id); !errors.Is(err, tc.want) {
			t.Errorf("%s: second: %v, want %v", tc.name, err, tc.want)
		}
		spent += tc.counted
		f.wantUsed(t, f.key, 0, spent)
		f.wantUsed(t, 0, 0, spent)
	}
	if err := f.Settle(f.ctx, f.org, 1<<60, 0); !errors.Is(err, billing.ErrReservationNotFound) {
		t.Errorf("unknown reservation: %v, want ErrReservationNotFound", err)
	}
}

// A charge above the reserved maximum is a bug, so the database refuses it.
func TestSettleNeverPassesTheMaximum(t *testing.T) {
	_, f := setup(t)
	id := f.reserve(t, f.key, 1000)
	for _, charge := range []money.Micro{1001, -1} {
		if err := f.Settle(f.ctx, f.org, id, charge); err == nil {
			t.Errorf("settled %d of 1000", charge)
		}
	}
	f.wantUsed(t, 0, 1000, 0)
}

func TestExpireLeavesRunningCallsAlone(t *testing.T) {
	_, f := setup(t)
	f.reserve(t, f.key, 1000)
	lost := f.request(f.key, 70)
	lost.Timeout = -time.Hour
	if _, err := f.Reserve(f.ctx, lost); err != nil {
		t.Fatal(err)
	}
	if n, err := f.ExpireReservations(f.ctx); err != nil || n != 1 {
		t.Fatalf("expired %d, %v, want 1", n, err)
	}
	f.wantUsed(t, f.key, 1000, 70)
	f.wantUsed(t, 0, 1000, 70)
}

func TestMonthRollover(t *testing.T) {
	client, f := setup(t)
	client.TravelTo(time.Date(2027, 1, 31, 23, 59, 0, 0, time.UTC))
	f.limit(t, 0, money.USD, 1000)
	id := f.reserve(t, f.key, 1000)
	_, err := f.Reserve(f.ctx, f.request(f.key, 1))
	exceeded, _ := errors.AsType[*billing.ExceededError](err)
	if exceeded == nil || !exceeded.ResetsAt.Equal(time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("error = %+v, want a reset at the start of February", err)
	}

	client.TravelTo(time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC))
	f.reserve(t, f.key, 900)
	// The January call finishes in February and still counts in January.
	if err := f.Settle(f.ctx, f.org, id, 800); err != nil {
		t.Fatal(err)
	}
	f.wantUsed(t, 0, 900, 0)
	client.TravelTo(time.Date(2027, 1, 31, 23, 59, 59, 0, time.UTC))
	f.wantUsed(t, 0, 0, 800)
}

func TestWorkspacesAreIsolated(t *testing.T) {
	client, f := setup(t)
	id := f.reserve(t, f.key, 1000)
	f.limit(t, f.key, money.USD, 5000)
	mine, err := f.Budgets(f.ctx, f.org)
	if err != nil {
		t.Fatal(err)
	}

	user, other := tests.VerifiedUser(t, client)
	if err := f.Settle(f.ctx, other, id, 0); !errors.Is(err, billing.ErrReservationNotFound) {
		t.Errorf("settle from another workspace: %v, want ErrReservationNotFound", err)
	}
	if err := f.SetBudget(f.ctx, other, user.ID, f.key, money.USD, 1); !errors.Is(err, billing.ErrKeyNotFound) {
		t.Errorf("budget on another workspace's key: %v, want ErrKeyNotFound", err)
	}
	for _, budget := range mine {
		if budget.ID == 0 {
			continue
		}
		if err := f.RemoveBudget(f.ctx, other, user.ID, budget.ID); !errors.Is(err, billing.ErrBudgetNotFound) {
			t.Errorf("remove another workspace's budget: %v, want ErrBudgetNotFound", err)
		}
	}
	if theirs, err := f.Budgets(f.ctx, other); err != nil || len(theirs) != 0 {
		t.Errorf("another workspace sees %+v, %v", theirs, err)
	}
	stolen := f.request(f.key, 1)
	stolen.OrgID = other
	if _, err := f.Reserve(f.ctx, stolen); err == nil {
		t.Error("reserved in one workspace with another's key")
	}
	f.wantUsed(t, f.key, 1000, 0)

	// The policies hold even for a query that forgets org_id.
	tests.InOrg(t, f.ctx, other)
	for _, table := range []string{"budgets", "budget_usage", "reservations"} {
		n, err := db.SelectOne[int64](f.ctx, "select count(*) from "+table+" where org_id = ?", f.org)
		if err != nil || n != 0 {
			t.Errorf("%s: another workspace sees %d rows, %v", table, n, err)
		}
	}
}

func TestBudgetChangesAreAudited(t *testing.T) {
	_, f := setup(t)
	f.limit(t, f.key, money.USD, 1000)
	f.limit(t, f.key, money.USD, 1000) // no change, no event
	f.limit(t, f.key, money.USD, 2000)
	f.limit(t, 0, money.EUR, 0)
	budgets, err := f.Budgets(f.ctx, f.org)
	if err != nil || len(budgets) != 2 {
		t.Fatalf("budgets = %+v, %v, want 2", budgets, err)
	}
	if err := f.RemoveBudget(f.ctx, f.org, f.user, budgets[1].ID); err != nil {
		t.Fatal(err)
	}
	if err := f.RemoveBudget(f.ctx, f.org, f.user, budgets[1].ID); !errors.Is(err, billing.ErrBudgetNotFound) {
		t.Errorf("second removal: %v, want ErrBudgetNotFound", err)
	}
	for _, limit := range []money.Micro{-1, billing.MaxLimit + 1} {
		if err := f.SetBudget(f.ctx, f.org, f.user, 0, money.USD, limit); !errors.Is(err, billing.ErrInvalidLimit) {
			t.Errorf("limit %d: %v, want ErrInvalidLimit", limit, err)
		}
	}
	if err := f.SetBudget(f.ctx, f.org, f.user, 0, "GBP", 1); !errors.Is(err, money.ErrInvalidCurrency) {
		t.Errorf("GBP: %v, want ErrInvalidCurrency", err)
	}

	events, err := tests.Accounts(t).AuditEvents(f.ctx, f.org)
	if err != nil {
		t.Fatal(err)
	}
	type change struct {
		action   accounts.AuditAction
		key      int64
		currency money.Currency
		old, new money.Micro // -1 for none
	}
	amount := func(m *money.Micro) money.Micro {
		if m == nil {
			return -1
		}
		return *m
	}
	var got []change
	for _, event := range slices.Backward(events) {
		if b := event.Budget; b != nil {
			got = append(got, change{event.Action, b.APIKeyID, b.Currency, amount(b.OldLimit), amount(b.NewLimit)})
			if (event.TargetLabel != nil) != (b.APIKeyID != 0) {
				t.Errorf("%s: label %v, want a key name only for a key's budget", event.Action, event.TargetLabel)
			}
		}
	}
	want := []change{
		{accounts.AuditBudgetSet, f.key, money.USD, -1, 1000},
		{accounts.AuditBudgetSet, f.key, money.USD, 1000, 2000},
		{accounts.AuditBudgetSet, 0, money.EUR, -1, 0},
		{accounts.AuditBudgetRemoved, f.key, money.USD, 2000, -1},
	}
	if !slices.Equal(got, want) {
		t.Errorf("audit log = %+v, want %+v", got, want)
	}
}

func TestChecksMatchGo(t *testing.T) {
	client := tests.New(t)
	currencies := []string{string(money.USD), string(money.EUR)}
	for constraint, want := range map[string][]string{
		"budgets_currency_check":      currencies,
		"budget_usage_currency_check": currencies,
		"reservations_currency_check": currencies,
		"calls_currency_check":        currencies,
		"audit_events_currency_check": currencies,
		"reservations_state_check": {
			string(billing.ReservationReserved), string(billing.ReservationSettled),
			string(billing.ReservationReleased), string(billing.ReservationExpired),
		},
	} {
		def, err := db.SelectOne[string](client.Context(), "select pg_get_constraintdef(oid) from pg_constraint where conname = ?", constraint)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, match := range regexp.MustCompile(`'([^']*)'`).FindAllStringSubmatch(def, -1) {
			got = append(got, match[1])
		}
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", constraint, got, want)
		}
	}
}

// Many calls at once on small limits: exactly as many get through as fit.
// Then the totals match the reservations, to the last micro-unit.
func TestConcurrentCallsNeverPassALimit(t *testing.T) {
	f := setupCommitted(t)
	other := f.newKey(t)
	f.limit(t, f.key, money.USD, 5_000)
	f.limit(t, 0, money.USD, 12_000)

	const calls, price = 40, 1_000
	var admitted, admittedOther atomic.Int64
	var running sync.WaitGroup
	for range calls {
		for key, count := range map[int64]*atomic.Int64{f.key: &admitted, other: &admittedOther} {
			running.Go(func() {
				_, err := f.Reserve(f.ctx, f.request(key, price))
				if err == nil {
					count.Add(1)
				} else if !errors.Is(err, billing.ErrBudgetExceeded) {
					t.Errorf("reserve: %v", err)
				}
			})
		}
	}
	running.Wait()

	if got := admitted.Load(); got > 5 {
		t.Errorf("the key's limit let %d calls through, want at most 5", got)
	}
	if got := admitted.Load() + admittedOther.Load(); got != 12 {
		t.Errorf("the workspace's limit let %d calls through, want 12", got)
	}
	f.wantUsed(t, 0, 12_000, 0)
	f.wantNoDrift(t)
}

// Live calls while the sweep expires lost ones. Row-by-row sweeping deadlocks here.
func TestSweepRacesLiveCalls(t *testing.T) {
	f := setupCommitted(t)
	keys := []int64{f.key, f.newKey(t), f.newKey(t), f.newKey(t)}
	const workers, rounds = 16, 25
	var running, sweeping sync.WaitGroup
	done := make(chan struct{})
	for range 2 {
		sweeping.Go(func() {
			for {
				if _, err := f.ExpireReservations(f.ctx); err != nil {
					t.Errorf("sweep: %v", err)
				}
				select {
				case <-done:
					return
				case <-time.After(time.Millisecond):
				}
			}
		})
	}
	for worker := range workers {
		running.Go(func() {
			for round := range rounds {
				req := f.request(keys[(worker+round)%len(keys)], 100)
				if round%2 == 0 {
					// Overdue at once, so the sweep and this call race to end it.
					req.Timeout = -time.Hour
				}
				id, err := f.Reserve(f.ctx, req)
				if err != nil {
					t.Errorf("reserve: %v", err)
					return
				}
				if err := f.Settle(f.ctx, f.org, id, 70); err != nil && !errors.Is(err, billing.ErrReservationClosed) {
					t.Errorf("settle: %v", err)
				}
			}
		})
	}
	running.Wait()
	close(done)
	sweeping.Wait()

	if reserved, _ := f.used(t, 0, money.USD); reserved != 0 {
		t.Errorf("%d still reserved after every call ended", reserved)
	}
	f.wantNoDrift(t)
}

// One reservation ended many ways at once: exactly one counts.
func TestConcurrentEndings(t *testing.T) {
	f := setupCommitted(t)
	for range 10 {
		id := f.reserve(t, f.key, 1000)
		var settled, released atomic.Int64
		var running sync.WaitGroup
		for range 5 {
			running.Go(func() {
				if f.Settle(f.ctx, f.org, id, 300) == nil {
					settled.Add(1)
				}
			})
			running.Go(func() {
				if f.Release(f.ctx, f.org, id) == nil {
					released.Add(1)
				}
			})
		}
		running.Wait()
		// The winner's repeats succeed too.
		if settled.Load()+released.Load() != 5 || settled.Load()*released.Load() != 0 {
			t.Fatalf("settled %d times and released %d times, want 5 of one", settled.Load(), released.Load())
		}
	}
	f.wantNoDrift(t)
}

// wantNoDrift checks every usage row against the reservations it counts.
func (f fixture) wantNoDrift(t *testing.T) {
	t.Helper()
	err := orgdb.Transaction(f.ctx, f.org, func(ctx context.Context) error {
		drift, err := db.SelectOne[int64](ctx, `
			select count(*) from budget_usage u
			cross join lateral (
				select coalesce(sum(max_charge_micro) filter (where state = 'reserved'), 0) as reserved,
					coalesce(sum(actual_charge_micro), 0) as spent
				from reservations r
				where r.org_id = u.org_id and r.currency = u.currency and r.period_start = u.period_start
					and (u.api_key_id is null or r.api_key_id = u.api_key_id)
			) held
			where u.reserved_micro <> held.reserved or u.spent_micro <> held.spent`)
		if err == nil && drift != 0 {
			t.Errorf("%d usage rows differ from their reservations", drift)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
