package relay_test

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/internal/accounts"
	"app/internal/catalog"
	"app/internal/relay"
	"app/tests"
)

const (
	providerID = "test-provider-a"
	fakeSecret = "synthetic+/=&<"
)

type fakeCredentials struct {
	id  int64
	err error
}

func (f fakeCredentials) ProviderKey(context.Context, int64, string) (relay.Credential, error) {
	return relay.Credential{ID: f.id, Revision: 7, Secret: []byte(fakeSecret)}, f.err
}

func fixture(t *testing.T) (*laraveltest.Client, relay.ForwardRequest, fakeCredentials) {
	t.Helper()
	client := tests.New(t)
	ctx := client.Context()
	user, org := tests.VerifiedUser(t, client)
	svc := tests.Accounts(t)
	_, apiID, err := svc.CreateKey(ctx, org, user.ID, "relay test", nil)
	if err != nil {
		t.Fatal(err)
	}
	id, err := svc.PutProviderKey(ctx, org, accounts.Actor{UserID: user.ID, Role: accounts.RoleOwner}, providerID, []byte(fakeSecret))
	if err != nil {
		t.Fatal(err)
	}
	req := relay.ForwardRequest{OrgID: org, APIKeyID: apiID, ProviderID: providerID, ToolID: "search", Args: []byte(`{"name":"test item"}`)}
	return client, req, fakeCredentials{id: id}
}

func provider() catalog.Provider {
	minimum, maximum := int64(1), int64(10)
	return catalog.Provider{
		ID:       providerID,
		Approval: catalog.Approval{BYOK: catalog.BYOKAllowed, BYOKEvidence: "test", ReviewedAt: "2026-12-21"},
		Auth:     catalog.Auth{Type: catalog.AuthQuery, Name: "api_key"},
		Tools: []catalog.Tool{{
			ID: "search", Path: "/items/{name}", Method: catalog.MethodGET, Timeout: 3 * time.Second, Guard: catalog.GuardScan,
			Params: []catalog.Param{
				{Name: "name", Type: catalog.ParamString, Required: true},
				{Name: "limit", Type: catalog.ParamInteger, Min: &minimum, Max: &maximum, Default: int64(5)},
				{Name: "enabled", Type: catalog.ParamBoolean, Default: false},
			},
			Pricing: catalog.Pricing{
				Currency: catalog.CurrencyEUR, VerifiedAt: "2026-12-21",
				Cost:  []catalog.PriceLine{{Name: "cost", AmountMicro: 1}},
				Price: []catalog.PriceLine{{Name: "results", AmountMicro: 10, Units: &catalog.Units{Param: "limit", Response: "results", Per: 1}}},
			},
		}},
	}
}

func server(t *testing.T, p catalog.Provider, cred fakeCredentials, handler http.HandlerFunc) (*relay.Service, *httptest.Server) {
	t.Helper()
	upstream := httptest.NewTLSServer(handler)
	t.Cleanup(upstream.Close)
	p.BaseURL = upstream.URL + "/v1"
	svc := relay.New([]catalog.Provider{p}, cred)
	svc.TrustRoots(p.ID, upstream.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs)
	return svc, upstream
}

func TestForwardAuthAndEchoes(t *testing.T) {
	for _, auth := range []catalog.Auth{
		{Type: catalog.AuthBearer}, {Type: catalog.AuthHeader, Name: "X-Api-Key"}, {Type: catalog.AuthQuery, Name: "api_key"},
	} {
		t.Run(string(auth.Type), func(t *testing.T) {
			client, req, cred := fixture(t)
			p := provider()
			p.Auth = auth
			encoded, err := json.Marshal(fakeSecret)
			if err != nil {
				t.Fatal(err)
			}
			forms := []string{fakeSecret, url.QueryEscape(fakeSecret), url.PathEscape(fakeSecret), string(encoded[1 : len(encoded)-1])}
			echo := strings.Join(forms, " ")
			// A second TLS server lets the test catch even cross-origin redirects.
			target := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				t.Error("followed provider redirect")
			}))
			t.Cleanup(target.Close)
			svc, _ := server(t, p, cred, func(w http.ResponseWriter, r *http.Request) {
				query := r.URL.Query()
				headers := map[string][]string{
					"Authorization": r.Header.Values("Authorization"), "X-Api-Key": r.Header.Values("X-Api-Key"), "api_key": query["api_key"],
				}
				want := map[string][]string{"Authorization": nil, "X-Api-Key": nil, "api_key": nil}
				switch auth.Type {
				case catalog.AuthBearer:
					want["Authorization"] = []string{"Bearer " + fakeSecret}
				case catalog.AuthHeader:
					want["X-Api-Key"] = []string{fakeSecret}
				case catalog.AuthQuery:
					want["api_key"] = []string{fakeSecret}
				}
				if !maps.EqualFunc(headers, want, slices.Equal[[]string]) {
					t.Error("credential sent in the wrong place or more than once")
				}
				delete(query, "api_key")
				if r.Method != "GET" || r.URL.EscapedPath() != "/v1/items/test%20item" || query.Encode() != "enabled=false&limit=5" || r.Header.Get("Accept") != "" {
					t.Error("unexpected GET request")
				}
				w.Header().Set("Connection", "Keep-Alive, X-Remove")
				w.Header().Set("Keep-Alive", "timeout=10")
				w.Header().Set("X-Remove", "private")
				w.Header().Set("Set-Cookie", "foo=bar")
				w.Header().Set("X-AR-Guard", "forged")
				w.Header().Set("X-AR-Extra", "forged")
				w.Header().Set("X-Echo", echo)
				w.Header().Set("Location", target.URL+"/?key="+strings.Join(forms, "&key="))
				w.WriteHeader(http.StatusFound)
				_, _ = io.WriteString(w, echo)
			})
			got, err := svc.Forward(client.Context(), req)
			if err != nil || got.Status != http.StatusFound {
				t.Fatalf("status = %d, err = %v", got.Status, err)
			}
			redacted := strings.TrimSpace(strings.Repeat("[REDACTED] ", len(forms)))
			if string(got.Body) != redacted || got.Header.Get("X-Echo") != redacted ||
				got.Header.Get("Location") != target.URL+"/?key="+strings.Join([]string{"[REDACTED]", "[REDACTED]", "[REDACTED]", "[REDACTED]"}, "&key=") {
				t.Error("response echo was not scrubbed as expected")
			}
			for _, name := range []string{"Connection", "Keep-Alive", "X-Remove", "Set-Cookie", "X-AR-Extra", "Content-Length"} {
				if got.Header.Get(name) != "" {
					t.Errorf("forwarded header %s", name)
				}
			}
			if got.Header.Get("X-AR-Guard") != "unscanned" || got.Header.Get("X-AR-Credential") != "own" {
				t.Error("missing relay headers")
			}
		})
	}
}

func TestForwardPOSTAndMetering(t *testing.T) {
	client, req, cred := fixture(t)
	ctx := client.Context()
	_, other := tests.VerifiedUser(t, client)
	tests.InOrg(t, ctx, other)
	p := provider()
	p.Tools[0].Method = catalog.MethodPOST
	p.Tools[0].Guard = catalog.GuardSkip
	req.Args = []byte(`{  "name" : "test item", "limit" : 8  }`)
	for _, tc := range []struct {
		status int
		body   string
		actual *int64
	}{
		{http.StatusOK, `{"results":["a","b"]}`, new(int64(20))},
		{http.StatusBadRequest, `{"results":[]}`, new(int64(0))},
		{http.StatusServiceUnavailable, "unpriced", nil},
	} {
		svc, _ := server(t, p, cred, func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(r.Body)
			if err != nil || string(body) != `{"enabled":false,"limit":8}` || r.Header.Get("Content-Type") != "application/json" || r.Method != "POST" {
				t.Error("unexpected POST request")
			}
			w.WriteHeader(tc.status)
			_, _ = io.WriteString(w, tc.body)
		})
		got, err := svc.Forward(ctx, req)
		if err != nil || got.Status != tc.status || string(got.Body) != tc.body || got.Header.Get("X-AR-Guard") != "unscanned" {
			t.Fatalf("status = %d, err = %v", got.Status, err)
		}
		// Forward must restore the previous org setting even on success.
		assertCount(t, ctx, 0)
		tests.InOrg(t, ctx, req.OrgID)
		assertMetering(t, ctx, got.CallID, req, p.Tools[0], cred.id, tc.status, tc.actual)
		tests.InOrg(t, ctx, other)
	}
}

func assertMetering(t *testing.T, ctx context.Context, callID int64, req relay.ForwardRequest, tool catalog.Tool, providerKey int64, status int, actual *int64) {
	t.Helper()
	var row struct {
		OrgID              int64
		APIKeyID           int64
		ProviderID         string
		ToolID             string
		CredentialSource   string
		ProviderKeyID      int64
		CredentialRevision int64
		Outcome            string
		ProviderStatus     int
		DurationMS         int64
		Currency           string
		PricingVerifiedAt  string
		PriceLines         string
		MaxChargeMicro     int64
		ActualChargeMicro  *int64
		GuardScanned       bool
		GuardAction        string
		GuardScore         *float64
	}
	err := db.SelectOneInto(ctx, &row, "select org_id, api_key_id, provider_id, tool_id, credential_source, provider_key_id, credential_revision, outcome, provider_status, duration_ms, currency, pricing_verified_at, price_lines::text, max_charge_micro, actual_charge_micro, guard_scanned, guard_action, guard_score from calls where id = ?", callID)
	if err != nil {
		t.Fatal(err)
	}
	var lines []catalog.PriceLine
	if err := json.Unmarshal([]byte(row.PriceLines), &lines); err != nil {
		t.Fatal(err)
	}
	if row.OrgID != req.OrgID || row.APIKeyID != req.APIKeyID || row.ProviderID != req.ProviderID || row.ToolID != req.ToolID ||
		row.CredentialSource != "own" || row.ProviderKeyID != providerKey || row.CredentialRevision != 7 ||
		row.Outcome != "completed" || row.ProviderStatus != status || row.DurationMS < 0 ||
		row.Currency != string(tool.Pricing.Currency) || row.PricingVerifiedAt != tool.Pricing.VerifiedAt ||
		!reflect.DeepEqual(lines, tool.Pricing.Price) || row.MaxChargeMicro != 80 || !reflect.DeepEqual(row.ActualChargeMicro, actual) ||
		row.GuardScanned || row.GuardAction != "pass" || row.GuardScore != nil {
		t.Errorf("wrong call row: %+v", row)
	}
}

func assertCount(t *testing.T, ctx context.Context, want int64) {
	t.Helper()
	got, err := db.SelectOne[int64](ctx, "select count(*) from calls")
	if err != nil || got != want {
		t.Fatalf("call count = %d, want %d, err = %v", got, want, err)
	}
}

func TestForwardRefusesBeforeCalling(t *testing.T) {
	client, req, cred := fixture(t)
	ctx := client.Context()
	tests.InOrg(t, ctx, req.OrgID)
	for _, tc := range []struct {
		name string
		args string
		want error
	}{
		{"unknown parameter", `{"name":"test","extra":true}`, relay.ErrInvalidArgs},
		{"duplicate parameter", `{"name":"a","name":"b"}`, relay.ErrInvalidArgs},
		{"invalid parameter", `{"name":"a","limit":11}`, relay.ErrInvalidArgs},
		{"invalid path", `{"name":"a/b"}`, relay.ErrInvalidArgs},
		{"missing tool", "", relay.ErrToolNotFound},
		{"unapproved provider", "", relay.ErrToolNotFound},
		{"unpriced", "", relay.ErrUnpriced},
		{"no credential", "", relay.ErrCredentialRequired},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, req, cred := provider(), req, cred
			switch tc.name {
			case "missing tool":
				req.ToolID = "unknown"
			case "unapproved provider":
				p.Approval.BYOK = catalog.BYOKDenied
			case "unpriced":
				p.Tools[0].Pricing.Price = nil
			case "no credential":
				cred.err = relay.ErrNoCredential
			}
			if tc.args != "" {
				req.Args = []byte(tc.args)
			}
			svc, _ := server(t, p, cred, func(http.ResponseWriter, *http.Request) {
				t.Error("provider called after failed preflight")
			})
			_, err := svc.Forward(ctx, req)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
			if errors.Is(tc.want, relay.ErrInvalidArgs) {
				detail, ok := errors.AsType[*relay.InvalidArgsError](err)
				if !ok || detail.Detail == "" || strings.HasPrefix(detail.Detail, "catalog:") {
					t.Fatalf("expected validation detail, got %v", err)
				}
			}
			assertCount(t, ctx, 0)
		})
	}
}

func TestForwardFailedAttemptsAreMetered(t *testing.T) {
	for _, tc := range []struct {
		outcome string
		want    error
	}{
		{"timeout", relay.ErrProviderTimeout},
		{"unreachable", relay.ErrProviderUnreachable},
		{"canceled", relay.ErrCanceled},
		{"too_large", relay.ErrResponseTooLarge},
		{"body_timeout", relay.ErrProviderTimeout},
	} {
		t.Run(tc.outcome, func(t *testing.T) {
			client, req, cred := fixture(t)
			ctx, cancel := context.WithCancel(client.Context())
			defer cancel()
			p := provider()
			if tc.outcome == "timeout" || tc.outcome == "body_timeout" {
				p.Tools[0].Timeout = 150 * time.Millisecond
			}
			svc, upstream := server(t, p, cred, func(w http.ResponseWriter, r *http.Request) {
				switch tc.outcome {
				case "timeout":
					<-r.Context().Done()
				case "body_timeout":
					_, _ = io.WriteString(w, "partial")
					if err := http.NewResponseController(w).Flush(); err != nil {
						t.Error(err)
					}
					<-r.Context().Done()
				case "canceled":
					cancel()
				case "too_large":
					_, _ = io.WriteString(w, "one byte over")
				default:
					t.Error("unexpected provider request")
				}
			})
			if tc.outcome == "unreachable" {
				upstream.Close()
			}
			relay.SetResponseCap(svc, 12)
			got, err := svc.Forward(ctx, req)
			if !errors.Is(err, tc.want) || got.Body != nil || got.CallID != 0 {
				t.Fatalf("failed attempt returned a result or wrong error: %v", err)
			}
			for _, formatted := range []string{fmt.Sprintf("%v", err), fmt.Sprintf("%+v", err)} {
				for _, forbidden := range []string{upstream.URL, fakeSecret, url.QueryEscape(fakeSecret), "api_key", "limit=5"} {
					if strings.Contains(formatted, forbidden) {
						t.Error("failed attempt leaked URL or query")
					}
				}
			}
			auditCtx := client.Context()
			tests.InOrg(t, auditCtx, req.OrgID)
			assertCount(t, auditCtx, 1)
			wantOutcome := strings.TrimPrefix(tc.outcome, "body_")
			outcome, err := db.SelectOne[string](auditCtx, "select outcome from calls where actual_charge_micro is null")
			if err != nil || outcome != wantOutcome {
				t.Fatalf("outcome = %q, want %q, err = %v", outcome, wantOutcome, err)
			}
		})
	}
}

func TestForwardHidesResultIfInsertFails(t *testing.T) {
	client, req, cred := fixture(t)
	ctx := client.Context()
	req.APIKeyID = -1
	svc, _ := server(t, provider(), cred, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"results":[]}`)
	})
	got, err := svc.Forward(ctx, req)
	if err == nil || got.Body != nil || got.Status != 0 || got.CallID != 0 {
		t.Fatal("returned an unmetered result")
	}
	tests.InOrg(t, ctx, req.OrgID)
	assertCount(t, ctx, 0)
}

func TestForwardConcurrent(t *testing.T) {
	client, req, cred := fixture(t)
	ctx := client.Context()
	var requests atomic.Int64
	svc, _ := server(t, provider(), cred, func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		_, _ = io.WriteString(w, `{"results":[]}`)
	})
	// One test transaction exercises parallel forwarding. Concurrency on
	// committed rows waits for the multi-connection helper in AGENTS.md.
	var running sync.WaitGroup
	for range 20 {
		running.Go(func() {
			got, err := svc.Forward(db.Concurrent(ctx), req)
			if err != nil || got.CallID == 0 {
				t.Errorf("concurrent call failed: %v", err)
			}
		})
	}
	running.Wait()
	tests.InOrg(t, ctx, req.OrgID)
	assertCount(t, ctx, 20)
	if requests.Load() != 20 {
		t.Errorf("provider got %d calls, want 20", requests.Load())
	}
}

func TestCallEnumsMatchChecks(t *testing.T) {
	client := tests.New(t)
	for constraint, want := range relay.CallEnumValues() {
		def, err := db.SelectOne[string](client.Context(), "select pg_get_constraintdef(oid) from pg_constraint where conrelid = 'calls'::regclass and conname = ?", constraint)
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

func TestForwardRejectsUndecodedResponse(t *testing.T) {
	for _, encodings := range [][]string{
		{"deflate"},
		{"Identity, DeFlAtE"},
		{"identity", "deflate"},
	} {
		t.Run(strings.Join(encodings, "/"), func(t *testing.T) {
			client, req, cred := fixture(t)
			svc, _ := server(t, provider(), cred, func(w http.ResponseWriter, r *http.Request) {
				var compressed bytes.Buffer
				zw := zlib.NewWriter(&compressed)
				_, _ = io.WriteString(zw, `{"results":[],"echo":"`+r.URL.Query().Get("api_key")+`"}`)
				if err := zw.Close(); err != nil {
					t.Error(err)
				}
				for _, encoding := range encodings {
					w.Header().Add("Content-Encoding", encoding)
				}
				w.WriteHeader(http.StatusAccepted)
				_, _ = w.Write(compressed.Bytes())
			})
			ctx := client.Context()
			resp, err := svc.Forward(ctx, req)
			if !errors.Is(err, relay.ErrResponseUndecodable) || resp.Body != nil || resp.Header != nil || resp.CallID != 0 {
				t.Fatalf("undecodable response returned a result or wrong error: %v", err)
			}
			tests.InOrg(t, ctx, req.OrgID)
			assertCount(t, ctx, 1)
			outcome, err := db.SelectOne[string](ctx, "select outcome from calls where actual_charge_micro is null and provider_status = ?", http.StatusAccepted)
			if err != nil || outcome != "undecodable" {
				t.Fatalf("outcome = %q, want undecodable with provider status and no charge, err = %v", outcome, err)
			}
		})
	}
}

func TestForwardScrubsGzipEcho(t *testing.T) {
	client, req, cred := fixture(t)
	svc, _ := server(t, provider(), cred, func(w http.ResponseWriter, r *http.Request) {
		var b bytes.Buffer
		zw := gzip.NewWriter(&b)
		_, _ = zw.Write([]byte(`{"results":[],"echo":"` + r.URL.Query().Get("api_key") + `"}`))
		_ = zw.Close()
		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(b.Bytes())
	})
	resp, err := svc.Forward(client.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if string(resp.Body) != `{"results":[],"echo":"[REDACTED]"}` || resp.Header.Get("Content-Encoding") != "" {
		t.Errorf("gzip: body=%s ce=%q", resp.Body, resp.Header.Get("Content-Encoding"))
	}
}

func TestForwardScrubsLowercasePercentEscapes(t *testing.T) {
	client, req, cred := fixture(t)
	svc, _ := server(t, provider(), cred, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Encoding", "IDENTITY, identity")
		w.Header().Add("Content-Encoding", "IdEnTiTy")
		w.Header().Set("X-Echo", "synthetic%2b%2f%3d%26%3c")
		_, _ = w.Write([]byte(`{"results":[],"echo":"synthetic%2b%2f%3d%26%3c"}`))
	})
	resp, err := svc.Forward(client.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if string(resp.Body) != `{"results":[],"echo":"[REDACTED]"}` || resp.Header.Get("X-Echo") != "[REDACTED]" {
		t.Error("lowercase percent escapes were not scrubbed")
	}
}

func TestForwardCallRowsHiddenFromOtherOrg(t *testing.T) {
	client, req, cred := fixture(t)
	svc, _ := server(t, provider(), cred, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"results":[]}`))
	})
	resp, err := svc.Forward(client.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	ctx := client.Context()
	tests.InOrg(t, ctx, req.OrgID+999)
	n, err := db.SelectOne[int64](ctx, "select count(*) from calls where id = ?", resp.CallID)
	if err != nil || n != 0 {
		t.Errorf("other org sees call row: n=%d err=%v", n, err)
	}
	tests.InOrg(t, ctx, req.OrgID)
	n, err = db.SelectOne[int64](ctx, "select count(*) from calls where id = ?", resp.CallID)
	if err != nil || n != 1 {
		t.Errorf("own org can't see its row: n=%d err=%v", n, err)
	}
}
