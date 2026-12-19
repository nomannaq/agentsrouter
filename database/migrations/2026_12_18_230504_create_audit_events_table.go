package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createAuditEventsTable(ctx context.Context) error {
	// actor_key_id is not a column yet: nothing changes accounts with an API key.
	if err := schema.Create(ctx, "audit_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("org_id").Constrained().CascadeOnDelete()
		// No foreign keys on the actor or the target: deleting a user or a key leaves the id.
		table.ForeignID("actor_user_id").Nullable()
		table.String("action")
		table.ForeignID("target_id").Nullable()
		table.String("role").Nullable()
		table.Timestamp("created_at")

		table.Check("audit_events_action_check", "action in ('org.created', 'org.renamed', 'key.created', 'key.revoked', 'invitation.sent', 'invitation.revoked', 'invitation.accepted', 'member.role_changed', 'member.removed', 'member.left')")
		table.Check("audit_events_role_check", "role in ('owner', 'admin', 'member')")
	}); err != nil {
		return err
	}

	// Index() cannot express a descending order.
	statements := []string{
		"create index audit_events_org_id_created_at_id_index on audit_events (org_id, created_at desc, id desc)",
		"alter table audit_events enable row level security",
		"create policy audit_events_isolation on audit_events for all using (org_id = nullif(current_setting('app.org_id', true), '')::bigint) with check (org_id = nullif(current_setting('app.org_id', true), '')::bigint)",
		"revoke update, delete, truncate on audit_events from app",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
