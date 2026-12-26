// Package relay checks provider keys and forwards tool calls on workspace keys.
package relay

import (
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"sync"
	"time"

	"app/internal/catalog"
)

// Service holds one HTTP client per provider, so a slow provider can't starve
// the others' connections.
type Service struct {
	providers   map[string]catalog.Provider
	clients     map[string]*http.Client
	tools       map[toolKey]catalog.Tool
	credentials Credentials
	budgets     Budgets
	screener    Screener
	responseCap int64
	slots       chan struct{}
	// Each org's own share of slots, by org ID: a chan struct{} with room for orgCalls.
	orgSlots     sync.Map
	orgCalls     int
	slotWait     time.Duration
	queryTimeout time.Duration
	reports      sync.WaitGroup
	reportMu     sync.Mutex
	// One entry per stored key or linked account reported by this process.
	keyUses map[credentialKey]*keyUse
}

type credentialKey struct {
	account bool
	id      int64
}

type toolKey struct{ provider, tool string }

// New builds a client for each provider and limits concurrent tool calls to maxCalls.
// One org gets at most a quarter of them, so it can't keep the others out.
func New(providers []catalog.Provider, credentials Credentials, budgets Budgets, screener Screener, maxCalls int) *Service {
	if maxCalls < 1 {
		panic("relay: maxCalls must be positive")
	}
	s := &Service{
		providers:    make(map[string]catalog.Provider, len(providers)),
		clients:      make(map[string]*http.Client, len(providers)),
		tools:        make(map[toolKey]catalog.Tool),
		credentials:  credentials,
		budgets:      budgets,
		screener:     screener,
		responseCap:  maxResponseBody,
		slots:        make(chan struct{}, maxCalls),
		orgCalls:     max(1, maxCalls/4),
		slotWait:     250 * time.Millisecond,
		queryTimeout: 2 * time.Second,
		keyUses:      make(map[credentialKey]*keyUse),
	}
	for _, p := range providers {
		s.providers[p.ID] = p
		s.clients[p.ID] = newClient()
		for _, tool := range p.Tools {
			s.tools[toolKey{p.ID, tool.ID}] = tool
		}
	}
	return s
}

// TrustRoots sets a provider's root certificates before its first request.
// It is for tests only. Production never calls it.
func (s *Service) TrustRoots(providerID string, roots *x509.CertPool) {
	transport := s.clients[providerID].Transport.(*http.Transport)
	config := transport.TLSClientConfig.Clone()
	if config == nil {
		config = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	config.RootCAs = roots
	transport.TLSClientConfig = config
}

// wait lets tests drain reports before tearing down their dependencies.
func (s *Service) wait() { s.reports.Wait() }

func newClient() *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			// Never through a proxy from the environment: it would see our keys.
			Proxy:               nil,
			DialContext:         (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
			ForceAttemptHTTP2:   true,
			TLSHandshakeTimeout: 5 * time.Second,
			MaxIdleConnsPerHost: 8,
			// This transport serves one provider. Credentials are per request,
			// and TLS verified the provider's host at the handshake.
			IdleConnTimeout:        5 * time.Minute,
			HTTP2:                  &http.HTTP2Config{SendPingTimeout: 30 * time.Second, PingTimeout: 10 * time.Second},
			MaxResponseHeaderBytes: 64 << 10,
		},
		// Go sends custom key headers such as X-Api-Key on to the redirect's
		// host. A 3xx goes back as the answer instead.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}
