package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createInvitationsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "invitations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("org_id").Constrained().CascadeOnDelete()
		table.String("email")
		table.String("role")
		table.String("token_hash").Unique()
		table.String("state").Default("pending")
		table.ForeignID("invited_by").Nullable().References("users").NullOnDelete()
		table.Timestamp("expires_at")
		table.Timestamp("accepted_at").Nullable()
		table.Timestamps()

		table.Check("invitations_role_check", "role in ('owner', 'admin', 'member')")
		table.Check("invitations_state_check", "state in ('pending', 'accepted', 'revoked', 'expired')")
		table.Check("invitations_accepted_at_check", "(state = 'accepted') = (accepted_at is not null)")
		table.Index("org_id")
	}); err != nil {
		return err
	}

	// The schema builder has no partial indexes. One pending invite per org and email.
	statements := []string{
		"create unique index invitations_org_email_pending_unique on invitations (org_id, email) where state = 'pending'",
		"alter table invitations enable row level security",
		"create policy invitations_isolation on invitations for all using (org_id = nullif(current_setting('app.org_id', true), '')::bigint) with check (org_id = nullif(current_setting('app.org_id', true), '')::bigint)",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
