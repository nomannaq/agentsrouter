package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"unicode"
)

const (
	// maxClientID fits the column it is stored in.
	maxClientID = 2000
	// maxDocument is twice what the Client ID Metadata Document draft recommends.
	maxDocument     = 10 << 10
	maxRedirectURIs = 50
	maxNameLength   = 100
)

// Client is an app that asks someone to sign in.
type Client struct {
	// ID is the address of the app's document.
	ID string
	// Name is what the app calls itself. Anyone can claim any name, so show it with Host.
	Name string
	// Host is where the document is, which the app can't make up.
	Host         string
	redirectURIs []string
}

// document is a Client ID Metadata Document. We read only what we use.
type document struct {
	ClientID     string   `json:"client_id"`
	ClientName   string   `json:"client_name"`
	RedirectURIs []string `json:"redirect_uris"`
	// An app lists what it can do, prefers one, or says neither.
	AuthMethods []string `json:"token_endpoint_auth_methods_supported"`
	AuthMethod  string   `json:"token_endpoint_auth_method"`
}

// client reads the app's document. It is fetched anew for every page and every
// approval, so a change counts at once.
//
// ponytail: no cache, which the spec recommends; add one if sign-ins get slow or frequent.
func (s *Service) client(ctx context.Context, id string) (Client, error) {
	address, ok := documentURL(id)
	if !ok {
		return Client{}, &Error{CodeInvalidClient, "The app didn't identify itself with the web address of its details."}
	}
	body, err := s.fetch(ctx, id)
	if err != nil {
		// The reason stays in our log: it could tell an attacker about our network.
		return Client{}, fmt.Errorf("oauth: read app details: %w", errors.Join(err, &Error{
			CodeInvalidClient, "We couldn't read the app's details from " + address.Host + ".",
		}))
	}
	client, err := parseDocument(id, body)
	if err != nil {
		return Client{}, err
	}
	client.Host = address.Host

	return client, nil
}

// documentURL checks a client ID as the draft asks: https, a path, and nothing
// that could make two addresses look like one.
func documentURL(id string) (*url.URL, bool) {
	if len(id) > maxClientID || !printableASCII(id) {
		return nil, false
	}
	address, err := url.Parse(id)
	if err != nil || address.Scheme != "https" || address.Host == "" || address.User != nil {
		return nil, false
	}
	if address.Path == "" || address.Path == "/" || strings.ContainsAny(id, "#?\\") {
		return nil, false
	}
	for segment := range strings.SplitSeq(address.Path, "/") {
		if segment == "." || segment == ".." {
			return nil, false
		}
	}

	return address, true
}

func (s *Service) fetch(ctx context.Context, address string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	res, err := s.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", res.StatusCode)
	}
	mediaType, _, err := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" && !strings.HasSuffix(mediaType, "+json") {
		return nil, errors.New("not JSON")
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxDocument+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxDocument {
		return nil, errors.New("too large")
	}

	return body, nil
}

func parseDocument(id string, body []byte) (Client, error) {
	var doc document
	if err := json.Unmarshal(body, &doc); err != nil {
		return Client{}, &Error{CodeInvalidClient, "The app's details aren't valid."}
	}
	if doc.ClientID != id {
		return Client{}, &Error{CodeInvalidClient, "The app's details belong to another app."}
	}
	name, ok := cleanName(doc.ClientName)
	if !ok {
		return Client{}, &Error{CodeInvalidClient, "The app's details have no usable name."}
	}
	if !doc.isPublic() {
		return Client{}, &Error{CodeInvalidClient, "The app needs a way to prove itself that we don't support."}
	}
	if len(doc.RedirectURIs) == 0 || len(doc.RedirectURIs) > maxRedirectURIs {
		return Client{}, &Error{CodeInvalidClient, "The app's details don't say where to return to."}
	}

	return Client{ID: id, Name: name, redirectURIs: doc.RedirectURIs}, nil
}

// isPublic reports whether the app can use our token endpoint without a secret
// or a signature. PKCE protects its codes instead.
func (d document) isPublic() bool {
	if len(d.AuthMethods) > 0 {
		return slices.Contains(d.AuthMethods, "none")
	}

	return d.AuthMethod == "" || d.AuthMethod == "none"
}

// cleanName refuses names that could hide or turn around the text next to them.
func cleanName(name string) (string, bool) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > maxNameLength {
		return "", false
	}
	for _, r := range name {
		if !unicode.IsGraphic(r) {
			return "", false
		}
	}

	return name, true
}

// Allows reports whether uri is one of the app's return addresses. They must be
// equal, except for the port of an app on the person's own computer, which gets
// a free one each time (RFC 8252).
func (c Client) Allows(uri string) bool {
	if !validRedirect(uri) {
		return false
	}
	for _, own := range c.redirectURIs {
		if own == uri || sameLoopback(own, uri) {
			return true
		}
	}

	return false
}

// Local reports whether uri is on the person's own computer. Any program there
// could be listening, so the app's name can't be proven.
func (a Authorization) Local() bool {
	return isLoopback(a.RedirectURI)
}

// ReturnHost is the host the person is sent back to.
func (a Authorization) ReturnHost() string {
	address, err := url.Parse(a.RedirectURI)
	if err != nil {
		return ""
	}

	return address.Host
}

// validRedirect allows https, and http on the person's own computer. Any other
// scheme could run code or open an app we can't name.
func validRedirect(uri string) bool {
	if len(uri) > maxClientID || !printableASCII(uri) || strings.ContainsAny(uri, "#\\") {
		return false
	}
	address, err := url.Parse(uri)
	if err != nil || address.Host == "" || address.User != nil {
		return false
	}

	return address.Scheme == "https" || isLoopback(uri)
}

func isLoopback(uri string) bool {
	address, err := url.Parse(uri)
	if err != nil || address.Scheme != "http" {
		return false
	}
	if address.Hostname() == "localhost" {
		return true
	}
	ip, err := netip.ParseAddr(address.Hostname())

	return err == nil && ip.IsLoopback()
}

func sameLoopback(own, uri string) bool {
	if !isLoopback(own) || !isLoopback(uri) {
		return false
	}
	a, errA := url.Parse(own)
	b, errB := url.Parse(uri)
	if errA != nil || errB != nil {
		return false
	}

	return a.Hostname() == b.Hostname() && a.EscapedPath() == b.EscapedPath() && a.RawQuery == b.RawQuery
}

// printableASCII keeps out look-alike letters, which would make another site's
// name look right, and control characters.
func printableASCII(s string) bool {
	for i := range len(s) {
		if s[i] <= ' ' || s[i] > '~' {
			return false
		}
	}

	return true
}
