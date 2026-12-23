package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createLinkedAccountsTable holds the accounts people signed in to at apps such
// as GitHub. A row belongs to a membership, so it goes when the person leaves.
func createLinkedAccountsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "linked_accounts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("org_id").Constrained().CascadeOnDelete()
		table.BigInteger("user_id")
		table.Text("provider_id")
		table.Text("label")
		table.Text("state")
		table.Binary("kid")
		// The access and refresh token, sealed together.
		table.Binary("ciphertext")
		table.SmallInteger("key_version")
		table.BigInteger("credential_revision").Default(1)
		// Null when the app doesn't say.
		table.Timestamp("access_expires_at").Nullable()
		// Someone is refreshing until then. A refresh token works once.
		table.Timestamp("refreshing_until").Nullable()
		table.Timestamp("created_at")
		table.Timestamp("updated_at")
		table.Timestamp("last_used_at").Nullable()

		table.Foreign("org_id", "user_id").References("memberships", "org_id", "user_id").CascadeOnDelete()
		table.Unique("org_id", "user_id", "provider_id")
		table.Unique("org_id", "id")
		table.Check("linked_accounts_state_check", "state in ('active', 'expired')")
		table.Check("linked_accounts_kid_check", "octet_length(kid) = 16")
		table.Check("linked_accounts_key_version_check", "key_version >= 1")
		table.Check("linked_accounts_credential_revision_check", "credential_revision >= 1")
	}); err != nil {
		return err
	}

	return isolateByOrg(ctx, "linked_accounts")
}
