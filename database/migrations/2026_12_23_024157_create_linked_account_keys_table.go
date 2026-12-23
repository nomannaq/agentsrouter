package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createLinkedAccountKeysTable says which API keys and connected apps may use a
// linked account. Without a row, one can't.
func createLinkedAccountKeysTable(ctx context.Context) error {
	if err := schema.Create(ctx, "linked_account_keys", func(table *schema.Blueprint) {
		table.BigInteger("org_id")
		table.BigInteger("linked_account_id")
		table.BigInteger("api_key_id")

		table.Primary("org_id", "linked_account_id", "api_key_id")
		table.Foreign("org_id", "linked_account_id").References("linked_accounts", "org_id", "id").CascadeOnDelete()
		table.Foreign("org_id", "api_key_id").References("api_keys", "org_id", "id").CascadeOnDelete()
		table.Index("org_id", "api_key_id")
	}); err != nil {
		return err
	}

	return isolateByOrg(ctx, "linked_account_keys")
}
