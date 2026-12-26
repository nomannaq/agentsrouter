package tests

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

// apiKeySecret is 32 zero bytes, base64-encoded, so the test app can start.
// API_KEY_SECRET is required and is not APP_KEY.
const apiKeySecret = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=" //nolint:gosec // G101: 32 zero bytes, test-only

// testProviderKeys is version 1 with a fixed, test-only key of 32 bytes.
const testProviderKeys = "1:AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE="

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"API_KEY_SECRET":       apiKeySecret,
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"DETECTOR_URL":         "",
			"FEATURE_STORE":        "memory",
			"GITHUB_APP_SLUG":      "test-app",
			"GITHUB_CLIENT_ID":     "test-client",
			"GITHUB_CLIENT_SECRET": "test-client-secret",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"PROVIDER_KEYS":        testProviderKeys,
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	client := laraveltest.New(t, bootstrap.Options(), with...)
	// The app logs in as app in production; tests build their databases as the owner, then act as app.
	if _, err := db.Exec(client.Context(), "set local role app"); err != nil {
		t.Fatal(err)
	}

	return client
}
