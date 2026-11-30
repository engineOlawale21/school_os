// Package migrations embeds the immutable database migration history.
package migrations

import "embed"

// Files contains Goose SQL migrations.
//
//go:embed *.sql
var Files embed.FS
