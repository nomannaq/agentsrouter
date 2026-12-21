package relay

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"app/internal/catalog"
	"app/internal/injectors"
	"app/internal/money"
)

const maxResponseBody = 10 << 20

// ForwardRequest identifies a tool call. OrgID and APIKeyID come from the
// verified credential. Args is the caller's raw JSON object.
type ForwardRequest struct {
	OrgID, APIKeyID int64
	ProviderID      string
	ToolID          string
	Args            []byte
}

// ForwardResponse holds the recorded call ID and the scrubbed provider response.
type ForwardResponse struct {
	CallID int64
	Status int
	Header http.Header
	Body   []byte
}

// Forward validates and prices a tool call, sends it using the workspace's
// provider key, and records the attempt. It withholds the result if recording fails.
// Errors may wrap ErrToolNotFound, ErrInvalidArgs, ErrUnpriced,
// ErrCredentialRequired, ErrProviderTimeout, ErrCanceled, ErrProviderUnreachable,
// ErrResponseTooLarge, or ErrResponseUndecodable.
// ErrBusy means slot acquisition or credential lookup timed out before contacting the provider.
func (s *Service) Forward(ctx context.Context, req ForwardRequest) (ForwardResponse, error) {
	provider := s.providers[req.ProviderID]
	tool, ok := s.tools[toolKey{req.ProviderID, req.ToolID}]
	if !ok || !provider.OwnKeyAllowed() {
		// Unresolved IDs are caller input and may contain sensitive text.
		return ForwardResponse{}, fmt.Errorf("relay: forward: %w", ErrToolNotFound)
	}
	resp, err := s.forward(ctx, req, provider, tool)
	if err != nil {
		return ForwardResponse{}, fmt.Errorf("relay: forward %s/%s: %w", provider.ID, tool.ID, err)
	}
	return resp, nil
}

func (s *Service) forward(ctx context.Context, req ForwardRequest, provider catalog.Provider, tool catalog.Tool) (ForwardResponse, error) {
	args, err := tool.ParseArgs(req.Args)
	if err != nil {
		return ForwardResponse{}, invalidArgs(err)
	}
	if len(tool.Pricing.Price) == 0 {
		return ForwardResponse{}, ErrUnpriced
	}
	maximum, err := catalog.MaxCharge(tool.Pricing.Price, args)
	if err != nil {
		return ForwardResponse{}, fmt.Errorf("%w: %w", ErrUnpriced, err)
	}
	outbound, err := outboundRequest(ctx, provider, tool, args)
	if err != nil {
		return ForwardResponse{}, err
	}
	if err := s.acquireSlot(ctx, req); err != nil {
		return ForwardResponse{}, err
	}
	defer func() { <-s.slots }()
	if s.credentials == nil {
		return ForwardResponse{}, errors.New("relay: no credentials configured")
	}
	queryCtx, cancelQuery := context.WithTimeout(ctx, s.queryTimeout)
	cred, err := s.credentials.ProviderKey(queryCtx, req.OrgID, req.ProviderID)
	queryErr := queryCtx.Err()
	cancelQuery()
	if errors.Is(err, ErrNoCredential) {
		return ForwardResponse{}, ErrCredentialRequired
	}
	if err != nil {
		// Our own deadline, not the caller leaving: a slow or starved database.
		if ctx.Err() == nil && queryErr != nil {
			return ForwardResponse{}, busy(ctx, req, "credential_lookup")
		}
		return ForwardResponse{}, err
	}
	defer clear(cred.Secret)
	if err := injectors.Apply(outbound, provider, cred.Secret); err != nil {
		return ForwardResponse{}, err
	}

	start := time.Now()
	resp, outcome, callErr := s.roundTrip(ctx, outbound, tool.Timeout, req.ProviderID, cred.Secret)
	duration := time.Since(start).Milliseconds()
	var actual *money.Micro
	var pricingErr error
	if outcome == outcomeCompleted {
		amount, err := catalog.ActualCharge(tool.Pricing.Price, args, resp.Body)
		if err == nil {
			actual = &amount
		} else if !errors.Is(err, catalog.ErrUnpriceable) {
			pricingErr = err
		}
	}
	meterCtx, cancelMeter := context.WithTimeout(context.WithoutCancel(ctx), s.queryTimeout)
	resp.CallID, err = insertCall(meterCtx, req, cred, call{
		outcome: outcome, status: resp.Status, duration: duration,
		pricing: tool.Pricing, maximum: maximum, actual: actual,
	})
	logCall(meterCtx, req, resp, outcome, duration, pricingErr, err)
	cancelMeter()
	if err != nil {
		// The provider was already called, so a busy response could cause a duplicate call.
		return ForwardResponse{}, fmt.Errorf("record call: %w", err)
	}
	if outcome == outcomeCompleted {
		// A lost report is harmless. The next call reports again.
		req.Args = nil
		key := Credential{ID: cred.ID, Revision: cred.Revision}
		status := callKeyStatus(resp.Status)
		s.reports.Go(func() { s.reportUse(ctx, req, key, status) })
	}
	if callErr != nil {
		return ForwardResponse{}, &CallError{CallID: resp.CallID, Err: callErr}
	}
	return resp, nil
}

func callKeyStatus(status int) catalog.KeyStatus {
	switch {
	case status >= 200 && status < 300:
		return catalog.KeyValid
	case status == http.StatusUnauthorized:
		return catalog.KeyRejected
	default:
		// A 403 can reflect plan or permission limits even with a valid key.
		return catalog.KeyUnknown
	}
}

type keyUse struct {
	mu       sync.Mutex
	revision int64
	status   catalog.KeyStatus
	at       time.Time
}

func (s *Service) reportUse(ctx context.Context, req ForwardRequest, cred Credential, status catalog.KeyStatus) {
	s.reportMu.Lock()
	use := s.keyUses[cred.ID]
	if use == nil {
		use = &keyUse{}
		s.keyUses[cred.ID] = use
	}
	s.reportMu.Unlock()

	// One report per key at a time. While one is in flight, skip the others:
	// waiting would pile up goroutines when the database is slow.
	switch {
	case status == catalog.KeyRejected:
		use.mu.Lock() // a rejection must reach the database: wait its turn
	case !use.mu.TryLock():
		return
	}
	defer use.mu.Unlock()
	if status != catalog.KeyRejected && use.revision == cred.Revision && use.status == status && time.Since(use.at) < time.Minute {
		return
	}

	queryCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.queryTimeout)
	defer cancel()

	if err := s.credentials.ReportUse(queryCtx, req.OrgID, cred, status); err != nil {
		slog.WarnContext(queryCtx, "record provider key use", "org_id", req.OrgID, "key_id", req.APIKeyID,
			"provider_id", req.ProviderID, "tool_id", req.ToolID, "error", err)
		return
	}
	use.revision, use.status, use.at = cred.Revision, status, time.Now()
}

func (s *Service) acquireSlot(ctx context.Context, req ForwardRequest) error {
	timer := time.NewTimer(s.slotWait)
	defer timer.Stop()
	select {
	case s.slots <- struct{}{}:
		if ctx.Err() != nil {
			<-s.slots
			return ErrCanceled
		}
		return nil
	case <-ctx.Done():
		return ErrCanceled
	case <-timer.C:
		if ctx.Err() != nil {
			return ErrCanceled
		}
		return busy(ctx, req, "slot")
	}
}

func busy(ctx context.Context, req ForwardRequest, limit string) error {
	slog.WarnContext(ctx, "relay busy", "org_id", req.OrgID, "key_id", req.APIKeyID,
		"provider_id", req.ProviderID, "tool_id", req.ToolID, "limit", limit)
	return ErrBusy
}

func outboundRequest(ctx context.Context, provider catalog.Provider, tool catalog.Tool, args catalog.Args) (*http.Request, error) {
	// A bad placeholder value is the caller's mistake; every other error here is
	// ours (catalog or programming) and is not reported as invalid arguments.
	path, err := tool.RequestPath(args)
	if err != nil {
		return nil, invalidArgs(err)
	}
	req, err := buildRequest(ctx, provider, tool, args, path)
	if err != nil {
		return nil, fmt.Errorf("build provider request: %w", err)
	}
	return req, nil
}

func buildRequest(ctx context.Context, provider catalog.Provider, tool catalog.Tool, args catalog.Args, path string) (*http.Request, error) {
	u, err := url.Parse(strings.TrimRight(provider.BaseURL, "/") + path)
	if err != nil {
		return nil, errors.New("invalid provider URL")
	}
	switch tool.Method {
	case catalog.MethodGET:
		query, err := tool.RequestQuery(args)
		if err != nil {
			return nil, err
		}
		u.RawQuery = query.Encode()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
		if err != nil {
			return nil, errors.New("invalid GET request")
		}
		return req, nil
	case catalog.MethodPOST:
		body, err := tool.RequestBody(args)
		if err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(body))
		if err != nil {
			return nil, errors.New("invalid POST request")
		}
		req.Header.Set("Content-Type", "application/json")
		return req, nil
	default:
		return nil, errors.New("unsupported provider method")
	}
}

func (s *Service) roundTrip(ctx context.Context, req *http.Request, timeout time.Duration, providerID string, secret []byte) (ForwardResponse, outcome, error) {
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	upstream, err := s.clients[providerID].Do(req.WithContext(callCtx))
	if err != nil {
		outcome, err := transportOutcome(callCtx, injectors.Redact(err))
		return ForwardResponse{}, outcome, err
	}
	defer func() { _ = upstream.Body.Close() }()

	resp := ForwardResponse{Status: upstream.StatusCode}
	body, err := io.ReadAll(io.LimitReader(upstream.Body, s.responseCap+1))
	if err != nil {
		outcome, err := transportOutcome(callCtx, err)
		return resp, outcome, err
	}
	if int64(len(body)) > s.responseCap {
		return resp, outcomeTooLarge, ErrResponseTooLarge
	}

	// The transport removes Content-Encoding when it decompresses gzip.
	// Any other encoding that remains can hide credentials from the scrubber.
	for _, value := range upstream.Header.Values("Content-Encoding") {
		for token := range strings.SplitSeq(value, ",") {
			encoding := strings.TrimSpace(token)
			if encoding != "" && !strings.EqualFold(encoding, "identity") {
				return resp, outcomeUndecodable, ErrResponseUndecodable
			}
		}
	}

	scrub := keyScrubber(secret)
	resp.Body = scrub.body(body)
	resp.Header = responseHeaders(upstream.Header, scrub)
	resp.Header.Set("X-AR-Credential", string(credentialOwn))
	resp.Header.Set("X-AR-Guard", "unscanned")
	return resp, outcomeCompleted, nil
}

func transportOutcome(ctx context.Context, err error) (outcome, error) {
	// Even a redacted transport error can include the route or provider text.
	switch {
	case errors.Is(ctx.Err(), context.Canceled):
		return outcomeCanceled, ErrCanceled
	case errors.Is(ctx.Err(), context.DeadlineExceeded), errors.Is(err, context.DeadlineExceeded):
		return outcomeTimeout, ErrProviderTimeout
	default:
		return outcomeUnreachable, ErrProviderUnreachable
	}
}

func logCall(ctx context.Context, req ForwardRequest, resp ForwardResponse, result outcome, duration int64, pricingErr, auditErr error) {
	level := slog.LevelInfo
	if pricingErr != nil || auditErr != nil {
		level = slog.LevelError
	}
	slog.Log(ctx, level, "relay call",
		"org_id", req.OrgID, "key_id", req.APIKeyID, "provider_id", req.ProviderID,
		"tool_id", req.ToolID, "call_id", resp.CallID, "outcome", result,
		"provider_status", resp.Status, "duration_ms", duration,
		"pricing_error", pricingErr, "audit_failed", auditErr != nil)
}
