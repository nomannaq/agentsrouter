package relay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/internal/catalog"
	"app/internal/money"
	"app/internal/orgdb"
)

// recordAttempts is how often recording a call runs when the database reports a deadlock.
const recordAttempts = 3

type outcome string

const (
	outcomeCompleted   outcome = "completed"
	outcomeTimeout     outcome = "timeout"
	outcomeCanceled    outcome = "canceled"
	outcomeUnreachable outcome = "unreachable"
	outcomeTooLarge    outcome = "too_large"
	outcomeUndecodable outcome = "undecodable"
	// We refused these before sending anything to the provider.
	outcomeNoProviderKey outcome = "no_provider_key"
	outcomeOverBudget    outcome = "over_budget"
	outcomeNotAllowed    outcome = "not_allowed"
	outcomeSite          outcome = "site_not_allowed"
	outcomeSecretInInput outcome = "secret_in_input"
)

func parseOutcome(value string) (outcome, error) {
	switch result := outcome(value); result {
	case outcomeCompleted, outcomeTimeout, outcomeCanceled, outcomeUnreachable, outcomeTooLarge, outcomeUndecodable,
		outcomeNoProviderKey, outcomeOverBudget, outcomeNotAllowed, outcomeSite, outcomeSecretInInput:
		return result, nil
	default:
		return "", fmt.Errorf("relay: invalid call outcome %q", value)
	}
}

type credentialSource string

const (
	credentialOwn  credentialSource = "own"
	credentialOurs credentialSource = "ours"
)

func parseCredentialSource(value string) (credentialSource, error) {
	switch source := credentialSource(value); source {
	case credentialOwn, credentialOurs:
		return source, nil
	default:
		return "", fmt.Errorf("relay: invalid credential source %q", value)
	}
}

type guardAction string

const (
	guardPass     guardAction = "pass"
	guardAnnotate guardAction = "annotate"
	guardRedact   guardAction = "redact"
	guardBlock    guardAction = "block"
)

func parseGuardAction(value string) (guardAction, error) {
	switch action := guardAction(value); action {
	case guardPass, guardAnnotate, guardRedact, guardBlock:
		return action, nil
	default:
		return "", fmt.Errorf("relay: invalid guard action %q", value)
	}
}

// columns are how a call stores what the guard said. A warning is all it does for now.
func (g Guard) columns() (scanned bool, action guardAction, score *float64) {
	switch g.Status {
	case GuardFlagged:
		return g.Whole, guardAnnotate, &g.Score
	case GuardClean:
		return true, guardPass, &g.Score
	case GuardUnscanned:
		return false, guardPass, nil
	default:
		return false, guardPass, nil
	}
}

type call struct {
	outcome  outcome
	status   int
	duration int64
	pricing  catalog.Pricing
	maximum  money.Micro
	actual   *money.Micro
	// reservationID is the budget reservation this call ends, and counted what
	// it ends with: nil gives the held amount back.
	reservationID int64
	counted       *money.Micro
	// secrets is empty for a call without a result.
	secrets  SecretStatus
	guard    Guard
	findings []Finding
}

// recordCall stores the call and ends its reservation in one transaction, so
// neither can exist without the other.
func (s *Service) recordCall(ctx context.Context, req ForwardRequest, cred Credential, record call) (int64, error) {
	var id int64
	err := orgdb.TransactionWithAttempts(ctx, req.OrgID, recordAttempts, func(ctx context.Context) error {
		var err error
		id, err = insertCall(ctx, req, cred, record)
		if err != nil {
			return err
		}
		if err := insertFindings(ctx, req.OrgID, id, record.findings); err != nil {
			return err
		}
		return s.endReservation(ctx, req, record)
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

// refuse records a call that is not sent, so people can see why in Activity,
// and returns reason with the call's ID. Without a record the call is refused
// all the same. There is no reservation to end.
func (s *Service) refuse(ctx context.Context, req ForwardRequest, cred Credential, record call, reason error) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.queryTimeout)
	defer cancel()
	var id int64
	err := orgdb.Transaction(ctx, req.OrgID, func(ctx context.Context) error {
		var err error
		id, err = insertCall(ctx, req, cred, record)
		if err != nil {
			return err
		}
		return insertFindings(ctx, req.OrgID, id, record.findings)
	})
	if err != nil {
		slog.ErrorContext(ctx, "record refused call", "org_id", req.OrgID, "key_id", req.APIKeyID,
			"provider_id", req.ProviderID, "tool_id", req.ToolID, "outcome", record.outcome, "error", err)
		return reason
	}
	return &CallError{CallID: id, Err: reason}
}

// insertCall needs a transaction for the org.
func insertCall(ctx context.Context, req ForwardRequest, cred Credential, record call) (int64, error) {
	lines, err := json.Marshal(record.pricing.Price)
	if err != nil {
		return 0, err
	}
	var counted money.Micro
	if record.counted != nil {
		counted = *record.counted
	}
	// The key and the provider say whose account it was.
	providerKeyID := cred.ID
	if cred.Account {
		providerKeyID = 0
	}
	scanned, action, score := record.guard.columns()
	return db.SelectOne[int64](ctx, `
		insert into calls (
			org_id, api_key_id, provider_id, tool_id, credential_source, provider_key_id,
			credential_revision, outcome, provider_status, duration_ms, currency, price_lines,
			pricing_verified_at, max_charge_micro, actual_charge_micro, counted_micro,
			guard_scanned, guard_action, guard_score, secrets_status, created_at
		) values (?, nullif(?, 0), ?, ?, ?, nullif(?, 0), nullif(?, 0), ?, nullif(?, 0), ?, ?, ?::jsonb, ?, ?, ?, ?, ?, ?, ?, nullif(?, ''), ?)
		returning id`,
		req.OrgID, req.APIKeyID, req.ProviderID, req.ToolID, credentialOwn, providerKeyID,
		cred.Revision, record.outcome, record.status, record.duration, record.pricing.Currency, string(lines),
		record.pricing.VerifiedAt, record.maximum, record.actual, counted,
		scanned, action, score, record.secrets, date.Now(ctx))
}

func (s *Service) endReservation(ctx context.Context, req ForwardRequest, record call) error {
	err := s.settle(ctx, req.OrgID, record)
	if !errors.Is(err, ErrReservationClosed) {
		return err
	}
	// The sweep gave up on this call and counted its maximum. Keep the record,
	// though its counted_micro can then be lower than what the budget counted.
	slog.ErrorContext(ctx, "call ended after its reservation", "org_id", req.OrgID, "key_id", req.APIKeyID,
		"provider_id", req.ProviderID, "tool_id", req.ToolID, "reservation_id", record.reservationID)
	return nil
}

func (s *Service) settle(ctx context.Context, orgID int64, record call) error {
	if record.counted == nil {
		return s.budgets.Release(ctx, orgID, record.reservationID)
	}
	return s.budgets.Settle(ctx, orgID, record.reservationID, *record.counted)
}
