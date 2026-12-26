package relay_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/internal/relay"
	"app/tests"
)

// screener answers every result with the same screening. An empty body keeps it.
type screener relay.Screening

func (s screener) Screen(_ context.Context, _ int64, _ http.Header, body []byte) relay.Screening {
	if s.Body == nil {
		s.Body = body
	}
	return relay.Screening(s)
}

// ScreenInput lets every call through.
func (screener) ScreenInput(context.Context, int64, []byte) relay.InputScreening {
	return relay.InputScreening{Finished: true}
}

func TestScreening(t *testing.T) {
	const original = `{"results":[1,2],"key":"a-long-secret"}`
	checksums := []string{"ETag", "Digest", "Content-Digest", "Repr-Digest", "Content-MD5"}
	removed := screener{
		// The price is counted from "results", which is gone here.
		Body: []byte(`{"key":"x"}`), Changed: true, Secrets: relay.SecretsRedacted,
		Findings: []relay.Finding{{Rule: "one", Confidence: "high", Place: "/key", Removed: true}, {Rule: "two", Confidence: "medium"}},
	}
	for name, tc := range map[string]struct {
		screener screener
		body     string
		kept     bool
	}{
		"changed":   {removed, `{"key":"x"}`, false},
		"unchanged": {screener{Secrets: relay.SecretsClean}, original, true},
		"unchecked": {screener{Secrets: relay.SecretsUnchecked}, original, true},
	} {
		t.Run(name, func(t *testing.T) {
			client, req, cred := fixture(t)
			svc, _ := server(t, provider(), cred, func(w http.ResponseWriter, r *http.Request) {
				var b bytes.Buffer
				zw := gzip.NewWriter(&b)
				_, _ = zw.Write([]byte(original))
				_ = zw.Close()
				for _, name := range checksums {
					w.Header().Set(name, `"of the original"`)
				}
				w.Header().Set("X-AR-Secrets", "clean, says the provider")
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Content-Encoding", "gzip")
				_, _ = w.Write(b.Bytes())
			})
			relay.SetScreener(svc, tc.screener)
			resp, err := svc.Forward(client.Context(), req)
			if err != nil {
				t.Fatal(err)
			}
			if string(resp.Body) != tc.body {
				t.Errorf("body: got %s, want %s", resp.Body, tc.body)
			}
			if got := resp.Header.Values("X-AR-Secrets"); len(got) != 1 || got[0] != string(tc.screener.Secrets) {
				t.Errorf("X-AR-Secrets: got %q, want %q", got, tc.screener.Secrets)
			}
			for _, name := range []string{"Content-Length", "Content-Encoding"} {
				if got := resp.Header.Get(name); got != "" {
					t.Errorf("%s: got %q, want none", name, got)
				}
			}
			for _, name := range checksums {
				if got := resp.Header.Get(name) != ""; got != tc.kept {
					t.Errorf("%s: kept is %v, want %v", name, got, tc.kept)
				}
			}
			tests.InOrg(t, client.Context(), req.OrgID)
			client.AssertDatabaseHas("calls", db.Values{
				"id": resp.CallID, "secrets_status": string(tc.screener.Secrets), "actual_charge_micro": 20, "guard_action": "pass", "guard_scanned": false,
			})
			client.AssertDatabaseCount("call_findings", len(tc.screener.Findings))
		})
	}
}

func TestGuardIsStoredAndShown(t *testing.T) {
	for name, tc := range map[string]struct {
		guard   relay.Guard
		header  string
		action  string
		scanned bool
		score   any
	}{
		"clean":           {relay.Guard{Status: relay.GuardClean, Score: 0.25, Whole: true}, "clean", "pass", true, 0.25},
		"flagged":         {relay.Guard{Status: relay.GuardFlagged, Score: 1, Whole: true}, "flagged", "annotate", true, 1.0},
		"flagged in part": {relay.Guard{Status: relay.GuardFlagged, Score: 1}, "flagged", "annotate", false, 1.0},
		"unscanned":       {relay.Guard{Status: relay.GuardUnscanned, Score: 0.5}, "unscanned", "pass", false, nil},
		"not said":        {relay.Guard{}, "unscanned", "pass", false, nil},
	} {
		t.Run(name, func(t *testing.T) {
			client, req, cred := fixture(t)
			svc, _ := server(t, provider(), cred, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-AR-Guard", "clean, says the provider")
				_, _ = w.Write([]byte(`{"results":[]}`))
			})
			relay.SetScreener(svc, screener{Secrets: relay.SecretsClean, Guard: tc.guard})
			resp, err := svc.Forward(client.Context(), req)
			if err != nil {
				t.Fatal(err)
			}
			if got := resp.Header.Values("X-AR-Guard"); len(got) != 1 || got[0] != tc.header {
				t.Errorf("X-AR-Guard: got %q, want %q", got, tc.header)
			}
			call, _, err := svc.Call(client.Context(), req.OrgID, resp.CallID)
			if err != nil || string(call.Guard()) != tc.header {
				t.Errorf("in Activity: got %q and error %v, want %q", call.Guard(), err, tc.header)
			}
			tests.InOrg(t, client.Context(), req.OrgID)
			client.AssertDatabaseHas("calls", db.Values{"id": resp.CallID, "guard_action": tc.action, "guard_scanned": tc.scanned, "guard_score": tc.score})
		})
	}
}

func TestFlaggedResultsAreListedApart(t *testing.T) {
	client, req, cred := fixture(t)
	svc, _ := server(t, provider(), cred, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"results":[]}`))
	})
	relay.SetScreener(svc, screener{Secrets: relay.SecretsClean, Guard: relay.Guard{Status: relay.GuardFlagged, Score: 1}, Findings: []relay.Finding{
		{Rule: "a-key", Confidence: "high", Place: "/a", Removed: true}, {Rule: relay.RuleInjection, Confidence: "medium", Place: "/b"},
	}})
	if _, err := svc.Forward(client.Context(), req); err != nil {
		t.Fatal(err)
	}
	secrets, err := svc.Findings(client.Context(), req.OrgID)
	if err != nil || len(secrets) != 1 || secrets[0].Rule != "a-key" {
		t.Errorf("secrets: got %+v and error %v", secrets, err)
	}
	flagged, err := svc.Flagged(client.Context(), req.OrgID)
	if err != nil || len(flagged) != 1 || flagged[0].Place != "/b" {
		t.Errorf("flagged: got %+v and error %v", flagged, err)
	}
	_, other := tests.VerifiedUser(t, client)
	if flagged, err := svc.Flagged(client.Context(), other); err != nil || len(flagged) != 0 {
		t.Errorf("another org got %v and error %v, want nothing", flagged, err)
	}
}

func TestScrubbedBodiesLoseTheirChecksums(t *testing.T) {
	client, req, cred := fixture(t)
	svc, _ := server(t, provider(), cred, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("ETag", `"a"`)
		_, _ = w.Write([]byte(`{"results":[],"echo":"` + fakeSecret + `"}`))
	})
	resp, err := svc.Forward(client.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if got := resp.Header.Get("ETag"); got != "" {
		t.Errorf("ETag: got %q, want none", got)
	}
}

// Without its findings a call isn't recorded, and then the result isn't given out.
func TestResultIsWithheldWhenFindingsCannotBeSaved(t *testing.T) {
	client, req, cred := fixture(t)
	svc, _ := server(t, provider(), cred, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"results":[]}`))
	})
	relay.SetScreener(svc, screener{Secrets: relay.SecretsClean, Findings: []relay.Finding{{Rule: "x", Confidence: "certain"}}})
	resp, err := svc.Forward(client.Context(), req)
	if err == nil || !strings.Contains(err.Error(), "record call") || resp.Body != nil {
		t.Errorf("got %q and error %v, want no body and a record call error", resp.Body, err)
	}
	tests.InOrg(t, client.Context(), req.OrgID)
	client.AssertDatabaseCount("calls", 0)
}

func TestCallWithoutAResultHasNoStatus(t *testing.T) {
	client, req, cred := fixture(t)
	svc, upstream := server(t, provider(), cred, func(http.ResponseWriter, *http.Request) {})
	upstream.Close()
	if _, err := svc.Forward(client.Context(), req); err == nil {
		t.Fatal("want an error")
	}
	tests.InOrg(t, client.Context(), req.OrgID)
	client.AssertDatabaseHas("calls", db.Values{"outcome": "unreachable", "secrets_status": nil})
}

func TestFindingsStayInTheirOrg(t *testing.T) {
	client, req, cred := fixture(t)
	svc, _ := server(t, provider(), cred, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"results":[]}`))
	})
	relay.SetScreener(svc, screener{Secrets: relay.SecretsRedacted, Findings: []relay.Finding{
		{Rule: "first", Confidence: "high", Place: "/a", Removed: true}, {Rule: "second", Confidence: "medium"},
	}})
	ctx := client.Context()
	var calls []int64
	for range 2 {
		resp, err := svc.Forward(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		calls = append(calls, resp.CallID)
	}
	found, err := svc.Findings(ctx, req.OrgID)
	if err != nil || len(found) != 4 {
		t.Fatalf("got %d findings and error %v, want 4", len(found), err)
	}
	if first := found[0]; first.CallID != calls[1] || first.Rule != "first" || first.Place != "/a" || !first.Removed || first.ProviderID != providerID ||
		first.ToolID != "search" || first.APIKeyID == nil || *first.APIKeyID != req.APIKeyID || first.CreatedAt.IsZero() {
		t.Errorf("newest: got %+v", first)
	}
	if found[1].Rule != "second" || found[1].Removed || found[2].CallID != calls[0] {
		t.Errorf("order: got %+v", found)
	}

	_, other := tests.VerifiedUser(t, client)
	if found, err := svc.Findings(ctx, other); err != nil || len(found) != 0 {
		t.Errorf("another org got %v and error %v, want nothing", found, err)
	}
	// Row-level security holds even for a query without the org.
	tests.InOrg(t, ctx, other)
	client.AssertDatabaseCount("call_findings", 0)
}
