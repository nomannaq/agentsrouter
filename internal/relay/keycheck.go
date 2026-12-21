package relay

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"app/internal/catalog"
	"app/internal/injectors"
)

const (
	keyCheckTimeout = 10 * time.Second
	// maxKeyCheckBody caps what we read: the answers are a few hundred bytes.
	maxKeyCheckBody = 1 << 20
)

// CheckKey calls the provider's documented free key check with secret and
// reads the answer. A provider without a check answers KeyUnknown. An error
// means the call didn't complete (network, timeout) and may be retried; it
// never contains the key or the URL.
func (s *Service) CheckKey(ctx context.Context, providerID string, secret []byte) (catalog.KeyStatus, error) {
	p, ok := s.providers[providerID]
	if !ok || p.KeyCheck == nil {
		return catalog.KeyUnknown, nil
	}

	ctx, cancel := context.WithTimeout(ctx, keyCheckTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, string(p.KeyCheck.Method), p.KeyCheckURL(), nil)
	if err != nil {
		return catalog.KeyUnknown, fmt.Errorf("relay: check key %s: %w", providerID, err)
	}
	req.Header.Set("Accept", "application/json")
	if p.KeyCheck.ContentType != "" {
		req.Header.Set("Content-Type", p.KeyCheck.ContentType)
	}
	if err := injectors.Apply(req, p, secret); err != nil {
		return catalog.KeyUnknown, fmt.Errorf("relay: check key %s: %w", providerID, err)
	}

	resp, err := s.clients[providerID].Do(req)
	if err != nil {
		return catalog.KeyUnknown, fmt.Errorf("relay: check key %s: %w", providerID, injectors.Redact(err))
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxKeyCheckBody+1))
	if err != nil {
		return catalog.KeyUnknown, fmt.Errorf("relay: check key %s: read: %w", providerID, err)
	}
	if len(body) > maxKeyCheckBody {
		return catalog.KeyUnknown, nil
	}
	return p.KeyCheck.Result(resp.StatusCode, body), nil
}
