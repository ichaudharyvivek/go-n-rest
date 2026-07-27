// Package migrations embeds the SQL migration files applied by cmd/migrate.
package migrations

import "embed"

// FS holds the embedded goose SQL migrations.
//
// We use `go:embed *.sql` to bundle all raw database migration files directly
// into the compiled Go binary. This creates a self-contained executable that
// can run migrations at deployment without relying on external file paths or
// runtime directory mounts.
//
// Note: Programmatic Go migrations (*.go) do not need to be embedded here;
// they are compiled natively into the binary and registered via init().
//
//go:embed *.sql
var FS embed.FS
