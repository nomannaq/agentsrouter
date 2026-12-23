// Package linking signs a person in to their own account at an app such as
// GitHub, and refreshes and cancels that access. It has no database: accounts
// keeps the tokens.
package linking

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"app/internal/injectors"
)

var (
	// ErrNotConfigured means this server has no sign-in for the app.
	ErrNotConfigured = errors.New("app sign-in is not configured")
	// ErrRefused means the app no longer accepts the code or refresh token, so
	// the person has to sign in again. Every other error may pass by itself.
	ErrRefused = errors.New("refused by the app")
)

// Tokens is the access an app gave us. Refresh is empty and ExpiresIn zero
// when the app says nothing about them.
type Tokens struct {
	Access, Refresh []byte
	ExpiresIn       time.Duration
}

// Format keeps the tokens out of logs and error messages, whatever the verb.
func (Tokens) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, "linking.Tokens{[REDACTED]}") }

// app is what differs between apps.
type app interface {
	// signInURL is where the person allows us in. challenge is the S256 of the verifier.
	signInURL(returnURL, state, challenge string) string
	// manageURL is where the person chooses what we can see, or empty.
	manageURL() string
	exchange(ctx context.Context, code, verifier, returnURL string) (Tokens, error)
	refresh(ctx context.Context, refresh []byte) (Tokens, error)
	// cancel ends this access only, not what the person allowed elsewhere.
	cancel(ctx context.Context, access []byte) error
	// label names the account, so the person recognises it.
	label(ctx context.Context, access []byte) (string, error)
}

// Service holds the apps this server can sign people in to, by provider ID.
type Service struct {
	http *http.Client
	apps map[string]app
}

// Config holds each app's sign-in details. An app without them isn't offered.
type Config struct {
	GitHub GitHub
}

// New returns the service, or an error when an app's details are incomplete.
func New(config Config) (*Service, error) {
	s := &Service{http: newHTTPClient(), apps: map[string]app{}}
	if config.GitHub != (GitHub{}) {
		if config.GitHub.ClientID == "" || config.GitHub.ClientSecret == "" || config.GitHub.Slug == "" {
			return nil, errors.New("linking: new: GitHub needs a client ID, a client secret and the app's name in its address")
		}
		s.apps["github"] = github{GitHub: config.GitHub, http: s.http}
	}
	return s, nil
}

// Configured reports whether people can sign in to the provider here.
func (s *Service) Configured(providerID string) bool {
	_, ok := s.apps[providerID]
	return ok
}

// SignInURL is the app's page where the person allows us in. The app sends them
// back to returnURL with state and a code, which works only with verifier.
func (s *Service) SignInURL(providerID, returnURL, state, verifier string) (string, error) {
	app, ok := s.apps[providerID]
	if !ok {
		return "", fmt.Errorf("linking: sign-in url: %w", ErrNotConfigured)
	}
	sum := sha256.Sum256([]byte(verifier))
	return app.signInURL(returnURL, state, base64.RawURLEncoding.EncodeToString(sum[:])), nil
}

// ManageURL is where the person chooses what we can see at the app, or empty.
func (s *Service) ManageURL(providerID string) string {
	app, ok := s.apps[providerID]
	if !ok {
		return ""
	}
	return app.manageURL()
}

// Exchange turns the code the person came back with into tokens, and names the account.
func (s *Service) Exchange(ctx context.Context, providerID, code, verifier, returnURL string) (Tokens, string, error) {
	app, ok := s.apps[providerID]
	if !ok {
		return Tokens{}, "", fmt.Errorf("linking: exchange: %w", ErrNotConfigured)
	}
	tokens, err := app.exchange(ctx, code, verifier, returnURL)
	if err != nil {
		return Tokens{}, "", fmt.Errorf("linking: exchange %s: %w", providerID, err)
	}
	label, err := app.label(ctx, tokens.Access)
	if err != nil {
		return Tokens{}, "", fmt.Errorf("linking: name %s account: %w", providerID, err)
	}
	return tokens, label, nil
}

// Refresh returns new tokens. The old ones may stop working, also when the
// answer is lost on the way.
func (s *Service) Refresh(ctx context.Context, providerID string, refresh []byte) (Tokens, error) {
	app, ok := s.apps[providerID]
	if !ok {
		return Tokens{}, fmt.Errorf("linking: refresh: %w", ErrNotConfigured)
	}
	tokens, err := app.refresh(ctx, refresh)
	if err != nil {
		return Tokens{}, fmt.Errorf("linking: refresh %s: %w", providerID, err)
	}
	return tokens, nil
}

// Cancel ends one access at the app.
func (s *Service) Cancel(ctx context.Context, providerID string, access []byte) error {
	app, ok := s.apps[providerID]
	if !ok {
		return fmt.Errorf("linking: cancel: %w", ErrNotConfigured)
	}
	if err := app.cancel(ctx, access); err != nil {
		return fmt.Errorf("linking: cancel %s: %w", providerID, err)
	}
	return nil
}

// UseServer sends every request to one server that roots trusts. It is for
// tests only. Production never calls it.
func (s *Service) UseServer(address string, roots *x509.CertPool) {
	transport := s.http.Transport.(*http.Transport)
	transport.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, address)
	}
	transport.TLSClientConfig = &tls.Config{RootCAs: roots, ServerName: "example.com", MinVersion: tls.VersionTLS12}
}

func newHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			// Never through a proxy from the environment: it would see our secrets.
			Proxy:                  nil,
			DialContext:            (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
			ForceAttemptHTTP2:      true,
			TLSHandshakeTimeout:    5 * time.Second,
			IdleConnTimeout:        time.Minute,
			MaxResponseHeaderBytes: 32 << 10,
		},
		// The request carries our secret, which must not follow a redirect.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// send makes a request and decodes the JSON answer into out, unless out is nil.
// It returns the status for the caller to judge.
func send(client *http.Client, req *http.Request, out any) (int, error) {
	resp, err := client.Do(req)
	if err != nil {
		return 0, injectors.Redact(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if out == nil {
		return resp.StatusCode, nil
	}
	// The decoder's errors can quote the answer, which holds tokens.
	if json.NewDecoder(io.LimitReader(resp.Body, 256<<10)).Decode(out) != nil {
		return resp.StatusCode, fmt.Errorf("unreadable answer with status %d", resp.StatusCode)
	}
	return resp.StatusCode, nil
}
