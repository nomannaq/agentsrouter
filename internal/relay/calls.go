package relay

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/internal/catalog"
)

type outcome string

const (
	outcomeCompleted   outcome = "completed"
	outcomeTimeout     outcome = "timeout"
	outcomeCanceled    outcome = "canceled"
	outcomeUnreachable outcome = "unreachable"
	outcomeTooLarge    outcome = "too_large"
	outcomeUndecodable outcome = "undecodable"
)

func parseOutcome(value string) (outcome, error) {
	switch result := outcome(value); result {
	case outcomeCompleted, outcomeTimeout, outcomeCanceled, outcomeUnreachable, outcomeTooLarge, outcomeUndecodable:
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

type call struct {
	outcome  outcome
	status   int
	duration int64
	pricing  catalog.Pricing
	maximum  catalog.Micro
	actual   *catalog.Micro
}

func insertCall(ctx context.Context, req ForwardRequest, cred Credential, record call) (int64, error) {
	lines, err := json.Marshal(record.pricing.Price)
	if err != nil {
		return 0, err
	}
	var id int64
	err = inOrg(ctx, req.OrgID, func(ctx context.Context) error {
		var err error
		id, err = db.SelectOne[int64](ctx, `
			insert into calls (
				org_id, api_key_id, provider_id, tool_id, credential_source, provider_key_id,
				credential_revision, outcome, provider_status, duration_ms, currency, price_lines,
				pricing_verified_at, max_charge_micro, actual_charge_micro, guard_action, created_at
			) values (?, nullif(?, 0), ?, ?, ?, ?, ?, ?, nullif(?, 0), ?, ?, ?::jsonb, ?, ?, ?, ?, ?)
			returning id`,
			req.OrgID, req.APIKeyID, req.ProviderID, req.ToolID, credentialOwn, cred.ID,
			cred.Revision, record.outcome, record.status, record.duration, record.pricing.Currency, string(lines),
			record.pricing.VerifiedAt, record.maximum, record.actual, guardPass, date.Now(ctx))
		return err
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

// inOrg mirrors accounts.inOrg. A successful savepoint needs to restore the
// outer transaction's setting explicitly; rolling back restores it on failure.
func inOrg(ctx context.Context, orgID int64, fn func(context.Context) error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		previous, err := db.SelectOne[string](ctx, "select coalesce(current_setting('app.org_id', true), '')")
		if err != nil {
			return err
		}
		if err := setOrgID(ctx, strconv.FormatInt(orgID, 10)); err != nil {
			return err
		}
		if err := fn(ctx); err != nil {
			return err
		}
		return setOrgID(ctx, previous)
	})
}

func setOrgID(ctx context.Context, orgID string) error {
	_, err := db.SelectOne[string](ctx, "select set_config('app.org_id', ?, true)", orgID)
	return err
}
