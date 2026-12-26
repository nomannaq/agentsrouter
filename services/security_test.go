package services_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/internal/relay"
	"app/internal/security"
	"app/services"
	"app/tests"
)

func TestRelayScreener(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, org := tests.VerifiedUser(t, client)
	_, other := tests.VerifiedUser(t, client)
	service := services.From(ctx).Security
	adapter := services.RelayScreener(service)
	key := "ghp_" + strings.Repeat("a1B2c3D4e", 4)
	body := []byte(`{"a":"` + key + `"}`)
	json := func() http.Header { return http.Header{"Content-Type": {"application/json"}} }

	got := adapter.Screen(ctx, org, json(), body)
	if got.Secrets != relay.SecretsRedacted || !got.Changed || strings.Contains(string(got.Body), key) {
		t.Errorf("by default: got %s and %q", got.Body, got.Secrets)
	}
	if want := (relay.Finding{Rule: "github-pat", Confidence: "high", Place: "/a", Removed: true}); len(got.Findings) != 1 || got.Findings[0] != want {
		t.Errorf("findings: got %v, want %v", got.Findings, want)
	}

	header := json()
	header.Set("X-Debug", key)
	got = adapter.Screen(ctx, org, header, []byte(`{}`))
	if got.Secrets != relay.SecretsRedacted || got.Changed || len(got.Findings) != 1 || header.Get("X-Debug") == key {
		t.Errorf("in a header: got %+v and %v", got, header)
	}

	if err := service.SaveSettings(ctx, org, owner.ID, security.Settings{WarnInjection: true}); err != nil {
		t.Fatal(err)
	}
	got = adapter.Screen(ctx, org, json(), body)
	if got.Secrets != relay.SecretsUnchecked || got.Changed || string(got.Body) != string(body) || got.Findings != nil {
		t.Errorf("turned off: got %+v", got)
	}
	if got := adapter.Screen(ctx, other, json(), body); got.Secrets != relay.SecretsRedacted {
		t.Errorf("another org: got %q, want redacted", got.Secrets)
	}

	// The setting is off, but the query no longer finds its table. Then secrets
	// are removed.
	if _, err := db.Exec(ctx, "set local search_path = ''"); err != nil {
		t.Fatal(err)
	}
	got = adapter.Screen(ctx, org, json(), body)
	if got.Secrets != relay.SecretsRedacted || strings.Contains(string(got.Body), key) {
		t.Errorf("unreadable setting: got %s and %q", got.Body, got.Secrets)
	}
}
