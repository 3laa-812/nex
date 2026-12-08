# ADR 0001: One monorepo, modular-monolith backend

Status: accepted (2026-12-08)

## Decision
One repository `nex/` with `backend/` (Go), `frontend/` (Next.js), `deploy/`,
`docs/` and `.github/workflows/`. The OpenAPI file at
`backend/api/openapi.yaml` is the single contract; the frontend generates its
types from it in CI, so a breaking API change fails the frontend build in the
same PR.

The backend is a modular monolith: one Go module, one Postgres database with
one schema per module, and four binaries (`api`, `ws`, `worker`, `migrate`)
built from the same code.

## Why
- One team, early product: atomic API + UI changes, one CI, one review.
- Module boundaries (schemas, app-layer APIs, events via outbox) keep a later
  split into services possible without paying for it now.

## Consequences
- CI is path-filtered per app.
- Modules must not import each other's adapters or read each other's tables
  (enforced in review and by depguard where possible).
