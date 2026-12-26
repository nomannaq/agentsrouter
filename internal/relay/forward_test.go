package relay_test

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"compress/zlib"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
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
	"app/internal/money"
	"app/internal/relay"
	"app/tests"
)

const (
	providerID             = "test-provider-a"
	fakeCredentialRevision = 7
	fakeSecret             = "synthetic+/=&<"
)

type fakeCredentials struct {
	report func(context.Context, int64, relay.Credential, catalog.KeyStatus) error
	id     int64
	err    error
	secret string
}

func (f fakeCredentials) ReportUse(ctx context.Context, orgID int64, cred relay.Credential, status catalog.KeyStatus) error {
	if f.report == nil {
		return nil
	}
	return f.report(ctx, orgID, cred, status)
}

// noSecrets returns every result as it is.
type noSecrets struct{}

func (noSecrets) ScreenInput(context.Context, int64, []byte) relay.InputScreening {
	return relay.InputScreening{Finished: true}
}

func (noSecrets) Screen(_ context.Context, _ int64, _ http.Header, body []byte) relay.Screening {
	return relay.Screening{Body: body, Secrets: relay.SecretsClean}
}

func (fakeCredentials) Allow(context.Context, int64, int64, catalog.Tool, catalog.Args) error {
	return nil
}

func rejectReport(t *testing.T) func(context.Context, int64, relay.Credential, catalog.KeyStatus) error {
	return func(context.Context, int64, relay.Credential, catalog.KeyStatus) error {
		t.Error("reported use without a recorded completed call")
		return nil
	}
}

func (f fakeCredentials) Credential(context.Context, int64, int64, catalog.Provider) (relay.Credential, error) {
	return relay.Credential{ID: f.id, Revision: fakeCredentialRevision, Secret: []byte(cmp.Or(f.secret, fakeSecret))}, f.err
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
				Currency: money.EUR, VerifiedAt: "2026-12-21",
				Cost:  []catalog.PriceLine{{Name: "cost", AmountMicro: 1}},
				Price: []catalog.PriceLine{{Name: "results", AmountMicro: 10, Units: &catalog.Units{Param: "limit", Response: "results", Per: 1}}},
			},
		}},
	}
}

func server(t *testing.T, p catalog.Provider, cred fakeCredentials, handler http.HandlerFunc) (*relay.Service, *httptest.Server) {
	t.Helper()
	return serverWithLimit(t, p, cred, 32, handler)
}

func serverWithLimit(t *testing.T, p catalog.Provider, cred relay.Credentials, maxCalls int, handler http.HandlerFunc) (*relay.Service, *httptest.Server) {
	t.Helper()
	return serverWithBudgets(t, p, cred, tests.RelayBudgets(t), maxCalls, handler)
}

func serverWithBudgets(t *testing.T, p catalog.Provider, cred relay.Credentials, budgets relay.Budgets, maxCalls int, handler http.HandlerFunc) (*relay.Service, *httptest.Server) {
	t.Helper()
	upstream := httptest.NewTLSServer(handler)
	t.Cleanup(upstream.Close)
	p.BaseURL = upstream.URL + "/v1"
	svc := relay.New([]catalog.Provider{p}, cred, budgets, noSecrets{}, maxCalls)
	svc.TrustRoots(p.ID, upstream.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs)
	t.Cleanup(svc.Wait)
	return svc, upstream
}

func TestAFreeToolCountsNothing(t *testing.T) {
	client, req, cred := fixture(t)
	p := provider()
	p.Tools[0].Pricing = catalog.Pricing{Currency: money.EUR, Free: true, VerifiedAt: "2026-12-23", Price: []catalog.PriceLine{}}
	svc, _ := server(t, p, cred, func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "[]") })
	resp, err := svc.Forward(client.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	tests.InOrg(t, client.Context(), req.OrgID)
	call, err := db.SelectOne[struct {
		Lines   string `db:"price_lines"`
		Maximum int64  `db:"max_charge_micro"`
		Counted int64  `db:"counted_micro"`
	}](client.Context(), "select price_lines::text, max_charge_micro, counted_micro from calls where id = ?", resp.CallID)
	if err != nil || call.Lines != "[]" || call.Maximum != 0 || call.Counted != 0 {
		t.Errorf("recorded %+v, %v", call, err)
	}
}

func TestForwardAuthAndEchoes(t *testing.T) {
	for _, auth := range []catalog.Auth{
		{Type: catalog.AuthBearer}, {Type: catalog.AuthAccount}, {Type: catalog.AuthHeader, Name: "X-Api-Key"}, {Type: catalog.AuthQuery, Name: "api_key"},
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
				case catalog.AuthBearer, catalog.AuthAccount:
					want["Authorization"] = []string{"Bearer " + fakeSecret}
				case catalog.AuthHeader:
					want["X-Api-Key"] = []string{fakeSecret}
				case catalog.AuthQuery:
					want["api_key"] = []string{fakeSecret}
				case catalog.AuthBasic:
					t.Error("Basic credentials are covered by TestForwardBasicRedirect")
				}
				if !maps.EqualFunc(headers, want, slices.Equal[[]string]) {
					t.Error("credential sent in the wrong place or more than once")
				}
				delete(query, "api_key")
				if r.Method != http.MethodGet {
					t.Errorf("method: got %q, want %q", r.Method, http.MethodGet)
				}
				if got, want := r.URL.EscapedPath(), "/v1/items/test%20item"; got != want {
					t.Errorf("escaped path: got %q, want %q", got, want)
				}
				if got, want := query.Encode(), "enabled=false&limit=5"; got != want {
					t.Errorf("query: got %q, want %q", got, want)
				}
				if got := r.Header.Get("Accept"); got != "" {
					t.Errorf("Accept: got %q, want empty", got)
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
		{http.StatusInternalServerError, "unpriced", nil},
		{http.StatusServiceUnavailable, "refused", new(int64(0))},
	} {
		svc, _ := server(t, p, cred, func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("read request body: got error %v, want nil", err)
			}
			if got, want := string(body), `{"enabled":false,"limit":8}`; got != want {
				t.Errorf("request body: got %q, want %q", got, want)
			}
			if got, want := r.Header.Get("Content-Type"), "application/json"; got != want {
				t.Errorf("Content-Type: got %q, want %q", got, want)
			}
			if r.Method != http.MethodPost {
				t.Errorf("method: got %q, want %q", r.Method, http.MethodPost)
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

func TestForwardBasicRedirect(t *testing.T) {
	for _, tc := range []struct {
		name, password string
		passwordEcho   string
	}{
		{"long password", "sample?aa?x", "[REDACTED]"},
		{"escaped password", "sample%key", "[REDACTED]"},
		{"short password", "test", "test"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, req, cred := fixture(t)
			const username = "account"
			pair := username + ":" + tc.password
			cred.secret = pair
			p := provider()
			p.Auth = catalog.Auth{Type: catalog.AuthBasic, Secret: catalog.BasicPair}
			p.Tools[0].Fixed = map[string]any{"async": false}
			target := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				t.Error("redirect target received a request")
			}))
			t.Cleanup(target.Close)
			forms := []string{pair}
			for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.URLEncoding, base64.RawStdEncoding, base64.RawURLEncoding} {
				forms = append(forms, enc.EncodeToString([]byte(pair)))
			}
			echo := strings.Join(append(forms, username, tc.password), " ")
			svc, _ := server(t, p, cred, func(w http.ResponseWriter, r *http.Request) {
				user, password, ok := r.BasicAuth()
				if !ok || user != username || password != tc.password || r.URL.Query().Get("async") != "false" {
					t.Error("provider received the wrong credentials or fixed query")
				}
				w.Header().Set("Location", target.URL)
				w.Header().Set("X-Echo", echo)
				w.WriteHeader(http.StatusFound)
				_, _ = io.WriteString(w, echo)
			})
			got, err := svc.Forward(client.Context(), req)
			if err != nil || got.Status != http.StatusFound || got.Header.Get("Location") != target.URL {
				t.Fatalf("status = %d, err = %v", got.Status, err)
			}
			want := strings.Repeat("[REDACTED] ", len(forms)) + username + " " + tc.passwordEcho
			if string(got.Body) != want || got.Header.Get("X-Echo") != want {
				t.Error("Basic credential echoes were not scrubbed as expected")
			}
		})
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
	// The POST fixture requests up to 8 results at 10 micro-EUR each.
	const maxChargeMicro int64 = 10 * 8
	for _, field := range []struct {
		name      string
		got, want any
	}{
		{"org_id", row.OrgID, req.OrgID},
		{"api_key_id", row.APIKeyID, req.APIKeyID},
		{"provider_id", row.ProviderID, req.ProviderID},
		{"tool_id", row.ToolID, req.ToolID},
		{"credential_source", row.CredentialSource, "own"},
		{"provider_key_id", row.ProviderKeyID, providerKey},
		{"credential_revision", row.CredentialRevision, int64(fakeCredentialRevision)},
		{"outcome", row.Outcome, "completed"},
		{"provider_status", row.ProviderStatus, status},
		{"currency", row.Currency, string(tool.Pricing.Currency)},
		{"pricing_verified_at", row.PricingVerifiedAt, tool.Pricing.VerifiedAt},
		{"price_lines", lines, tool.Pricing.Price},
		{"max_charge_micro", row.MaxChargeMicro, maxChargeMicro},
		{"guard_scanned", row.GuardScanned, false},
		{"guard_action", row.GuardAction, "pass"},
	} {
		if !reflect.DeepEqual(field.got, field.want) {
			t.Errorf("%s: got %+v, want %+v", field.name, field.got, field.want)
		}
	}
	if row.DurationMS < 0 {
		t.Errorf("duration_ms: got %d, want nonnegative", row.DurationMS)
	}
	if row.GuardScore != nil {
		t.Errorf("guard_score: got %v, want nil", *row.GuardScore)
	}
	switch {
	case actual == nil && row.ActualChargeMicro != nil:
		t.Errorf("actual_charge_micro: got %d, want nil", *row.ActualChargeMicro)
	case actual != nil && row.ActualChargeMicro == nil:
		t.Errorf("actual_charge_micro: got nil, want %d", *actual)
	case actual != nil && *row.ActualChargeMicro != *actual:
		t.Errorf("actual_charge_micro: got %d, want %d", *row.ActualChargeMicro, *actual)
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
		name  string
		args  string
		want  error
		setup func(*catalog.Provider, *relay.ForwardRequest, *fakeCredentials)
	}{
		{name: "unknown parameter", args: `{"name":"test","extra":true}`, want: relay.ErrInvalidArgs},
		{name: "duplicate parameter", args: `{"name":"a","name":"b"}`, want: relay.ErrInvalidArgs},
		{name: "invalid parameter", args: `{"name":"a","limit":11}`, want: relay.ErrInvalidArgs},
		{name: "invalid path", args: `{"name":"a/b"}`, want: relay.ErrInvalidArgs},
		{
			name: "missing tool",
			want: relay.ErrToolNotFound,
			setup: func(_ *catalog.Provider, req *relay.ForwardRequest, _ *fakeCredentials) {
				req.ToolID = "unknown"
			},
		},
		{
			name: "unapproved provider",
			want: relay.ErrToolNotFound,
			setup: func(p *catalog.Provider, _ *relay.ForwardRequest, _ *fakeCredentials) {
				p.Approval.BYOK = catalog.BYOKDenied
			},
		},
		{
			name: "unpriced",
			want: relay.ErrUnpriced,
			setup: func(p *catalog.Provider, _ *relay.ForwardRequest, _ *fakeCredentials) {
				p.Tools[0].Pricing.Price = nil
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, req, cred := provider(), req, cred
			if tc.setup != nil {
				tc.setup(&p, &req, &cred)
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
			if _, ok := errors.AsType[*relay.CallError](err); ok {
				t.Fatal("preflight error carried a recorded call ID")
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

func TestForwardRequestConstructionErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		args string
		edit func(*catalog.Provider)
		want string
	}{
		{
			name: "invalid URL",
			edit: func(p *catalog.Provider) { p.BaseURL = "https://[invalid" },
			want: "invalid provider URL",
		},
		{
			name: "unsupported method",
			edit: func(p *catalog.Provider) { p.Tools[0].Method = "PATCH" },
			want: "unsupported provider method",
		},
		{
			name: "array in GET query",
			args: `{"name":"item","tags":["test"]}`,
			edit: func(p *catalog.Provider) {
				maxItems := 2
				p.Tools[0].Params = append(p.Tools[0].Params, catalog.Param{
					Name: "tags", Type: catalog.ParamArray, MaxItems: &maxItems,
					Items: &catalog.Param{Type: catalog.ParamString},
				})
			},
			want: `query parameter "tags" must be scalar`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := provider()
			p.BaseURL = "https://example.test"
			req := relay.ForwardRequest{ProviderID: p.ID, ToolID: "search", Args: []byte(`{"name":"item"}`)}
			tc.edit(&p)
			if tc.args != "" {
				req.Args = []byte(tc.args)
			}
			svc := relay.New([]catalog.Provider{p}, nil, nil, nil, 32)
			_, err := svc.Forward(t.Context(), req)
			if err == nil || errors.Is(err, relay.ErrInvalidArgs) || !strings.Contains(err.Error(), "build provider request: ") || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want internal request construction error containing %q", err, tc.want)
			}
		})
	}
}

func TestForwardReportsMissingCredentialWiring(t *testing.T) {
	p := provider()
	p.BaseURL = "https://example.test"
	svc := relay.New([]catalog.Provider{p}, nil, nil, nil, 32)
	req := relay.ForwardRequest{ProviderID: p.ID, ToolID: "search", Args: []byte(`{"name":"item"}`)}
	_, err := svc.Forward(t.Context(), req)
	if err == nil || errors.Is(err, relay.ErrCredentialRequired) || !strings.Contains(err.Error(), "relay: no credentials configured") {
		t.Fatalf("error = %v, want missing credential wiring error", err)
	}
}

func TestForwardPreservesMaxChargeError(t *testing.T) {
	p := provider()
	p.Tools[0].Pricing.Price[0].AmountMicro = math.MaxInt64
	svc := relay.New([]catalog.Provider{p}, nil, nil, nil, 32)
	req := relay.ForwardRequest{ProviderID: p.ID, ToolID: "search", Args: []byte(`{"name":"item"}`)}
	_, err := svc.Forward(t.Context(), req)
	if !errors.Is(err, relay.ErrUnpriced) || !errors.Is(err, catalog.ErrUnpriceable) {
		t.Fatalf("error = %v, want ErrUnpriced wrapping ErrUnpriceable", err)
	}
}

func TestForwardFailedAttemptsAreMetered(t *testing.T) {
	const shortTimeout = 150 * time.Millisecond
	for _, tc := range []struct {
		name        string
		want        error
		wantOutcome string
		timeout     time.Duration
		setup       func(*httptest.Server)
		provider    func(*testing.T, context.CancelFunc, http.ResponseWriter, *http.Request)
	}{
		{
			name:        "timeout",
			want:        relay.ErrProviderTimeout,
			wantOutcome: "timeout",
			timeout:     shortTimeout,
			provider: func(_ *testing.T, _ context.CancelFunc, _ http.ResponseWriter, r *http.Request) {
				<-r.Context().Done()
			},
		},
		{
			name:        "unreachable",
			want:        relay.ErrProviderUnreachable,
			wantOutcome: "unreachable",
			setup:       (*httptest.Server).Close,
			provider: func(t *testing.T, _ context.CancelFunc, _ http.ResponseWriter, _ *http.Request) {
				t.Error("unexpected provider request")
			},
		},
		{
			name:        "canceled",
			want:        relay.ErrCanceled,
			wantOutcome: "canceled",
			provider: func(_ *testing.T, cancel context.CancelFunc, _ http.ResponseWriter, _ *http.Request) {
				cancel()
			},
		},
		{
			name:        "too_large",
			want:        relay.ErrResponseTooLarge,
			wantOutcome: "too_large",
			provider: func(_ *testing.T, _ context.CancelFunc, w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, "one byte over")
			},
		},
		{
			name:        "body_timeout",
			want:        relay.ErrProviderTimeout,
			wantOutcome: "timeout",
			timeout:     shortTimeout,
			provider: func(t *testing.T, _ context.CancelFunc, w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, "partial")
				if err := http.NewResponseController(w).Flush(); err != nil {
					t.Error(err)
				}
				<-r.Context().Done()
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, req, cred := fixture(t)
			cred.report = rejectReport(t)
			ctx, cancel := context.WithCancel(client.Context())
			defer cancel()
			p := provider()
			if tc.timeout != 0 {
				p.Tools[0].Timeout = tc.timeout
			}
			svc, upstream := server(t, p, cred, func(w http.ResponseWriter, r *http.Request) {
				tc.provider(t, cancel, w, r)
			})
			if tc.setup != nil {
				tc.setup(upstream)
			}
			relay.SetResponseCap(svc, 12)
			got, err := svc.Forward(ctx, req)
			if !errors.Is(err, tc.want) || got.Body != nil || got.CallID != 0 {
				t.Fatalf("failed attempt returned a result or wrong error: %v", err)
			}
			callErr, ok := errors.AsType[*relay.CallError](err)
			if !ok || callErr.CallID <= 0 {
				t.Fatalf("failed attempt had no recorded call ID: %v", err)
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
			outcome, err := db.SelectOne[string](auditCtx, "select outcome from calls where id = ? and actual_charge_micro is null", callErr.CallID)
			if err != nil || outcome != tc.wantOutcome {
				t.Fatalf("outcome = %q, want %q, err = %v", outcome, tc.wantOutcome, err)
			}
		})
	}
}

func TestForwardHidesResultIfInsertFails(t *testing.T) {
	client, req, cred := fixture(t)
	cred.report = rejectReport(t)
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
	svc.SetOrgCalls(20) // The calls share one org, whose limit has its own test.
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

func TestTheAppCannotChangeCalls(t *testing.T) {
	client, req, cred := fixture(t)
	ctx := client.Context()
	svc, _ := server(t, provider(), cred, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"results":[]}`))
	})
	resp, err := svc.Forward(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	tests.InOrg(t, ctx, req.OrgID)
	for _, statement := range []string{
		"update calls set duration_ms = duration_ms + 1 where id = ?",
		"delete from calls where id = ?",
	} {
		err := db.Transaction(ctx, func(ctx context.Context) error {
			_, err := db.Exec(ctx, statement, resp.CallID)
			return err
		})
		var queryErr *db.QueryError
		if !errors.As(err, &queryErr) || queryErr.Code != "42501" {
			t.Errorf("%s: %v, want SQLSTATE 42501", statement, err)
		}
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

func TestForwardReportsCompletedUse(t *testing.T) {
	for _, tc := range []struct {
		status int
		want   catalog.KeyStatus
		err    error
	}{
		{http.StatusOK, catalog.KeyValid, nil},
		{http.StatusUnauthorized, catalog.KeyRejected, nil},
		{http.StatusForbidden, catalog.KeyUnknown, errors.New("report unavailable")},
	} {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			client, req, cred := fixture(t)
			ctx := client.Context()
			tests.InOrg(t, ctx, req.OrgID)
			callCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			reports := 0
			returned := make(chan struct{})
			cred.report = func(reportCtx context.Context, org int64, key relay.Credential, status catalog.KeyStatus) error {
				reports++
				if org != req.OrgID || key.ID != cred.id || key.Revision != fakeCredentialRevision || len(key.Secret) != 0 || status != tc.want {
					t.Errorf("reported org %d, credential %v, status %s", org, key, status)
				}
				if _, ok := reportCtx.Deadline(); !ok {
					t.Error("report context has no deadline")
				}
				select {
				case <-returned:
				case <-reportCtx.Done():
					t.Error("key-use report blocked the response")
					return reportCtx.Err()
				}
				if reportCtx.Err() != nil {
					t.Errorf("report context canceled with the call: %v", reportCtx.Err())
				}
				assertCount(t, reportCtx, 1)
				return tc.err
			}
			const body = `{"results":[]}`
			svc, _ := server(t, provider(), cred, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, body)
			})
			got, err := svc.Forward(callCtx, req)
			cancel()
			close(returned)
			if err != nil || got.Status != tc.status || string(got.Body) != body || got.Header.Get("Content-Type") != "application/json" || got.CallID == 0 {
				t.Fatalf("response = %+v, error = %v", got, err)
			}
			svc.Wait()
			if reports != 1 {
				t.Errorf("reported %d times, want 1", reports)
			}
		})
	}
}
