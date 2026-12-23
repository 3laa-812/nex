# 07 — Implementation Plan (MVP)

Scope: FRD phase 1, all P0. Build in milestone order. Each milestone ends with a working, tested, deployable increment. Task ids (`M4-T2`) are used in commits and in `PROGRESS.md`.

## 0. Ground rules for execution

- One task per commit or PR. Follow the workflow in `AGENTS.md` section 4 (contract, migration, queries, domain, use case, adapters, tests, docs).
- A milestone is **done** only when its acceptance criteria hold and `make check` is green on a clean checkout.
- **Order matters for invariants:** before any feature built on an invariant (booking overlap, room seats, evidence immutability, reviewer capacity, idempotency), the constraint and its concurrency test land first.
- Stubs are allowed across milestones only behind a port with a fake, and each stub has a task that replaces it (listed in section 3).
- Parallel work is possible after M3 (see section 2). Agents working in parallel own whole modules and never edit another module's internals.

## 1. Milestones

### M0 — Bootstrap and tooling

Goal: an empty but production-shaped service that builds, tests, lints, migrates and runs.

- **M0-T1** Repo layout, `go.mod`, `Makefile`, `docker-compose.yml`, `.env.example`, `.golangci.yml`, `sqlc.yaml`, `Dockerfile`, CI workflow (copy from `10-scaffold-configs.md`).
- **M0-T2** `platform/config` (typed, validated, fail-fast), `platform/clock`, `platform/id` (UUIDv7), `platform/obs` (slog JSON, OpenTelemetry, Prometheus registry).
- **M0-T3** `platform/apperr` and `platform/httpx`: server with explicit timeouts, router, the middleware chain from `01-architecture.md` section 6, problem+json writer, `DecodeJSON`, keyset pagination helpers, `/healthz`, `/readyz`.
- **M0-T4** `platform/db`: pool configuration and stats metrics, `TxRunner` with retry on `40001`/`40P01`, tracing hook, test helper `dbtest.New(t)` (testcontainers Postgres, applies all migrations).
- **M0-T5** `cmd/migrate` (goose per module directory with per-module version table, then River migrations). Migration `platform/0001` from `03-database.md` section 2.
- **M0-T6** OpenAPI skeleton (`api/openapi.yaml`, `api/common.yaml`), `oapi-codegen` config, `make generate` leaves no diff, a `ping` operation wired end to end.
- **M0-T7** Architecture guard: `depguard` rules and an import-graph test that fail on cross-module imports and on `platform` importing `modules`.
- **M0-T8** `goleak` and `-race` wired into `make test`. First benchmark harness (`make bench`).
- **M0-T9** `platform/run` lifecycle supervisor (start servers and workers under one `errgroup`, signal handling, readiness flip, graceful drain with a deadline) and `platform/conc` helpers (bounded worker pool, partial-results fan-out helper). Tests prove clean shutdown with `goleak`.

Acceptance: `make up && make migrate && make run-api` serves health endpoints; CI is green; the architecture test fails when a forbidden import is added.

### M1 — Platform core

Depends on M0.

- **M1-T1** Outbox: `Appender`, partitioned table usage, relay loop with `SKIP LOCKED`, subscription registry, River client and worker `main`. Test: two relays never double-claim a row; a crash mid-batch re-delivers.
- **M1-T2** Idempotency middleware and store (section 6 of the system design, `04-api-contract.md` rules). Tests: replay returns stored response, hash mismatch gives `422`, in-flight gives `409`, crashed attempt can be taken over.
- **M1-T3** Auth core: EdDSA JWT signer and verifier, JWKS endpoint, `Principal`, RBAC middleware, policy helper type. Key rotation test.
- **M1-T4** Rate limiter: Redis Lua token bucket (script in `04`/system design), middleware, per-route classes, in-process fallback when Redis is unavailable (login and payments fail closed). Tests against a real Redis container.
- **M1-T5** Flags: store, in-memory snapshot with polling and invalidation, deterministic bucketing (`bucket(flag, subject) % 10000`), rules evaluation. Tests: determinism, monotonic rollout, deny list precedence.
- **M1-T6** Media: S3-compatible storage client (MinIO locally), presigned PUT/GET, key scheme `u/{user}/{yyyy}/{mm}/{uuid}`, `media_objects` repository, processing job skeleton.
- **M1-T7** Audit log appender, `platform.partitions.ensure` job (creates partitions ahead, alerts on default partition rows), cleanup jobs from `06`.
- **M1-T8** Caching helpers: in-process cache with TTL jitter, `singleflight` wrapper (`12-go-concurrency-performance.md` 3.4), Redis cache-aside wrapper.

Acceptance: an example module publishes an event and a consumer receives it exactly once effect; idempotency, rate limit and flags have passing integration tests.

### M2 — Identity and profiles

Depends on M1. Docs: `03` sections 3, `04` 4.1, `05` section 2.

- **M2-T1** `identity` module skeleton, migrations, sqlc queries, domain (`User`, `Handle`, roles).
- **M2-T2** `POST /auth/exchange` (Google ID token verifier behind an interface, fake in tests, creates user on first login), `POST /auth/refresh` with rotation and reuse detection, `POST /auth/logout`.
- **M2-T3** `GET/PATCH /me` with handle rules, `GET /me/bootstrap` (user, roles, resolved flags, unread count placeholder, sync cursor placeholder).
- **M2-T4** Student profile (etag) and onboarding fields.
- **M2-T5** Mentor application, admin approve and reject (audited, events), mentor profile (etag).
- **M2-T6** `POST /ws/ticket` (single-use, 60 s, Redis).

Acceptance: a new user can sign in, complete onboarding, apply as a mentor, and an admin can approve them. Refresh token reuse revokes the family (test).

### M3 — Catalog and CMS

Depends on M1, M2. Docs: `03` section 4, `05` section 3.

- **M3-T1** `catalog` module, migrations, repos, domain (roadmap lifecycle, publish preconditions, rubric validation).
- **M3-T2** Public reads: tracks, skills, job roles, roadmaps (published snapshot), with cache and `ETag`. Benchmark the snapshot read.
- **M3-T3** Admin CMS: roadmap CRUD with stages and topics, `submit-review`, `publish` (immutable snapshot, version bump, `roadmap.published`), rubric CRUD and publish.
- **M3-T4** Seed tool under `cmd/migrate/seed`: tracks, skills, roles, role skills, roadmaps, rubrics (see `03` section 16).
- **M3-T5** Jobs: `catalog.review.expiry`, `catalog.links.check`.

Acceptance: an admin can author and publish a roadmap, clients read it with caching, publish preconditions are enforced.

### M4 — Learning

Depends on M3. Docs: `03` section 5, `05` section 4.

- **M4-T1** `learning` module, migrations. Start roadmap (idempotent), progress with optimistic concurrency, append-only notes with `clientId`.
- **M4-T2** Roadmap Advisor: pure scoring function plus endpoint. Table tests for each scoring component, benchmark.
- **M4-T3** Activity days, streak domain (freezes), consumers for qualifying events, hourly rollover job.
- **M4-T4** Skill state, gap report domain and endpoint. The `learning.skillstate` and `learning.gap` consumers are wired in M7 once evidence events exist. Test with fixture events now.
- **M4-T5** `composition/dashboard` with parallel fan-out and partial results (`12` section 3.1). Mentoring and action items come from a **fake port** until M9 (replacement task M9-T8).

Acceptance: a student can start a roadmap, track progress offline-safe (idempotent notes, versioned status), get roadmap recommendations with reasons, and see streaks.

### M5 — Simulations and Career Fit

Depends on M3. Docs: `03` section 6, `05` section 5. Can run in parallel with M4 and M6.

- **M5-T1** `sim` module, migrations, script model (steps, branching, fake artifacts) and a validator.
- **M5-T2** Endpoints: list, run start, step submission (idempotent by `stepKey`, server-side script logic), complete, reflection.
- **M5-T3** Career Fit domain (pure function), consumer on run completion, `GET /me/career-fit`, `career_fit.updated`.
- **M5-T4** Seed 2 to 3 simulations (Backend, Frontend) and abandon job.

Acceptance: a student completes 3 simulations with reflections and gets a Career Fit Report. A client never receives answer logic.

### M6 — Missions, uploads, submissions

Depends on M1, M3. Docs: `03` section 7, `05` section 6. Parallel with M5.

- **M6-T1** `mission` module, migrations. Missions list and detail, enrollment (idempotent).
- **M6-T2** Teams: create, join (guarded counter), leave, roster freeze, tests for the last seat race.
- **M6-T3** Uploads: presign, complete, processing job (type sniff, size, ClamAV scan, metadata strip, thumbnail), quotas, orphan sweep.
- **M6-T4** Submissions: create (idempotent, validations, repo allowlist, commit SHA), `submission.created`, snapshot job, resubmit rules.
- **M6-T5** Process log: append-only endpoint with `clientId` idempotency, partitions, reader endpoint for reviewers.
- **M6-T6** Seed 5 to 10 missions with rubrics and deliverables.

Acceptance: a student (or team) can enroll, upload, and submit a mission with a process log. Uploads are scanned before use.

### M7 — Evidence and Proof Profile

Depends on M3, M6. Docs: `03` section 9, `05` section 8.

- **M7-T1** `evidence` module, migrations, append-only trigger, privileges. Test: update and delete are rejected.
- **M7-T2** `Record(ctx, tx, ...)` port (same-transaction), level mapping from rubric scores, `evidence.added`.
- **M7-T3** Confidence domain (pure function from `05` section 8), `evidence.confidence` consumer with advisory lock, nightly decay job, rebuild job. Benchmark and table tests for every example in the doc.
- **M7-T4** Endpoints: `GET /me/evidence`, `GET /me/skills`, `PATCH /me/profile-settings`, public `GET /profiles/{handle}` (privacy rules, cache headers, purge on `evidence.added`).
- **M7-T5** Wire `learning.skillstate` and `learning.gap` consumers (completes M4-T4).

Acceptance: recorded evidence yields confidence per the rules, profile respects visibility, gap report updates after evidence.

### M8 — Verification

Depends on M6, M7. Docs: `03` section 8, `05` section 7.

- **M8-T1** `verify` module, migrations, reviewer settings, weekly capacity rollover job.
- **M8-T2** Assignment consumer: candidate selection, conflict-of-interest rules, guarded capacity claim, expiry and reassignment sweep. Concurrency tests: no reviewer over capacity, no double assignment.
- **M8-T3** Review endpoint (idempotent): rubric validation, server-side verdict, evidence creation and submission state change **in one transaction** through `evidence.Record` and `mission.MarkReviewed`. Test: a failure in either rolls back all.
- **M8-T4** Reviewer queue and assignment detail endpoints (submission snapshot, process log, rubric).
- **M8-T5** Peer review path and disagreement escalation.

Acceptance: a submission goes from submitted to verified or needs revision, evidence appears atomically with the review, reviewers cannot exceed capacity.

### M9 — Mentoring

Depends on M2, M4. Docs: `03` section 10, `05` section 9. Parallel with M10.

- **M9-T1** `mentoring` module, migrations including the exclusion constraints. **First test written:** 100 concurrent bookings of one slot yield exactly one success.
- **M9-T2** Availability rules and time off, availability computation in the domain (timezone aware, tested around DST changes), cache.
- **M9-T3** Booking use cases: create (idempotent), mentor weekly cap under row lock, cancel with policy, complete, no-show, state machine tests.
- **M9-T4** Pre-session brief builder through other modules' ports (learning, sim, catalog), stored on the booking.
- **M9-T5** Session notes (etag), action items, feedback.
- **M9-T6** Meeting link adapter interface (provider fake locally), `mentoring.meeting` consumer, hold-expiry job, reminder job, no-show sweep.
- **M9-T7** Mentor discovery endpoints use the `search` module (stub until M12).
- **M9-T8** Replace the dashboard's fake mentoring port with the real one.

Acceptance: a student books a mentor, the mentor sees a brief, adds action items, completes the session, both sides rate it.

### M10 — Rooms and WebSocket gateway

Depends on M1, M2. Docs: `03` section 11, `05` section 10, `04` section 6, `12`.

- **M10-T1** `rooms` module, migrations. Create, list, join and leave with the atomic seat claim. **Concurrency test:** 100 joins of a 10-seat room yield exactly 10.
- **M10-T2** Messages with per-room sequence, client-id dedupe, replay endpoint, partitions.
- **M10-T3** `cmd/ws`: ticket auth, connection read and write goroutines, room hub actors, Redis pub/sub fanout across nodes, presence with TTL, limits, slow consumer handling, graceful drain with jittered reconnect. Tests with `goleak`.
- **M10-T4** Sessions: schedule, start and end, server-authoritative timer events, goals and check-ins, attendance events, auto-end job, reminders.
- **M10-T5** Moderation hooks: mute, remove, reports (stub until M13), room counter reconcile job.

Acceptance: two nodes serve one room, messages arrive in order, a killed node's clients resume from `lastSeq`, timer is consistent.

### M11 — Notifications and sync

Depends on M1, and the events from M2 to M10. Docs: `03` section 12, `05` section 11, `04` 4.9.

- **M11-T1** `notify` module, migrations. User cursor and `sync_log` append in the inbox transaction. Inbox endpoints and read state.
- **M11-T2** `notify.inbox` consumer building notification intents from events (table in `05` section 11), dedupe keys, preferences, quiet hours.
- **M11-T3** Delivery: WebSocket delivery through `ws`, web push (VAPID, device registration, dead endpoint pruning), email adapter (SMTP locally, provider interface), delivery delay and cancel-on-ack.
- **M11-T4** `GET /sync` with retention and `410 sync_expired`, `POST /sync/mutations` for offline writes (topic status, notes, process log, simulation steps) idempotent by `mutationId`.
- **M11-T5** Fill `/me/bootstrap` unread count and cursor.

Acceptance: events create inbox rows on every device's feed, push is skipped when a socket is active, an offline client replays mutations without duplicates.

### M12 — Search v1

Depends on M2, M3, M6, M9, M10. Docs: `03` section 13, `05` section 12.

- **M12-T1** `search` module, tables, text normaliser with a golden test set of Arabic and English queries.
- **M12-T2** Consumers building mentor, roadmap, mission and room documents with `doc_version`. Reconcile job.
- **M12-T3** Query endpoints with filters, ranking v1, keyset pagination. Replace the M9-T7 stub.

Acceptance: mentor and roadmap search works in Arabic and English, relevance golden tests pass, p95 within budget.

### M13 — Admin and moderation completion

- **M13-T1** Reports endpoints and admin queue, actions (suspend user, close room), audit queries.
- **M13-T2** Flags admin endpoints with audit, resolved flags in bootstrap, kill switches from `12`/system design section 19 wired: `rooms.video_enabled` (reserved), `notify.push_enabled`, `search.engine`, `api.read_only`.
- **M13-T3** Read-only mode, global rate limit tightening switch.

Acceptance: admins can moderate and operate the platform safely, every action is audited.

### M14 — Hardening, performance and release gate

- **M14-T1** Load tests (k6) for the traffic model and the budgets in `12` section 9, run against staging, results committed.
- **M14-T2** Profiling pass (`pprof`, `trace`) on API, ws and worker. Fix findings. Produce `default.pgo` for `api` and `ws`.
- **M14-T3** Benchmarks for hot paths in CI with `benchstat` gate.
- **M14-T4** Observability: dashboards (RED, DB pool, outbox age, queues, WebSockets), SLO burn-rate alerts, synthetic checks.
- **M14-T5** Security review against `09-security-ops-ci.md`: authorization tests for every role and route, dependency and image scans, secrets audit.
- **M14-T6** Backups: WAL archiving and PITR configured, monthly restore drill performed and timed. Runbooks written.
- **M14-T7** Game day in staging: kill primary, kill Redis, break the email provider, flood the outbox.
- **M14-T8** Documentation sweep: OpenAPI complete, docs matching behaviour, `OPEN-QUESTIONS.md` triaged.

### MVP release gate (all must be true)

- [ ] Every P0 requirement of FRD v0.2 phase 1 has a passing end-to-end test (journey list in `08-testing-strategy.md`).
- [ ] All mandatory concurrency tests pass with `-race`, including repeated runs (`-count=20`).
- [ ] `make check` green, no high-severity vulnerabilities, no secrets in the repository or images.
- [ ] Load test meets the latency budgets at 2x pilot traffic with error rate under 0.1%.
- [ ] Restore drill completed within RTO, outbox backlog alert tested.
- [ ] Feature kill switches verified in staging.
- [ ] Legal review items resolved for personal-data retention and account deletion.

## 2. Parallelisation

After M3, three agents can work independently, each owning whole modules:

| Track | Modules | Starts after |
| --- | --- | --- |
| A: Learning path | M4 learning, M5 sim | M3 |
| B: Proof pipeline | M6 mission, M7 evidence, M8 verify | M3 (M7 after M6, M8 after M7) |
| C: People and realtime | M9 mentoring, M10 rooms and ws | M2 |

M11 notify, M12 search and M13 admin start when their upstream events exist. Shared files (`api/openapi.yaml` merges, `events/schemas`, `platform/*`) are changed through small, separate PRs that land first, to avoid conflicts.

## 3. Stubs and their replacement tasks

| Stub | Introduced | Replaced by |
| --- | --- | --- |
| Dashboard mentoring and action items port | M4-T5 | M9-T8 |
| Gap consumers fed by fixtures | M4-T4 | M7-T5 |
| Mentor search | M9-T7 | M12-T3 |
| Report endpoint in rooms | M10-T5 | M13-T1 |
| Google token verifier fake | M2-T2 | Real verifier is the default, fake only in tests |
| Meeting link provider fake | M9-T6 | Real provider adapter chosen in the decisions list of the system design (section 21) |

## 4. Out of scope for the MVP (do not build)

Payments and ledger, packages and subscriptions, Live Defense booking, Quick Match, mock-interview matching, WhatsApp, employer module and candidate search, paid trials, university dashboards, OpenSearch, NATS, LiveKit video, sharding, multi-region, native apps.

## 5. `PROGRESS.md` template

```markdown
# Progress

Legend: [ ] todo, [~] in progress, [x] done (merged, `make check` green)

## M0 Bootstrap
- [ ] M0-T1 repo layout and tooling
- [ ] M0-T2 config, clock, id, obs
...

## Decisions and deviations
- YYYY-MM-DD M4-T2: <what changed and why, link to ADR or OPEN-QUESTIONS entry>

## Known gaps
- <anything intentionally postponed, with the task that will close it>
```
