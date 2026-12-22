package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createOauthTokensTable holds access and refresh tokens, told apart by their
// prefix, which is part of the hash.
func createOauthTokensTable(ctx context.Context) error {
	if err := schema.Create(ctx, "oauth_tokens", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("org_id").Constrained().CascadeOnDelete()
		table.BigInteger("grant_id")
		table.Text("hash").Unique()
		table.Timestamp("expires_at")
		// When a refresh token was exchanged for new tokens. Never set on an access token.
		table.Timestamp("used_at").Nullable()
		table.Timestamp("created_at")

		table.Foreign("org_id", "grant_id").References("oauth_grants", "org_id", "id").CascadeOnDelete()
		table.Index("org_id", "grant_id")
		table.Index("expires_at")
	}); err != nil {
		return err
	}

	return isolateByOrg(ctx, "oauth_tokens")
}
