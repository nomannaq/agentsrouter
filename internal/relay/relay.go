// Package relay makes the calls to providers. Today that is only the free key
// checks; forwarding tool calls comes next (docs/plans/injectors.md).
package relay

import (
	"net"
	"net/http"
	"time"

	"app/internal/catalog"
)

// Service holds one HTTP client per provider, so a slow provider can't starve
// the others' connections.
type Service struct {
	providers map[string]catalog.Provider
	clients   map[string]*http.Client
}

// New builds a client for each provider in the catalog.
func New(providers []catalog.Provider) *Service {
	s := &Service{
		providers: make(map[string]catalog.Provider, len(providers)),
		clients:   make(map[string]*http.Client, len(providers)),
	}
	for _, p := range providers {
		s.providers[p.ID] = p
		s.clients[p.ID] = newClient()
	}
	return s
}

func newClient() *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			// Never through a proxy from the environment: it would see our keys.
			Proxy:                  nil,
			DialContext:            (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
			ForceAttemptHTTP2:      true,
			TLSHandshakeTimeout:    5 * time.Second,
			MaxIdleConnsPerHost:    8,
			IdleConnTimeout:        90 * time.Second,
			MaxResponseHeaderBytes: 64 << 10,
		},
		// Go sends custom key headers such as X-Api-Key on to the redirect's
		// host. A 3xx goes back as the answer instead.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}
