package services

import (
	"context"
	"encoding/base64"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/internal/accounts"
	"app/internal/billing"
	"app/internal/catalog"
	"app/internal/oauth"
	"app/internal/relay"
)

type Services struct {
	// APIURL is where agents reach the API, without the /v1. Empty means at APP_URL.
	APIURL   string
	Catalog  *catalog.Catalog
	Accounts *accounts.Service
	Billing  *billing.Service
	Relay    *relay.Service
	OAuth    *oauth.Service
}

func New(env *config.Env, app *laravel.App) Services {
	tools, err := catalog.Load()
	if err != nil {
		// The files are embedded, so this is a broken build, not bad config.
		panic(err)
	}

	// Nobody can sign in to these yet.
	for _, provider := range tools.Providers() {
		if provider.UsesAccount() {
			tools = tools.Without(provider.ID)
		}
	}

	// The panics never include the value. A short or empty key is refused
	// because HMAC would still produce hashes with it.
	secret, err := base64.StdEncoding.DecodeString(env.String("API_KEY_SECRET"))
	if err != nil {
		panic("API_KEY_SECRET must be standard base64")
	}
	if len(secret) < 32 {
		panic("API_KEY_SECRET must be at least 32 bytes")
	}

	providerKeys, err := accounts.ParseKeyring(env.String("PROVIDER_KEYS"))
	if err != nil {
		panic("PROVIDER_KEYS must be version:base64 entries of 32-byte keys")
	}
	accountsSvc, err := accounts.New(secret, providerKeys, func(id string) bool {
		p, ok := tools.Provider(id)
		return ok && p.OwnKeyAllowed()
	})
	if err != nil {
		panic(err)
	}

	billingSvc := billing.New(accountsSvc)

	return Services{
		APIURL:   strings.TrimRight(env.String("API_URL"), "/"),
		Catalog:  tools,
		Accounts: accountsSvc,
		Billing:  billingSvc,
		Relay:    relay.New(tools.Providers(), RelayCredentials(accountsSvc), RelayBudgets(billingSvc), relayMaxCalls(env)),
		OAuth:    oauth.New(),
	}
}

func relayMaxCalls(env *config.Env) int {
	maxCalls, err := strconv.Atoi(env.String("RELAY_MAX_CALLS", "32"))
	if err != nil || maxCalls < 1 {
		panic("RELAY_MAX_CALLS must be a positive integer")
	}
	return maxCalls
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
