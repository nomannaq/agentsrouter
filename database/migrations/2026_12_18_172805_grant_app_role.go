package migrations

import (
	"context"

	"go.laravel.com/db"
)

// grantAppRole lets the ordinary app role use the public schema. The role must
// exist first: make up creates it in development, and production creates it by
// hand. Migrations must run as the owner role.
func grantAppRole(ctx context.Context) error {
	statements := []string{
		"grant usage on schema public to app",
		"grant select, insert, update, delete on all tables in schema public to app",
		"grant usage, select on all sequences in schema public to app",
		"alter default privileges in schema public grant select, insert, update, delete on tables to app",
		"alter default privileges in schema public grant usage, select on sequences to app",
		"revoke all on table migrations from app",
		"revoke all on sequence migrations_id_seq from app",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
