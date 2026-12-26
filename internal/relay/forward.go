package relay

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"app/internal/catalog"
	"app/internal/injectors"
	"app/internal/money"
)

const maxResponseBody = 10 << 20

// accountTimeout is the time to find a linked account. It is longer than for a
// provider key, because the app may have to give us a new token first.
const accountTimeout = 15 * time.Second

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
// provider key or the linked account, and records the attempt. It withholds the result if recording fails.
// It also records a call refused with ErrToolNotAllowed, ErrSiteNotAllowed, ErrSecretInInput,
// ErrCredentialRequired or ErrBudgetExceeded.
// The other refusals leave no record: a broken agent could fill the table with them.
// Errors may wrap ErrToolNotFound, ErrInvalidArgs, ErrUnpriced,
// ErrToolNotAllowed, ErrSiteNotAllowed, ErrSecretInInput, ErrCredentialRequired, ErrBudgetExceeded, ErrProviderTimeout, ErrCanceled,
// ErrProviderUnreachable, ErrResponseTooLarge, or ErrResponseUndecodable.
// ErrBusy means the slot, the check of the input, the credential lookup or the budget check timed out
// before contacting the provider. ErrTooManyCalls means the org already runs its
// share of calls.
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
	if len(tool.Pricing.Price) == 0 && !tool.Pricing.Free {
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
	releaseSlots, err := s.acquireSlots(ctx, req)
	if err != nil {
		return ForwardResponse{}, err
	}
	defer releaseSlots()
	if s.credentials == nil {
		return ForwardResponse{}, errors.New("relay: no credentials configured")
	}
	if s.screener == nil {
		return ForwardResponse{}, errors.New("relay: no screener configured")
	}
	if err := s.allow(ctx, req, tool, args, maximum); err != nil {
		return ForwardResponse{}, err
	}
	inInput, err := s.screenInput(ctx, req, tool, args, maximum)
	if err != nil {
		return ForwardResponse{}, err
	}
	lookupTimeout := s.queryTimeout
	if provider.UsesAccount() {
		lookupTimeout = accountTimeout
	}
	queryCtx, cancelQuery := context.WithTimeout(ctx, lookupTimeout)
	cred, err := s.credentials.Credential(queryCtx, req.OrgID, req.APIKeyID, provider)
	queryErr := queryCtx.Err()
	cancelQuery()
	if errors.Is(err, ErrNoCredential) {
		return ForwardResponse{}, s.refuse(ctx, req, Credential{},
			call{outcome: outcomeNoProviderKey, pricing: tool.Pricing, maximum: maximum}, ErrCredentialRequired)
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
	// Reserve last: from here on every path ends in recordCall, which ends the reservation.
	reservationID, err := s.reserve(ctx, req, tool, maximum)
	if errors.Is(err, ErrBudgetExceeded) {
		return ForwardResponse{}, s.refuse(ctx, req, cred,
			call{outcome: outcomeOverBudget, pricing: tool.Pricing, maximum: maximum}, err)
	}
	if err != nil {
		return ForwardResponse{}, err
	}

	var sent atomic.Bool
	start := time.Now()
	resp, outcome, callErr := s.roundTrip(traceSent(ctx, &sent), outbound, tool.Timeout, req.ProviderID, cred.Secret)
	duration := time.Since(start).Milliseconds()
	actual, pricingErr := actualCharge(outcome, resp, tool, args)
	// After the price, which can depend on something that is removed here.
	var screening Screening
	if outcome == outcomeCompleted {
		screening = s.screen(ctx, req.OrgID, &resp)
	}
	meterCtx, cancelMeter := context.WithTimeout(context.WithoutCancel(ctx), s.queryTimeout)
	resp.CallID, err = s.recordCall(meterCtx, req, cred, call{
		outcome: outcome, status: resp.Status, duration: duration,
		pricing: tool.Pricing, maximum: maximum, actual: actual,
		reservationID: reservationID, counted: budgetCharge(sent.Load(), actual, maximum),
		secrets: screening.Secrets, guard: screening.Guard, findings: slices.Concat(inInput, screening.Findings),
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
		key := Credential{ID: cred.ID, Revision: cred.Revision, Account: cred.Account}
		status := callKeyStatus(resp.Status)
		s.reports.Go(func() { s.reportUse(ctx, req, key, status) })
	}
	if callErr != nil {
		return ForwardResponse{}, &CallError{CallID: resp.CallID, Err: callErr}
	}
	return resp, nil
}

// screen replaces the result with what the agent may have, and says so in the headers.
func (s *Service) screen(ctx context.Context, orgID int64, resp *ForwardResponse) Screening {
	screening := s.screener.Screen(ctx, orgID, resp.Header, resp.Body)
	resp.Body = screening.Body
	if screening.Changed {
		dropChecksums(resp.Header)
	}
	resp.Header.Set("X-AR-Secrets", string(screening.Secrets))
	resp.Header.Set("X-AR-Guard", string(cmp.Or(screening.Guard.Status, GuardUnscanned)))
	return screening
}

// allow refuses a tool or site that the key's rules forbid, before anything is
// looked up or sent. When the rules can't be read, the call fails too.
func (s *Service) allow(ctx context.Context, req ForwardRequest, tool catalog.Tool, args catalog.Args, maximum money.Micro) error {
	queryCtx, cancel := context.WithTimeout(ctx, s.queryTimeout)
	defer cancel()
	err := s.credentials.Allow(queryCtx, req.OrgID, req.APIKeyID, tool, args)
	if errors.Is(err, ErrSiteNotAllowed) {
		return s.refuse(ctx, req, Credential{}, call{outcome: outcomeSite, pricing: tool.Pricing, maximum: maximum}, err)
	}
	if errors.Is(err, ErrToolNotAllowed) {
		return s.refuse(ctx, req, Credential{}, call{outcome: outcomeNotAllowed, pricing: tool.Pricing, maximum: maximum}, err)
	}
	if err != nil && ctx.Err() == nil && queryCtx.Err() != nil {
		return busy(ctx, req, "key_rules")
	}
	return err
}

// screenInput refuses a call with a secret in its input, before anything is sent
// or reserved. It returns what else was found, to record with the call. A call
// that can't be checked in time is refused too.
func (s *Service) screenInput(ctx context.Context, req ForwardRequest, tool catalog.Tool, args catalog.Args, maximum money.Micro) ([]Finding, error) {
	body, err := json.Marshal(args)
	if err != nil {
		return nil, err
	}
	screening := s.screener.ScreenInput(ctx, req.OrgID, body)
	for i := range screening.Findings {
		screening.Findings[i].InInput, screening.Findings[i].Removed = true, screening.Refuse
	}
	if screening.Refuse {
		reason := &SecretInInputError{}
		if len(screening.Findings) > 0 {
			reason.Rule, reason.Place = screening.Findings[0].Rule, screening.Findings[0].Place
		}
		return nil, s.refuse(ctx, req, Credential{}, call{
			outcome: outcomeSecretInInput, pricing: tool.Pricing, maximum: maximum, findings: screening.Findings,
		}, reason)
	}
	if ctx.Err() != nil {
		return nil, ErrCanceled
	}
	if !screening.Finished {
		return nil, busy(ctx, req, "input_screening")
	}
	return screening.Findings, nil
}

// reserve holds the call's maximum price. A budget that can't be checked in
// time refuses the call: it is never let through unchecked.
func (s *Service) reserve(ctx context.Context, req ForwardRequest, tool catalog.Tool, maximum money.Micro) (int64, error) {
	if s.budgets == nil {
		return 0, errors.New("relay: no budgets configured")
	}
	queryCtx, cancel := context.WithTimeout(ctx, s.queryTimeout)
	defer cancel()
	reservation := ReserveRequest{
		OrgID: req.OrgID, APIKeyID: req.APIKeyID, IdempotencyKey: rand.Text(),
		Currency: tool.Pricing.Currency, MaxCharge: maximum, Timeout: tool.Timeout,
	}
	id, err := s.budgets.Reserve(queryCtx, reservation)
	if err == nil {
		return id, nil
	}
	if errors.Is(err, ErrBudgetExceeded) {
		return 0, err
	}

	timedOut := queryCtx.Err() != nil
	s.undoReserve(ctx, reservation)
	if ctx.Err() != nil {
		return 0, ErrCanceled
	}
	if timedOut {
		return 0, busy(ctx, req, "budget_reserve")
	}
	return 0, err
}

// undoReserve gives back what a failed Reserve may still have saved: when the
// deadline or a hang-up hits during the commit, the database can finish it
// after we stopped waiting. Reserving again under the same key waits for that
// commit and returns its reservation. An update by key would not see it yet.
// If this fails too, the sweep counts the call at its maximum.
func (s *Service) undoReserve(ctx context.Context, reservation ReserveRequest) {
	undoCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.queryTimeout)
	defer cancel()
	id, err := s.budgets.Reserve(undoCtx, reservation)
	if errors.Is(err, ErrBudgetExceeded) {
		return // The first attempt saved nothing.
	}
	if err == nil {
		err = s.budgets.Release(undoCtx, reservation.OrgID, id)
	}
	if err != nil {
		slog.WarnContext(undoCtx, "undo budget reservation", "org_id", reservation.OrgID, "key_id", reservation.APIKeyID, "error", err)
	}
}

// traceSent sets sent once the request has a connection, just before it is
// written. Before that the provider can't have done any work. WroteHeaders would
// be more exact, but over HTTP/2 it can come after Do has returned to a caller
// who hung up, and a call the provider got would count as nothing.
func traceSent(ctx context.Context, sent *atomic.Bool) context.Context {
	return httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{GotConn: func(httptrace.GotConnInfo) { sent.Store(true) }})
}

// actualCharge is what the call cost, or nil when the answer doesn't say.
// A non-nil error is a fault in our pricing, not in the answer.
func actualCharge(result outcome, resp ForwardResponse, tool catalog.Tool, args catalog.Args) (*money.Micro, error) {
	if refused(resp.Status) {
		return new(money.Micro(0)), nil
	}
	if result != outcomeCompleted {
		return nil, nil
	}
	amount, err := catalog.ActualCharge(tool.Pricing.Price, args, resp.Body)
	if errors.Is(err, catalog.ErrUnpriceable) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &amount, nil
}

// refused reports whether the provider turned the request away without doing
// the work. An agent retrying a 429 must not use up its budget.
func refused(status int) bool {
	switch status {
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusTooManyRequests, http.StatusServiceUnavailable:
		return true
	default:
		return false
	}
}

// budgetCharge is what the call counts against budgets, or nil when it counts
// nothing. A call that was sent but has no known price may have cost money, so
// it counts its maximum.
func budgetCharge(sent bool, actual *money.Micro, maximum money.Micro) *money.Micro {
	if actual != nil {
		return actual
	}
	if !sent {
		return nil
	}
	return &maximum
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
	stored := credentialKey{account: cred.Account, id: cred.ID}
	use := s.keyUses[stored]
	if use == nil {
		use = &keyUse{}
		s.keyUses[stored] = use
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

// acquireSlots takes one of the org's slots and then one of the process's, and
// returns what gives both back. An org at its own limit never holds up the others.
func (s *Service) acquireSlots(ctx context.Context, req ForwardRequest) (release func(), err error) {
	timer := time.NewTimer(s.slotWait)
	defer timer.Stop()

	// The channels stay for as long as the process runs: about 100 bytes for each org that made a call.
	value, _ := s.orgSlots.LoadOrStore(req.OrgID, make(chan struct{}, s.orgCalls))
	own := value.(chan struct{})
	if !acquire(ctx, own, timer) {
		if ctx.Err() != nil {
			return nil, ErrCanceled
		}
		slog.InfoContext(ctx, "org at its call limit", "org_id", req.OrgID, "key_id", req.APIKeyID,
			"provider_id", req.ProviderID, "tool_id", req.ToolID, "limit", s.orgCalls)
		return nil, ErrTooManyCalls
	}
	if !acquire(ctx, s.slots, timer) {
		<-own
		if ctx.Err() != nil {
			return nil, ErrCanceled
		}
		return nil, busy(ctx, req, "slot")
	}

	return func() { <-s.slots; <-own }, nil
}

// acquire waits for a slot until the timer fires or the caller leaves.
func acquire(ctx context.Context, slots chan struct{}, timer *time.Timer) bool {
	select {
	case slots <- struct{}{}:
		if ctx.Err() != nil {
			<-slots
			return false
		}
		return true
	case <-ctx.Done():
		return false
	case <-timer.C:
		return false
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
	var req *http.Request
	switch tool.Method {
	case catalog.MethodGET:
		query, err := tool.RequestQuery(args)
		if err != nil {
			return nil, err
		}
		u.RawQuery = query.Encode()
		req, err = http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
		if err != nil {
			return nil, errors.New("invalid GET request")
		}
	case catalog.MethodPOST:
		body, err := tool.RequestBody(args)
		if err != nil {
			return nil, err
		}
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(body))
		if err != nil {
			return nil, errors.New("invalid POST request")
		}
		req.Header.Set("Content-Type", "application/json")
	default:
		return nil, errors.New("unsupported provider method")
	}
	for name, value := range tool.Headers {
		req.Header.Set(name, value)
	}
	return req, nil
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

	scrub := requestScrubber(req, secret)
	resp.Body = scrub.body(body)
	resp.Header = responseHeaders(upstream.Header, scrub)
	if !bytes.Equal(resp.Body, body) {
		dropChecksums(resp.Header)
	}
	resp.Header.Set("X-AR-Credential", string(credentialOwn))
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
