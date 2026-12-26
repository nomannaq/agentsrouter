package relay

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"

	"app/internal/orgdb"
)

// maxListedFindings is how many of the latest findings a page gets.
const maxListedFindings = 100

// RecordedFinding is something found in the input or the result of a call.
type RecordedFinding struct {
	CallID    int64     `db:"call_id"`
	CreatedAt time.Time `db:"created_at"`
	// APIKeyID is nil once the key's row is gone.
	APIKeyID   *int64 `db:"api_key_id"`
	ProviderID string `db:"provider_id"`
	ToolID     string `db:"tool_id"`
	Rule       string `db:"rule"`
	Place      string `db:"place"`
	Removed    bool   `db:"removed"`
	InInput    bool   `db:"in_input"`
}

// Findings lists the org's latest secrets and hidden texts, newest first.
func (s *Service) Findings(ctx context.Context, orgID int64) ([]RecordedFinding, error) {
	return s.findings(ctx, orgID, false)
}

// Flagged lists the org's latest results that may hold instructions to the
// agent, newest first.
func (s *Service) Flagged(ctx context.Context, orgID int64) ([]RecordedFinding, error) {
	return s.findings(ctx, orgID, true)
}

func (s *Service) findings(ctx context.Context, orgID int64, injection bool) ([]RecordedFinding, error) {
	var found []RecordedFinding
	err := orgdb.Transaction(ctx, orgID, func(ctx context.Context) error {
		var err error
		found, err = db.Select[RecordedFinding](ctx, `
			select calls.id as call_id, calls.created_at, calls.api_key_id, calls.provider_id, calls.tool_id,
				call_findings.rule, call_findings.place, call_findings.removed, call_findings.in_input
			from call_findings
			join calls on calls.id = call_findings.call_id
			where call_findings.org_id = ? and (call_findings.rule = ?) = ?
			order by call_findings.call_id desc, call_findings.position
			limit ?`, orgID, RuleInjection, injection, maxListedFindings)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("relay: findings: %w", err)
	}

	return found, nil
}

// insertFindings needs the transaction that inserts the call.
func insertFindings(ctx context.Context, orgID, callID int64, findings []Finding) error {
	for i, f := range findings {
		if _, err := db.Exec(ctx, `
			insert into call_findings (org_id, call_id, position, rule, confidence, place, removed, in_input)
			values (?, ?, ?, ?, ?, ?, ?, ?)`, orgID, callID, i, f.Rule, f.Confidence, f.Place, f.Removed, f.InInput); err != nil {
			return err
		}
	}

	return nil
}
