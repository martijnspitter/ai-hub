// Package migrations embeds the SQL migrations so the hub binary is self-contained.
package migrations

import "embed"

// FS holds all goose migrations, applied in version order on startup.
//
//go:embed *.sql
var FS embed.FS
