// Package mentoring is the mentoring module (Postgres schema "mentoring").
//
// Layout (hexagonal):
//
//	domain/            entities, value objects, invariants; no I/O
//	app/               use cases; transactions; emits outbox events
//	adapters/postgres/ sqlc queries + repositories
//	adapters/http/     chi handlers; exposes Mount(r chi.Router, ...)
//
// Other modules may import only this package's app API, never its adapters
// or tables. See docs/AGENT_BACKEND_PROMPT.md.
package mentoring
