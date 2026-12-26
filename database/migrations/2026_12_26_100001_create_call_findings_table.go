package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createCallFindingsTable keeps what was found in a call's result: the rule and
// the place, never the text. secrets_status says how far the result was checked,
// and is null for older calls and for those without a result.
func createCallFindingsTable(ctx context.Context) error {
	statements := []string{
		"set local lock_timeout = '2s'",
		`alter table calls add column secrets_status text,
			add constraint calls_secrets_status_check check (secrets_status in ('clean', 'redacted', 'unchecked'))`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	if err := schema.Create(ctx, "call_findings", func(table *schema.Blueprint) {
		table.ForeignID("org_id").Constrained().CascadeOnDelete()
		table.ForeignID("call_id").Constrained().CascadeOnDelete()
		table.Integer("position")
		table.Text("rule")
		table.Text("confidence")
		table.Text("place")
		table.Boolean("removed")

		table.Primary("call_id", "position")
		table.Index("org_id", "call_id")
		table.Check("call_findings_confidence_check", "confidence in ('high', 'medium')")
		table.Check("call_findings_place_check", "char_length(place) <= 200")
	}); err != nil {
		return err
	}
	if err := isolateByOrg(ctx, "call_findings"); err != nil {
		return err
	}
	_, err := db.Exec(ctx, "revoke update, delete, truncate on call_findings from app")

	return err
}
