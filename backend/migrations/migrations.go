// Package migrations holds the database schema as golang-migrate migrations.
// They are embedded into the server binary and applied on startup (see
// internal/database.Migrate), so schema changes need no manual steps.
//
// To change the schema, add a new pair of files with the next sequence
// number; never edit a migration that has already been released:
//
//	migrate create -ext sql -dir migrations -seq <name>
//	# or by hand: 00000N_<name>.up.sql and 00000N_<name>.down.sql
//
// Each file runs as a single implicit transaction, so a failing migration
// leaves no partial changes. Statements that cannot run inside a transaction
// (e.g. CREATE INDEX CONCURRENTLY) need a migration of their own.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
