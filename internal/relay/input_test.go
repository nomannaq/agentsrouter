package relay_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"testing"

	"go.laravel.com/db"

	"app/internal/catalog"
	"app/internal/relay"
	"app/tests"
)

// inputScreener answers what ScreenInput does, and cleans no results.
type inputScreener struct {
	noSecrets
	screen func(orgID int64, args []byte) relay.InputScreening
}

func (s inputScreener) ScreenInput(_ context.Context, orgID int64, args []byte) relay.InputScreening {
	return s.screen(orgID, args)
}

func TestForwardRefusesASecretInTheInput(t *testing.T) {
	client, req, cred := fixture(t)
	credentials := ruledCredentials{cred, t, func(context.Context, int64, int64, catalog.Tool, catalog.Args) error { return nil }}
	svc, _ := serverWithLimit(t, provider(), credentials, 1, func(http.ResponseWriter, *http.Request) {
		t.Error("the provider was called")
	})
	relay.SetScreener(svc, inputScreener{screen: func(orgID int64, args []byte) relay.InputScreening {
		if orgID != req.OrgID || !json.Valid(args) {
			t.Errorf("asked about org %d and %s", orgID, args)
		}
		return relay.InputScreening{Refuse: true, Findings: []relay.Finding{
			{Rule: "a-key", Confidence: "high", Place: "/query"}, {Rule: "a-guess", Confidence: "medium", Place: "/query"},
		}}
	}})
	ctx := client.Context()
	_, err := svc.Forward(ctx, req)
	refused, ok := errors.AsType[*relay.SecretInInputError](err)
	if !ok || !errors.Is(err, relay.ErrSecretInInput) || refused.Rule != "a-key" || refused.Place != "/query" {
		t.Fatalf("error = %v (%+v), want the first secret", err, refused)
	}
	assertRefused(t, ctx, svc, req, err, "secret_in_input")
	wantUsed(t, client, req.OrgID, 0, 0)

	found, err := svc.Findings(ctx, req.OrgID)
	if err != nil || len(found) != 2 {
		t.Fatalf("got %+v and error %v, want 2 findings", found, err)
	}
	for _, f := range found {
		if !f.InInput || !f.Removed || f.Place != "/query" {
			t.Errorf("got %+v, want it in the input of a refused call", f)
		}
	}
	_, other := tests.VerifiedUser(t, client)
	if found, err := svc.Findings(ctx, other); err != nil || len(found) != 0 {
		t.Errorf("another org got %v and error %v, want nothing", found, err)
	}
}

func TestForwardSendsADoubtfulInput(t *testing.T) {
	client, req, cred := fixture(t)
	svc, _ := server(t, provider(), cred, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"results":[]}`)
	})
	relay.SetScreener(svc, inputScreener{screen: func(int64, []byte) relay.InputScreening {
		return relay.InputScreening{Finished: true, Findings: []relay.Finding{{Rule: "a-guess", Confidence: "medium", Place: "/query", Removed: true}}}
	}})
	resp, err := svc.Forward(client.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	tests.InOrg(t, client.Context(), req.OrgID)
	client.AssertDatabaseHas("call_findings", db.Values{"call_id": resp.CallID, "rule": "a-guess", "in_input": true, "removed": false})
}

func TestForwardRefusesAnInputThatWasNotChecked(t *testing.T) {
	client, req, cred := fixture(t)
	svc, _ := server(t, provider(), cred, func(http.ResponseWriter, *http.Request) {
		t.Error("the provider was called")
	})
	ctx, cancel := context.WithCancel(client.Context())
	defer cancel()
	leave := false
	relay.SetScreener(svc, inputScreener{screen: func(int64, []byte) relay.InputScreening {
		if leave {
			cancel()
		}
		return relay.InputScreening{}
	}})
	if _, err := svc.Forward(ctx, req); !errors.Is(err, relay.ErrBusy) {
		t.Errorf("error = %v, want ErrBusy", err)
	}
	leave = true
	if _, err := svc.Forward(ctx, req); !errors.Is(err, relay.ErrCanceled) {
		t.Errorf("the agent hung up: error = %v, want ErrCanceled", err)
	}
	wantUsed(t, client, req.OrgID, 0, 0)
	tests.InOrg(t, client.Context(), req.OrgID)
	client.AssertDatabaseCount("calls", 0)
}
