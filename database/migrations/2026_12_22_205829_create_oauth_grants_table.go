package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createOauthGrantsTable holds one row per sign-in: someone allowed an app, and
// it got a code to exchange for tokens. An app has several when it is used on
// several machines.
func createOauthGrantsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "oauth_grants", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("org_id").Constrained().CascadeOnDelete()
		table.BigInteger("api_key_id")
		table.Text("code_hash").Unique()
		// The S256 challenge: only the app that asked for the code can use it.
		table.Text("code_challenge")
		table.Text("redirect_uri")
		table.Timestamp("code_expires_at")
		table.Timestamp("code_used_at").Nullable()
		table.Timestamp("created_at")
		table.Timestamp("revoked_at").Nullable()

		table.Foreign("org_id", "api_key_id").References("api_keys", "org_id", "id").CascadeOnDelete()
		table.Unique("org_id", "id")
		table.Index("org_id", "api_key_id")
		table.Check("oauth_grants_code_challenge_check", "length(code_challenge) = 43")
	}); err != nil {
		return err
	}

	return isolateByOrg(ctx, "oauth_grants")
}

// isolateByOrg turns on row-level security: only the current org's rows are visible.
func isolateByOrg(ctx context.Context, table string) error {
	statements := []string{
		"alter table " + table + " enable row level security",
		"create policy " + table + "_isolation on " + table + " for all using (org_id = nullif(current_setting('app.org_id', true), '')::bigint) with check (org_id = nullif(current_setting('app.org_id', true), '')::bigint)",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
