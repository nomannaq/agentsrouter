package services

import (
	"app/internal/accounts"
	"app/internal/relay"
)

func RelayCredentialsForTest(accounts *accounts.Service) relay.Credentials {
	return relayCredentials{accounts}
}
