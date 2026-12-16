// Package db embeds the SQL migrations in the binary.
package db

import "embed"

//go:embed migrations/*.sql
var Migrations embed.FS
