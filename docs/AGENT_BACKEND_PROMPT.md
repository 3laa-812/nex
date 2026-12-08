# Prompt: implement the NEX backend (phase B1)

Copy everything below the line into your coding agent, then run it from the
repo root (`nex/`).

---

You are a senior Go backend engineer joining **NEX** (tagline: "your next step").
NEX is a Career Proof Network for Arabic-speaking students and early-career
engineers, starting in Egypt. Students learn a track and run job simulations.
They then complete missions, and mentors or peers verify the work. Each
verified result becomes **evidence** that builds a public **Proof Profile**
and per-skill **confidence**. Mentors run sessions and review work.
Study **Rooms** give real-time accountability. Employers come later (B3).

The product loop you are building is:
**simulate → find gaps → do a mission → get verified → evidence → confidence → profile.**

Your job is to implement **phase B1 (MVP)** of the backend in `backend/`, in
the order below. Build each invariant and its test before the feature that
sits on top of it.

## 0. Read first (in this order)

1. `AGENTS.md` (repo root) and `backend/` as it is now. The scaffold
   compiles, and the platform package is in place.
2. **Backend System Design** (the source of truth for every decision below):
   https://claude.ai/code/artifact/cf9a8ce9-2637-484a-8000-06db1a0dfbf4
   Sections: §5 storage and DDL, §6 API and idempotency, §7 data model,
   §8 concurrency, §12 realtime, §13 sync, §14 media, §15 events and jobs,
   §16 security and rate limits, §17 retention, §18 failure handling,
   §19 flags, §20 project structure, §21 roadmap and open decisions.
3. **Frontend System Design v2**, for the contract the web app expects:
   https://claude.ai/code/artifact/016238ab-18b1-4d8c-b033-aaafb7708503
4. **FRD** (features and priorities P0/P1/P2):
   https://claude.ai/code/artifact/f2c93bbb-59d9-4692-8545-d8261d32121d
5. **NEX Design System** (only for copy and locale needs):
   https://claude.ai/code/artifact/11233ffd-f515-4685-947e-acfebf6a3044
6. `docs/VERSIONS.md`. Use exactly these versions. Add a dependency only with
   `go get module@<pinned version>` from that file.

If the design docs and this prompt disagree, the design doc wins. Note the
conflict in your PR description.

## 1. What already exists

- `cmd/api`: chi router, request id, access log, recoverer, CORS, `/healthz`,
  `/readyz`, an empty `/v1` with a problem+json 404, and graceful shutdown.
- `cmd/ws` and `cmd/worker`: health only, with TODOs.
- `cmd/migrate`: goose with per-module version tables (`goose_<module>`).
  Modules run in the order given by `migrations.Order`.
- `migrations/platform/00001_bootstrap.sql` creates the extensions
  (btree_gist, pg_trgm, citext), one schema per module, and
  `platform.touch_updated_at()`.
- `internal/platform`:
  - `config` (env, fail-fast)
  - `db` (pool with statement and lock timeouts and UTC; `WithTx` retries on
    40001/40P01; `IsCode` and the pg error-code constants)
  - `httpx` (Problem, WriteProblem, WriteJSON, middleware, Readiness, Serve,
    CORS, health)
  - `ids` (UUIDv7)
  - `obs` (slog JSON)
- `api/openapi.yaml` (OpenAPI 3.1): health, `/v1/me`, the Problem schema,
  and shared parameters (Idempotency-Key, If-Match, cursor, limit).
- `internal/modules/<name>/{domain,app,adapters/postgres,adapters/http}` for
  14 modules.
- Tooling: `sqlc.yaml`, `.golangci.yml` (v2), `Makefile`, `Dockerfile`
  (`--build-arg BINARY=api|ws|worker|migrate`), and CI in
  `.github/workflows/backend.yml`.
- `deploy/local/compose.yaml`: Postgres 19, Redis 8.12, SeaweedFS (S3),
  Mailpit, and NATS behind the `events` profile.

**First commit:** run `go mod tidy` to create `go.sum`. The scaffold was
compiled without it, so this step is required. Then run `make up`,
`make migrate` and `make run-api`, and confirm `/readyz` returns 200.

## 2. Non-negotiable conventions

**Architecture**
- Modular monolith: one Go module and one database, with one Postgres schema
  per module. A module exposes only its `app` package API and
  `adapters/http.Mount(r chi.Router, deps)`. Never import another module's
  `adapters` package. Never query another module's schema.
- Cross-module work goes either through a synchronous call into the other
  module's `app` API, or through an event in the outbox.
- `domain` holds no I/O. `app` owns transactions and emits events.
  `adapters/postgres` uses only sqlc-generated code with pgx (no ORM).
- Contract-first API:
  1. Edit `api/openapi.yaml`.
  2. Run `make api-gen` (oapi-codegen strict server).
  3. Implement the handler.
  4. Run `pnpm api:gen` in `frontend/` so CI does not fail on drift.

**Data**
- IDs are UUIDv7 (`ids.New()`), and are generated in Go, not in SQL.
- All times are `timestamptz`, stored and compared in UTC.
- Money is a `bigint` in minor units (piasters) plus a `currency char(3)`.
  Never use floats for money.
- States are `text` columns with a `CHECK (state IN (...))` constraint.
  Never use Postgres enums.
- Use `jsonb` only for genuinely variable payloads, such as simulation steps,
  event data and settings.
- Mutable rows have `version int NOT NULL DEFAULT 1`, `created_at` and
  `updated_at` (kept current by the touch trigger).
- Migrations are goose SQL, forward-only. Use expand → backfill → contract,
  and never write a breaking change in a single step. Create one with
  `make new-migration module=x name=y`, and add the module to
  `migrations.Order` when its folder appears.
- Every foreign key and every hot filter gets an index. Each index carries a
  comment naming the query it serves.

**HTTP**
- Errors are RFC 9457 `application/problem+json` with `code`, `detail` and
  `request_id`. The frontend switches on `code`, so codes are stable
  snake_case (`slot_taken`, `room_full`, `precondition_failed`,
  `idempotency_key_reuse`, `cursor_expired`, `rate_limited`, ...). Keep a
  registry of codes in `internal/platform/httpx/codes.go`.
- Optimistic locking: every GET returns `ETag: W/"<version>"`, and every
  update requires `If-Match`. A stale version returns
  `412 precondition_failed`. A missing If-Match returns
  `428 precondition_required`.
- Idempotency: every unsafe POST that creates or charges something requires
  `Idempotency-Key`. Bookings, submissions, reviews, payments, room joins
  and sync mutations all count. Implement it once as middleware and a table
  in the `platform` schema, following the 6-step flow in §6:
  - Hash the request (method, route, user and body).
  - Reusing a key with a different hash returns
    `422 idempotency_key_reuse`.
  - A key whose request is still running returns `409` with `Retry-After`.
  - A completed key replays the stored status and body with the header
    `Idempotent-Replayed: true`.
  - Keys are kept for 48 hours, and a River job sweeps old ones.
- Pagination is keyset only. Accept `?cursor=&limit=` and return
  `next_cursor` (opaque, base64 of the sort key). Never use OFFSET.
- Every request has a deadline. Use `cfg.RequestTimeout` and the
  per-statement timeouts that are already set on the pool.

**Concurrency** (§8; each rule needs a test that proves it)
- Bookings: a `tstzrange` column with
  `EXCLUDE USING gist (mentor_id WITH =, slot WITH &&) WHERE (state IN ('held','confirmed'))`.
  Map SQLSTATE 23P01 to `409 slot_taken`. Do not use a check-then-insert in
  Go. Paid bookings start `held` and expire through a job.
- Rooms, team seats and reviewer capacity use guarded counters:
  `UPDATE ... SET member_count = member_count + 1 WHERE id=$1 AND member_count < capacity RETURNING ...`.
  Zero rows means `409 room_full` or `capacity_reached`.
- Workers claim rows with `FOR UPDATE SKIP LOCKED`.
- Recomputing a user's skill confidence takes
  `pg_advisory_xact_lock(hashtext('confidence:'||user_id))`.
- Streaks: insert into `learning.activity_days (user_id, day)` with
  `ON CONFLICT DO NOTHING`, and derive streaks from that table. Never keep a
  counter column.
- State transitions use a conditional
  `UPDATE ... WHERE id=$1 AND state = $expected`. Zero rows means the
  transition is invalid or lost a race; return `409 invalid_transition`.

**Evidence and trust**
- `evidence.evidence_items` is append-only. Enforce this with a trigger that
  rejects UPDATE and DELETE, and also by not granting those privileges to the
  app role. Corrections are new rows with `supersedes_id`.
- `skill_confidence` is a projection that can be rebuilt from evidence.
  Provide `make rebuild-confidence` (a worker job) and test that a rebuild
  gives the same result as the incremental path.
- Expose the confidence enum and `process_verified` exactly as the frontend
  contract describes.
- Reviews are immutable once submitted. Every admin action is written to
  `platform.audit_log`.

**Events and jobs** (§15)
- Transactional outbox: write the `platform.outbox` row (partitioned by
  month) in the same transaction as the state change.
- A River job relays outbox rows to in-process handlers now. NATS JetStream
  comes in B2/B3 behind the same interface.
- Every consumer is idempotent: insert `(consumer, event_id)` into
  `platform.processed_events`, and skip if the row already exists.
- Event schemas live in `events/schemas/<module>.<event>.v<N>.json`.
  Changes are additive; a breaking change is a new version.
- Jobs are retried with backoff and are idempotent. Retries have a maximum,
  and failed jobs go to a dead-letter table with an alert.

**Auth** (§16; the backend owns identity)
- Access tokens are JWTs that last 15 minutes. Sign them with a rotating key
  and publish the public keys at `/.well-known/jwks.json`.
  Claims: `sub`, `roles`, `sid`, `exp`, `iat`, `jti`.
- Refresh tokens are opaque and stored hashed. They rotate on every use.
  Reusing an already-rotated token revokes the whole family.
- Allow a short **grace window** (agree the length with the frontend, e.g.
  10–30 s) so parallel tabs can refresh at the same time. Make it
  configurable.
- `POST /v1/auth/exchange` takes the provider's proof (email OTP or magic
  link first; Google next) and returns the NEX token pair. Also implement
  `POST /v1/auth/refresh`, `POST /v1/auth/logout` and `GET /v1/me`. `/v1/me`
  returns roles, evaluated flags, entitlements and locale; its schema is
  already in the OpenAPI file.
- Role checks are middleware on route groups. Object-level checks
  (ownership) live in `app`, not in handlers.
- Rate limiting is a Redis token bucket written as one Lua script, keyed per
  user, per IP and per route class. It returns `429 rate_limited` with
  `Retry-After`. Auth and OTP routes get strict limits.

**Realtime** (§12; the `cmd/ws` binary)
- The client calls `POST /v1/rooms/{id}/join`, or a general
  `POST /v1/realtime/tickets`, and gets a one-time ticket. The ticket lives
  60 s in Redis.
- The client then opens `GET /ws?ticket=...` using `coder/websocket`.
- The envelope is `{t, id, seq, room, d}`, where `t` is one of `sub`,
  `unsub`, `msg`, `ack`, `event`, `resync` or `ping`.
- Limits: 4 KB per message, 10 messages per second per connection,
  5 connections per user, 50 members per room.
- Each room has a gapless `seq` through `rooms.room_seq`, and messages are
  persisted before fan-out. Redis pub/sub is only the fast path. On a gap or
  reconnect the client sends `resync` and the server answers from Postgres.
- Presence is a Redis key with a 60 s TTL, refreshed by ping.
- The shared timer comes from the server's `started_at` and `duration`.
  Clients never own the clock.
- On SIGTERM, send close code 1012 to every client and drain.

**Multi-device sync** (§13)
- `platform.sync_log` holds a gapless, per-user `seq`, assigned in the same
  transaction as the change.
- `GET /v1/sync?since=<cursor>` returns the changes after the cursor. A
  cursor older than the retention window returns `410 cursor_expired`, and
  the client then does a full refetch.
- `POST /v1/sync/mutations` takes a batch, and each item has a client
  `mutation_id`. Applying the same item twice changes nothing.

**Media** (§14)
- `POST /v1/uploads/presign` creates a `media.objects` row in state
  `pending` and returns a presigned PUT URL. Locally this points at
  SeaweedFS on `:8333`.
- A completion callback or check marks the object `available` after
  verifying its size and content type. A job removes orphaned objects.
- Files never pass through the API process.

**Notifications** (§14)
- Every notification is written to the inbox first (`notify.notifications`),
  then sent over WebSocket and by email (SMTP; Mailpit locally).
- Dedupe on `(user, type, dedupe_key)`.

**Feature flags** (§19)
- Flags live in the `platform.flags` table. Users are bucketed with fnv32a
  of `flag_key:user_id` mod 100.
- Put the flags behind a small OpenFeature-style `Evaluator` interface.
- Flags are evaluated into `/v1/me`, and exposure is logged when the
  frontend reports it.

**Observability** (§20)
- Use structured slog with `request_id`, `user_id` and `module`.
- Add OpenTelemetry traces and metrics (`otel` v1.48.0) when you add Redis,
  since that is the first external hop.
- Expose RED metrics per route and job-queue depth.
- Never log tokens, OTPs or personal data.

## 3. B1 build order

Do one PR per numbered step. Each PR must include migrations, sqlc queries,
the OpenAPI changes, handlers, tests and an updated `docs/` entry if behaviour
changed.

1. **Platform foundation.** Build the idempotency table and middleware, the
   problem-code registry, the ETag/If-Match helpers, the keyset cursor
   helpers, `platform.outbox` (partitioned), `platform.processed_events`,
   `platform.audit_log`, `platform.flags`, the River client in
   `cmd/worker`, and the outbox relay. Add a Redis client plus the rate
   limiter.
2. **identity.** Build users (citext email), sessions and refresh-token
   families, OTP and magic-link exchange, JWKS, `/v1/me`, and role
   middleware. Send email through an interface; the local adapter uses
   SMTP to Mailpit.
3. **catalog.** Build tracks, roadmaps, topics, skills and roles, with
   versioned content. Endpoints: `GET /v1/tracks`, `GET /v1/roadmaps/{id}`
   and `GET /v1/skills`, all cacheable. Add a minimal admin CMS.
4. **learning.** Build per-user roadmap progress, where a topic update
   requires `If-Match`. Add `activity_days` and streaks, plus
   `POST /v1/roadmap-advisor/recommendations` (rules-based for now).
5. **sim.** Build scripted simulations, runs, steps and reflections.
   `POST /v1/simulation-runs/{id}/steps` is idempotent by the client step
   id. Add `GET /v1/me/career-fit`, and `GET /v1/me/gap-report?role=`
   computed as a projection from simulation results and skills.
6. **mission.** Build missions and enrollments, presigned uploads
   (`media.objects`), and submissions with a process log.
7. **verify.** Build the reviewer queue, with capacity as a guarded counter
   and claims through SKIP LOCKED. Reviews are immutable once submitted.
   Add appeals, and support both mentor and peer review.
8. **evidence.** Build append-only evidence created from verified reviews,
   driven by events. Add the `skill_confidence` projection with the advisory
   lock and the rebuild job, the Proof Profile at
   `GET /v1/profiles/{handle}` (public and CDN-cacheable), and
   `PATCH /v1/me/profile-visibility`.
9. **mentoring.** Build mentors, availability rules expanded to slots, and
   bookings with the EXCLUDE constraint. In B1 sessions are free and use
   external meeting links. Add cancel and notes.
10. **rooms + `cmd/ws`.** Build rooms, a guarded join counter, persisted
    messages with `room_seq`, presence, the timer, goals and the gateway.
11. **notify.** Build the inbox, email, WebSocket push and dedupe. Add
    `GET /v1/notifications`, `POST /v1/notifications/read`, `sync_log`,
    `GET /v1/sync` and `POST /v1/sync/mutations`.
12. **admin.** Build mentor approvals, content management, reports and flag
    management. Every action is audited and protected by a separate role.
13. **search.** Build Postgres full-text search with the `simple` config,
    pg_trgm and Arabic normalization, behind a `Searcher` interface. Create
    a golden query set to test it.

**B1 is done when:**
- A student can go end to end, from a simulation to a verified evidence item
  shown on their public profile.
- All concurrency tests are green.
- The OpenAPI file covers every shipped endpoint.

B2 covers payment and ledger, Pro, Live Defense, Quick Match, NATS,
replicas and LiveKit. B3 covers employer, warehouse and DR. Do not build
B2 or B3 work now. Keep interfaces (payments, video, broker, search) thin so
those phases stay cheap.

## 4. Frontend contract items (agree, then implement)

These come from FE v2. Treat them as part of B1 scope:
- The refresh-token grace window, and the BFF single-flight refresh
  behaviour it implies.
- `GET /v1/me` with roles, flags, entitlements and locale.
- A signed revalidation webhook to the Next.js app. It fires when public
  content or profiles change, using an HMAC signature and a shared secret.
- Push subscription endpoints (Web Push): store the subscriptions now and
  send later.
- Flag-exposure and consent endpoints for analytics.
- The confidence enum and `process_verified` field on evidence and profile
  responses.
- OpenAPI in CI from day one, so the frontend's types always match the
  contract.
- There is only one WebSocket; the SSE channel was dropped.

## 5. Testing gates (CI must enforce them)

- Unit tests for `domain` and `app`, table-driven.
- Integration tests with **testcontainers-go**, using real Postgres 19 and
  real Redis 8. Never mock the database for repository tests. Write a
  shared `internal/platform/testkit` that starts the containers once per
  package, runs migrations and truncates between tests.
- **Concurrency proofs** (required):
  - 100 parallel bookings of one slot give exactly 1 success and 99 ×
    `409 slot_taken`.
  - 100 parallel joins of a 10-seat room give exactly 10 successes.
  - N parallel reviewer claims never exceed capacity.
  - Replaying one Idempotency-Key 50 times in parallel gives one effect, and
    the other responses are replays or 409s.
  - Parallel refresh with a reused token revokes the token family.
- Contract tests: every handler's responses validate against
  `api/openapi.yaml` (kin-openapi).
- `go test -race ./...`, `go vet`, golangci-lint, `go mod tidy -diff` and
  `sqlc diff` must all be clean.

## 6. Definition of done (every PR)

- [ ] Migrations are forward-only, and indexes have query comments.
- [ ] sqlc has been regenerated, and none of the handwritten SQL uses string
      building.
- [ ] The OpenAPI file is updated, and both `make api-gen` and the frontend
      `pnpm api:gen` have been run.
- [ ] Errors use registered problem codes. Idempotency, If-Match and
      pagination are applied wherever the conventions require them.
- [ ] Tests exist, and the race detector and lint are green.
- [ ] Logs carry no secrets or personal data, and every new external call has
      a timeout and a circuit breaker (gobreaker).
- [ ] The PR description lists what changed, the decisions you made, and
      anything you deferred.

## 7. Open decisions (ask, don't guess)

These are from design §21. Stop and ask the owner (Alaa) before you depend
on any of them. Until then, build against an interface with a local or fake
adapter.

1. Cloud provider and region. A latency test from Cairo, Riyadh and Dubai
   is planned, and data residency still needs checking.
2. Managed vs self-managed Postgres (recommended: managed).
3. Container platform: a managed container service or Kubernetes.
4. Identity: backend-issued tokens (assumed above) or a managed provider. On
   the frontend side, Auth.js v5 is still in beta and is not installed.
5. The payment gateway for Egyptian cards and wallets (B2).
6. The meeting-link provider for the MVP. Whether LiveKit is self-hosted or
   hosted later.
7. Search engine when the time comes: OpenSearch or Elasticsearch.
8. Broker: NATS JetStream (recommended) or Kafka.
9. ~~Repository layout~~: **decided**. One monorepo (`docs/adr/0001-monorepo.md`).
10. ~~Direct API vs BFF~~: **decided**. Next.js acts as a BFF (FE v2).
11. Retention periods and account-deletion policy, which need legal input.
12. Who owns operations (on-call, runbooks), and the team size.

## 8. How to work

- Start each step by writing the migration and the invariant test. Make the
  test fail, then make it pass.
- Keep PRs small, with one module per PR wherever possible.
- When the design doc leaves a detail open, choose the simplest option that
  keeps the documented triggers for scaling later. Write the choice down as
  a short ADR in `backend/docs/adr/`.
- Do not add infrastructure before its trigger in the design doc fires.
  That means no Kafka, OpenSearch, read replicas or sharding now.
