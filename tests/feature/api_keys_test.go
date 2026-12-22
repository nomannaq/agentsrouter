package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/tests"
)

func TestAKeyReturnsItsOrgAndKey(t *testing.T) {
	client := tests.New(t)
	user, orgID := tests.VerifiedUser(t, client)
	secret, keyID, err := tests.Accounts(t).CreateKey(client.Context(), orgID, user.ID, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]any{"key_id": keyID, "org_id": orgID, "budgets": []any{}}
	client.WithToken(secret).GetJSON("/v1/key").AssertOK().AssertExactJSON(want)
	client.WithHeader("Authorization", "bearer "+secret).GetJSON("/v1/key").AssertOK().AssertExactJSON(want)
}

func TestARequestWithoutAKeyIsRejected(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/v1/key").AssertUnauthorized().
		AssertHeader("WWW-Authenticate", "Bearer").
		AssertJSON(map[string]any{"error": map[string]any{"code": "missing_api_key"}})

	for _, header := range []string{"Basic secret", "Bearer", "Bearer ", "Bearer  not-a-key", "Bearer not-a-key extra"} {
		client.WithHeader("Authorization", header).GetJSON("/v1/key").AssertUnauthorized().
			AssertHeader("WWW-Authenticate", "Bearer").
			AssertJSON(map[string]any{"error": map[string]any{"code": "missing_api_key"}}).
			AssertDontSee("not-a-key")
	}
}

func TestAnUnusableKeyIsRejected(t *testing.T) {
	client := tests.New(t)
	user, orgID := tests.VerifiedUser(t, client)
	svc := tests.Accounts(t)

	unknown, unknownID, err := svc.CreateKey(client.Context(), orgID, user.ID, "unknown", nil)
	if err != nil {
		t.Fatal(err)
	}
	// Deleted so the key still has a valid checksum and is not stored.
	tests.InOrg(t, client.Context(), orgID)
	if _, err := db.Exec(client.Context(), "delete from api_keys where id = ?", unknownID); err != nil {
		t.Fatal(err)
	}

	revoked, revokedID, err := svc.CreateKey(client.Context(), orgID, user.ID, "revoked", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.RevokeKey(client.Context(), orgID, user.ID, revokedID); err != nil {
		t.Fatal(err)
	}

	for _, secret := range []string{unknown, revoked, "not-a-key"} {
		client.WithToken(secret).GetJSON("/v1/key").AssertUnauthorized().
			AssertHeader("WWW-Authenticate", "Bearer").
			AssertJSON(map[string]any{"error": map[string]any{"code": "invalid_api_key"}}).
			AssertDontSee(secret)
	}
}

func TestFailedKeyAttemptsAreThrottledPerIP(t *testing.T) {
	client := tests.New(t)
	user, orgID := tests.VerifiedUser(t, client)
	secret, _, err := tests.Accounts(t).CreateKey(client.Context(), orgID, user.ID, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}

	blocked := client.WithIP("203.0.113.7")
	for range 10 {
		blocked.WithToken("not-a-key").GetJSON("/v1/key").AssertUnauthorized()
	}

	blocked.WithToken("not-a-key").GetJSON("/v1/key").AssertTooManyRequests().
		AssertHeaderPresent("Retry-After").
		AssertJSON(map[string]any{"error": map[string]any{"code": "rate_limited"}}).
		AssertDontSee("not-a-key")
	blocked.WithToken(secret).GetJSON("/v1/key").AssertTooManyRequests().
		AssertHeaderPresent("Retry-After").
		AssertJSON(map[string]any{"error": map[string]any{"code": "rate_limited"}}).
		AssertDontSee(secret)

	for range 11 {
		client.WithToken(secret).GetJSON("/v1/key").AssertOK()
	}
}

// One IPv6 connection has a whole /64 of addresses to try keys from.
func TestFailedKeyAttemptsCountAnIPv6NetworkTogether(t *testing.T) {
	client := tests.New(t)
	for i := range 10 {
		client.WithIP(fmt.Sprintf("2001:db8:1:1::%x", i+1)).WithToken("not-a-key").GetJSON("/v1/key").AssertUnauthorized()
	}
	client.WithIP("2001:db8:1:1:ffff::1").WithToken("not-a-key").GetJSON("/v1/key").AssertTooManyRequests()
	client.WithIP("2001:db8:1:2::1").WithToken("not-a-key").GetJSON("/v1/key").AssertUnauthorized()
}

func TestRequestsAreLimitedPerKey(t *testing.T) {
	client := tests.New(t)
	client.Freeze() // Otherwise the limit gives a request back while the loop runs.
	user, orgID := tests.VerifiedUser(t, client)
	var secrets [2]string
	for i := range secrets {
		secret, _, err := tests.Accounts(t).CreateKey(client.Context(), orgID, user.ID, fmt.Sprint("ci ", i), nil)
		if err != nil {
			t.Fatal(err)
		}
		secrets[i] = secret
	}

	for range 120 {
		client.WithToken(secrets[0]).GetJSON("/v1/key").AssertOK()
	}
	// Another address doesn't help: the key is what counts.
	client.WithIP("203.0.113.9").WithToken(secrets[0]).GetJSON("/v1/tools").AssertTooManyRequests().
		AssertHeaderPresent("Retry-After").
		AssertJSON(map[string]any{"error": map[string]any{"code": "rate_limited"}})
	client.WithToken(secrets[1]).GetJSON("/v1/key").AssertOK()
	client.Travel(time.Second)
	client.WithToken(secrets[0]).GetJSON("/v1/key").AssertOK()
}

func TestHealthDoesNotNeedAKey(t *testing.T) {
	tests.New(t).GetJSON("/v1/health").AssertOK().AssertJSON(map[string]string{"status": "ok"})
}

func TestARejectedKeyIsNotInTheBody(t *testing.T) {
	client := tests.New(t)
	secret := "ar_live_" + strings.Repeat("A", 26)

	client.WithToken(secret).GetJSON("/v1/key").AssertUnauthorized().AssertDontSee(secret)
}
