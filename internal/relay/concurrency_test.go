package relay_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/internal/catalog"
	"app/internal/relay"
)

type lookupFunc func(context.Context, int64, string) (relay.Credential, error)

func (lookupFunc) Allow(context.Context, int64, int64, catalog.Tool, catalog.Args) error { return nil }

func (lookupFunc) ReportUse(context.Context, int64, relay.Credential, catalog.KeyStatus) error {
	return nil
}

func (f lookupFunc) Credential(ctx context.Context, orgID, _ int64, provider catalog.Provider) (relay.Credential, error) {
	return f(ctx, orgID, provider.ID)
}

func TestForwardConcurrencyLimit(t *testing.T) {
	client, req, cred := fixture(t)
	ctx, cancel := context.WithTimeout(client.Context(), 5*time.Second)
	defer cancel()
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	var requests atomic.Int64
	p := provider()
	p.Tools[0].Timeout = 5 * time.Second
	svc, _ := serverWithLimit(t, p, cred, 2, func(w http.ResponseWriter, _ *http.Request) {
		if requests.Add(1) <= 2 {
			started <- struct{}{}
			<-release
		}
		_, _ = io.WriteString(w, `{"results":[]}`)
	})
	svc.SetOrgCalls(3)
	const slotWait = 30 * time.Millisecond
	svc.SetTestTimeouts(slotWait, 2*time.Second)
	var running sync.WaitGroup
	defer running.Wait()
	defer unblock()
	for range 2 {
		running.Go(func() {
			if got, err := svc.Forward(db.Concurrent(ctx), req); err != nil || got.CallID == 0 {
				t.Errorf("held call CallID = %d, error = %v", got.CallID, err)
			}
		})
	}
	for range 2 {
		select {
		case <-started:
		case <-ctx.Done():
			t.Fatal("provider did not receive both held calls")
		}
	}
	start := time.Now()
	if _, err := svc.Forward(ctx, req); !errors.Is(err, relay.ErrBusy) {
		t.Errorf("third call error = %v, want ErrBusy", err)
	}
	if elapsed := time.Since(start); elapsed < slotWait/2 || elapsed > time.Second {
		t.Errorf("slot wait = %v, want about %v", elapsed, slotWait)
	}
	if got := requests.Load(); got != 2 {
		t.Errorf("provider requests while slots are full = %d, want 2", got)
	}
	unblock()
	running.Wait()
	if got, err := svc.Forward(ctx, req); err != nil || got.CallID == 0 {
		t.Errorf("fourth call CallID = %d, error = %v", got.CallID, err)
	}
}

// An org that uses up its share is refused, while another org still gets through.
func TestForwardOrgLimit(t *testing.T) {
	client, req, cred := fixture(t)
	ctx, cancel := context.WithTimeout(client.Context(), 5*time.Second)
	defer cancel()
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	p := provider()
	p.Tools[0].Timeout = 5 * time.Second
	svc, _ := serverWithLimit(t, p, cred, 8, func(w http.ResponseWriter, _ *http.Request) {
		started <- struct{}{}
		<-release
		_, _ = io.WriteString(w, `{"results":[]}`)
	})
	svc.SetTestTimeouts(30*time.Millisecond, 2*time.Second)
	var running sync.WaitGroup
	defer running.Wait()
	defer unblock()
	for range 2 {
		running.Go(func() {
			if _, err := svc.Forward(db.Concurrent(ctx), req); err != nil {
				t.Errorf("held call error = %v", err)
			}
		})
	}
	for range 2 {
		select {
		case <-started:
		case <-ctx.Done():
			t.Fatal("provider did not receive both held calls")
		}
	}

	if _, err := svc.Forward(ctx, req); !errors.Is(err, relay.ErrTooManyCalls) {
		t.Errorf("third call error = %v, want ErrTooManyCalls", err)
	}
	other := req
	other.OrgID++
	// It has no key, so passing the slots means failing on the credential.
	if _, err := svc.Forward(ctx, other); err == nil || errors.Is(err, relay.ErrTooManyCalls) || errors.Is(err, relay.ErrBusy) {
		t.Errorf("another org's call error = %v, want one from after the slots", err)
	}

	unblock()
	running.Wait()
	if _, err := svc.Forward(ctx, req); err != nil {
		t.Errorf("call after the others ended: %v", err)
	}
}

func TestForwardReleasesSlotOnError(t *testing.T) {
	client, req, cred := fixture(t)
	var lookups int
	credentials := lookupFunc(func(ctx context.Context, orgID int64, _ string) (relay.Credential, error) {
		lookups++
		if lookups == 1 {
			return relay.Credential{}, relay.ErrNoCredential
		}
		return cred.Credential(ctx, orgID, 0, catalog.Provider{})
	})
	svc, _ := serverWithLimit(t, provider(), credentials, 1, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"results":[]}`)
	})
	if _, err := svc.Forward(client.Context(), req); !errors.Is(err, relay.ErrCredentialRequired) {
		t.Errorf("first call error = %v, want ErrCredentialRequired", err)
	}
	if got, err := svc.Forward(client.Context(), req); err != nil || got.CallID == 0 {
		t.Errorf("second call CallID = %d, error = %v", got.CallID, err)
	}
}

type observedCancellation struct {
	context.Context
	observe func()
}

func (c observedCancellation) Done() <-chan struct{} {
	c.observe()
	return c.Context.Done()
}

func TestForwardCanceledWhileWaitingForSlot(t *testing.T) {
	client, req, cred := fixture(t)
	ctx, cancel := context.WithTimeout(client.Context(), 5*time.Second)
	defer cancel()
	started := make(chan struct{})
	release := make(chan struct{})
	p := provider()
	p.Tools[0].Timeout = 5 * time.Second
	svc, _ := serverWithLimit(t, p, cred, 1, func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		_, _ = io.WriteString(w, `{"results":[]}`)
	})
	svc.SetTestTimeouts(2*time.Second, 2*time.Second)
	var running sync.WaitGroup
	defer running.Wait()
	defer close(release)
	running.Go(func() {
		if _, err := svc.Forward(ctx, req); err != nil {
			t.Errorf("held call error = %v", err)
		}
	})
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("provider did not receive the held call")
	}
	waitCtx, cancelWait := context.WithCancel(ctx)
	defer cancelWait()
	waiting := make(chan struct{})
	result := make(chan error, 1)
	running.Go(func() {
		// The wrapper inherits waitCtx and signals when the slot wait reads Done.
		observed := observedCancellation{waitCtx, sync.OnceFunc(func() { close(waiting) })}
		_, err := svc.Forward(observed, req) //nolint:contextcheck // observed embeds the caller's context.
		result <- err
	})
	select {
	case <-waiting:
	case <-ctx.Done():
		t.Fatal("second call did not wait for a slot")
	}
	cancelWait()
	if err := <-result; !errors.Is(err, relay.ErrCanceled) {
		t.Errorf("waiting call error = %v, want ErrCanceled", err)
	}
}

func TestForwardCredentialLookupDeadline(t *testing.T) {
	client, req, _ := fixture(t)
	ctx, cancel := context.WithTimeout(client.Context(), 3*time.Second)
	defer cancel()
	credentials := lookupFunc(func(ctx context.Context, _ int64, _ string) (relay.Credential, error) {
		<-ctx.Done()
		return relay.Credential{}, ctx.Err()
	})
	svc, _ := serverWithLimit(t, provider(), credentials, 1, func(http.ResponseWriter, *http.Request) {
		t.Error("provider received a request after credential lookup timed out")
	})
	svc.SetTestTimeouts(250*time.Millisecond, 20*time.Millisecond)
	start := time.Now()
	if _, err := svc.Forward(ctx, req); !errors.Is(err, relay.ErrBusy) {
		t.Errorf("credential lookup error = %v, want ErrBusy", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("credential lookup took %v, want less than 1s", elapsed)
	}
}

func TestForwardCallInsertDeadline(t *testing.T) {
	client, req, cred := fixture(t)
	var requests atomic.Int64
	budgets := stubBudgets{reserve: func(context.Context, relay.ReserveRequest) (int64, error) { return 1, nil }}
	svc, _ := serverWithBudgets(t, provider(), cred, budgets, 1, func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		_, _ = io.WriteString(w, `{"results":[]}`)
	})
	// The fake credential and budget return immediately even with an expired context.
	svc.SetTestTimeouts(250*time.Millisecond, 0)
	got, err := svc.Forward(client.Context(), req)
	if !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, relay.ErrBusy) || !strings.Contains(err.Error(), "record call") {
		t.Errorf("call insert error = %v, want record call deadline error", err)
	}
	if got.CallID != 0 || got.Status != 0 || got.Body != nil || got.Header != nil {
		t.Error("call insert error returned provider result")
	}
	if got := requests.Load(); got != 1 {
		t.Errorf("provider requests = %d, want 1", got)
	}
}

func TestNewRejectsNonpositiveLimit(t *testing.T) {
	for _, limit := range []int{0, -1} {
		func() {
			defer func() {
				if got := recover(); got != "relay: maxCalls must be positive" {
					t.Errorf("New maxCalls %d panic = %v", limit, got)
				}
			}()
			relay.New(nil, nil, nil, nil, limit)
		}()
	}
}
