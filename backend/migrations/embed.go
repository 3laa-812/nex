// Package migrations embeds every module's goose migrations. Each module owns
// one folder (= one Postgres schema) and its own goose version table, so
// modules can migrate independently. Forward-only; expand -> migrate -> contract.
package migrations

import "embed"

// FS holds <module>/NNNNN_name.sql files.
//
//go:embed */*.sql
var FS embed.FS

// Order is the order modules migrate in. platform first (extensions, schemas,
// outbox, idempotency); later modules may reference earlier ones only.
// Add a module here when you add its folder.
var Order = []string{
	"platform",
	"identity",
	"catalog",
	"learning",
	"sim",
	"mission",
	// "verify",
	"evidence",
	// "mentoring", "rooms", "notify", "payment", "search",
	// "admin", "employer",
}
