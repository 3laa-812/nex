# Context brief — read before implementing (2026-12-10)

Sources read in full: `AGENTS.md`, `.perch/PERCH.md`, `docs/AGENT_BACKEND_PROMPT.md`,
`docs/VERSIONS.md`, `docs/adr/0001-monorepo.md`, `docs/adr/FRD.md`,
`docs/BE/00`–`12` + `AGENTS.md` + `PROGRESS.md` + `Backend-System-Design.md`,
`docs/FE/Frontend-System-Design.md`, `frontend/AGENTS.md`,
`.perch/notion/biz.md` (Career Proof Network business plan),
`.perch/notion/frd.md` (FRD v0.2).

## What the product is
NEX — Career Proof Network for Arabic-first (RTL) Egyptian university students,
engineering tracks first. Six-step loop: Explore (Career Simulations) → Identify
(Skills Gap) → Practice (Missions) → Verify (Mentor/Peer review) → Prove (Proof
Profile) → Connect (Opportunities). Mentorship + Study Rooms + roadmaps are the
retention layer inside the same loop, not a separate product.

## Backend shape (fixed by the docs)
- Go 1.27 modular monolith, four binaries: `api`, `ws`, `worker`, `migrate`.
- PostgreSQL is the only source of truth (outbox + River jobs live there);
  Redis for cache/rate limits/presence/pub-sub; S3-compatible storage for files.
- One schema per module; no cross-schema FKs; modules talk through `app` ports
  or events. `platform` never imports `modules`.
- Contract first: `backend/api/openapi.yaml` → `make generate` → implement.
- UUIDv7 ids, timestamptz UTC, `text` + CHECK for states, `jsonb {ar,en}` for
  bilingual content, goose migrations (forward-only), keyset pagination,
  problem+json, `Idempotency-Key`, ETag/If-Match, `/v1` base path.
- Money is `int64` minor units + currency. Never float.
- Evidence is append-only (trigger + privileges). Confidence/gap/profile are
  rebuildable projections.

## Non-negotiables to test
- 100 parallel bookings of one slot → 1 success, 99 × `409 slot_taken`.
- 100 joins of a 10-seat room → exactly 10 successes.
- Reviewer capacity never exceeded; no double assignment.
- 50 parallel replays of one `Idempotency-Key` → one effect.
- Parallel refresh with a reused token revokes the family.
- Integration tests use testcontainers (real Postgres/Redis) via `testkit`.

## Scope
B1 = MVP only. Out: payments/ledger, Pro, Live Defense, Quick Match, WhatsApp,
employer module, university dashboards, NATS, LiveKit, OpenSearch, sharding,
multi-region, native apps.

## Where the code actually is (verified 2026-12-10)
- M0 complete (T1–T9). M1-T1 outbox/relay/River, T2 idempotency, T3 auth core,
  T4 rate limiter: done and green.
- M1-T5 flags: package written (`internal/platform/flags`, 748 lines, unit +
  testcontainers integration tests pass) but **not wired into `cmd/api` or
  `cmd/worker`, and still `[ ]` in `PROGRESS.md`**.
- M1-T6 media, M1-T7 audit/partitions/cleanup, M1-T8 caching helpers: not started
  (no `media`, `audit`, `cache` packages exist).
- M2–M14: not started. `internal/modules/*` are `doc.go` stubs.
- `go build ./...` and `go test -short ./...` are green. `go` is at
  `/usr/local/go/bin` (not on the default PATH in this shell).
- Local Postgres 5432 is taken by another project; integration tests use
  testcontainers, so this does not block work. Local compose is
  `deploy/local/compose.yaml` (Postgres 19, Redis 8.12, SeaweedFS 4.57, Mailpit).

## Order of work
M1-T5 wire → M1-T6 → M1-T7 → M1-T8 → M2 identity → M3 catalog → then the three
parallel tracks in `07-implementation-plan.md` §2.
