package relay

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"app/internal/catalog"
)

const (
	goodKey = "sk-good-0123456789"
	badKey  = "sk-bad-0123456789"
)

// fakeProvider answers its key check by the key it receives, as a provider would.
func fakeProvider(t *testing.T, auth catalog.Auth, answer func(w http.ResponseWriter, key string)) (*Service, catalog.Provider) {
	t.Helper()
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/account" ||
			r.Header.Get("Accept") != "application/json" || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("unexpected request: %s %s %v", r.Method, r.URL.Path, r.Header)
		}
		key := r.Header.Get("X-Api-Key")
		if auth.Type == catalog.AuthQuery {
			key = r.URL.Query().Get(auth.Name)
		}
		answer(w, key)
	}))
	t.Cleanup(ts.Close)

	p := catalog.Provider{
		ID:      "demo",
		BaseURL: ts.URL + "/v1",
		Auth:    auth,
		KeyCheck: &catalog.KeyCheck{
			Method:      catalog.MethodGET,
			Path:        "/account",
			ContentType: "application/json",
			Require:     "account.id",
			Forbidden:   catalog.KeyCheckError{Field: "code", Code: "bad_key"},
		},
	}
	s := New([]catalog.Provider{p}, nil, nil, nil, 1)
	s.TrustRoots("demo", ts.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs)
	return s, p
}

func TestCheckKey(t *testing.T) {
	header := catalog.Auth{Type: catalog.AuthHeader, Name: "X-Api-Key"}
	for _, tc := range []struct {
		name   string
		key    string
		answer func(w http.ResponseWriter)
		want   catalog.KeyStatus
	}{
		{"accepted", goodKey, func(w http.ResponseWriter) { _, _ = w.Write([]byte(`{"account":{"id":1}}`)) }, catalog.KeyValid},
		{"401", badKey, func(w http.ResponseWriter) { w.WriteHeader(http.StatusUnauthorized) }, catalog.KeyRejected},
		{"documented 403", badKey, func(w http.ResponseWriter) {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"code":"bad_key"}`))
		}, catalog.KeyRejected},
		{"other 403", goodKey, func(w http.ResponseWriter) { w.WriteHeader(http.StatusForbidden) }, catalog.KeyUnknown},
		{"anonymous 200", goodKey, func(w http.ResponseWriter) { _, _ = w.Write([]byte(`{"account":null}`)) }, catalog.KeyUnknown},
		{"rate limited", goodKey, func(w http.ResponseWriter) { w.WriteHeader(http.StatusTooManyRequests) }, catalog.KeyUnknown},
		{"outage", goodKey, func(w http.ResponseWriter) { w.WriteHeader(http.StatusBadGateway) }, catalog.KeyUnknown},
		{"too large", goodKey, func(w http.ResponseWriter) {
			_, _ = w.Write([]byte(`{"account":{"id":1},"pad":"` + strings.Repeat("x", maxKeyCheckBody) + `"}`))
		}, catalog.KeyUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := fakeProvider(t, header, func(w http.ResponseWriter, key string) {
				if key != tc.key {
					t.Errorf("provider got key %q, want %q", key, tc.key)
				}
				tc.answer(w)
			})
			got, err := s.CheckKey(context.Background(), "demo", []byte(tc.key))
			if err != nil || got != tc.want {
				t.Fatalf("got %s, %v; want %s", got, err, tc.want)
			}
		})
	}
}

func TestCheckKeyDoesNotFollowRedirects(t *testing.T) {
	var followed atomic.Bool
	elsewhere := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { followed.Store(true) }))
	defer elsewhere.Close()

	s, _ := fakeProvider(t, catalog.Auth{Type: catalog.AuthHeader, Name: "X-Api-Key"}, func(w http.ResponseWriter, _ string) {
		w.Header().Set("Location", elsewhere.URL+"/steal")
		w.WriteHeader(http.StatusFound)
	})
	got, err := s.CheckKey(context.Background(), "demo", []byte(goodKey))
	if err != nil || got != catalog.KeyUnknown {
		t.Fatalf("got %s, %v; want unknown", got, err)
	}
	if followed.Load() {
		t.Fatal("followed the redirect with the key")
	}
}

func TestCheckKeyErrorsHideTheKey(t *testing.T) {
	query := catalog.Auth{Type: catalog.AuthQuery, Name: "api_key"}
	t.Run("timeout", func(t *testing.T) {
		s, _ := fakeProvider(t, query, func(http.ResponseWriter, string) { time.Sleep(time.Second) })
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		_, err := s.CheckKey(ctx, "demo", []byte(goodKey))
		if !errors.Is(err, context.DeadlineExceeded) || strings.Contains(err.Error(), goodKey) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("unreachable", func(t *testing.T) {
		p := catalog.Provider{ID: "down", BaseURL: "https://127.0.0.1:1/v1", Auth: query,
			KeyCheck: &catalog.KeyCheck{Method: catalog.MethodGET, Path: "/account", Require: "id"}}
		_, err := New([]catalog.Provider{p}, nil, nil, nil, 1).CheckKey(context.Background(), "down", []byte(goodKey))
		if err == nil || strings.Contains(err.Error(), goodKey) || strings.Contains(err.Error(), "api_key") {
			t.Fatalf("got %v", err)
		}
	})
}

func TestCheckKeyWithoutACheckCallsNothing(t *testing.T) {
	var called atomic.Bool
	s, p := fakeProvider(t, catalog.Auth{Type: catalog.AuthBearer}, func(http.ResponseWriter, string) { called.Store(true) })
	p.KeyCheck = nil
	s.providers["demo"] = p
	for _, id := range []string{"demo", "missing"} {
		if got, err := s.CheckKey(context.Background(), id, []byte(goodKey)); err != nil || got != catalog.KeyUnknown {
			t.Fatalf("%s: got %s, %v", id, got, err)
		}
	}
	if called.Load() {
		t.Fatal("called a provider without a key check")
	}
}

func TestClientsAreSafeForKeys(t *testing.T) {
	c, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	s := New(c.Providers(), nil, nil, nil, 1)
	if len(s.clients) != len(c.Providers()) {
		t.Fatalf("%d clients for %d providers", len(s.clients), len(c.Providers()))
	}
	seen := map[http.RoundTripper]bool{}
	for id, client := range s.clients {
		transport := client.Transport.(*http.Transport)
		if transport.Proxy != nil || client.CheckRedirect == nil || seen[transport] {
			t.Errorf("%s: proxy, redirects or a shared transport", id)
		}
		if transport.IdleConnTimeout != 5*time.Minute {
			t.Errorf("%s: idle timeout = %s", id, transport.IdleConnTimeout)
		}
		if cfg := transport.HTTP2; cfg == nil || cfg.SendPingTimeout != 30*time.Second || cfg.PingTimeout != 10*time.Second {
			t.Errorf("%s: HTTP/2 config = %+v", id, cfg)
		}
		seen[transport] = true
	}
}
