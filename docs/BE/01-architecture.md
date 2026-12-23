# 01 — Architecture

Aligned with Backend System Design sections 2, 5 to 9, 15, 17 to 20. This file is the build-time view: what exists, who owns what, how requests and events flow.

## 1. Overview

```
 Web app / PWA (Next.js)        Admin console
            \                       /
             CDN + WAF  (TLS, caching, edge rate limits)
                          |
   +----------------------+---------------------------+
   |            Go modular monolith (one repo)         |
   |   cmd/api (REST)   cmd/ws (WebSocket)   cmd/worker (jobs, outbox relay, consumers)
   +------+---------------+-------------------+--------+
          |               |                   |
     PostgreSQL        Redis            Object storage (S3-compatible)
   (source of truth)  (cache, rate     (uploads via signed URLs, CDN)
    + outbox + River   limits, presence,
    + search v1        pub/sub)
```

MVP has no message broker. Events flow through a **transactional outbox** read by the worker, which runs consumers as **River** jobs. The relay publishes to NATS JetStream later without changing producers (ADR-0002).

## 2. Binaries

| Binary | Responsibility | Scales by | State |
| --- | --- | --- | --- |
| `api` | REST, auth, validation, domain use cases, writes outbox rows | Stateless replicas behind a load balancer | None |
| `ws` | WebSocket connections, subscriptions, presence, room hubs | Replicas, by connection count | In-memory room hubs, rebuilt on reconnect |
| `worker` | Outbox relay, River workers and consumers, scheduled jobs, upload processing | Replicas, by queue depth | None |
| `migrate` | Runs migrations, one-shot | n/a | n/a |

All three share the same modules through constructors. `main.go` only wires configuration, dependencies and lifecycle (start, graceful shutdown).

## 3. Layers inside a module

```
adapters  ->  app  ->  domain
(http, postgres, events, jobs)  (use cases, ports)  (entities, rules, no I/O)
```

- **domain:** entities, value objects, state machines, pure rules and calculations. Imports only the standard library and `platform/id`, `platform/clock` types. No database, no HTTP.
- **app:** use cases (one clear method per use case), repository and service ports (interfaces), transaction boundaries, outbox appends. Also exposes the module's public Go interface (`app/port.go`) used by other modules.
- **adapters:** Postgres repositories (sqlc generated queries), HTTP handlers (oapi generated types), event consumers, River workers. No business rules.

Dependencies point inward only. `app` defines the interfaces it needs, adapters implement them.

## 4. Module catalog

Every module owns exactly one Postgres schema (same name). No cross-schema SQL, no cross-schema foreign keys. A module reads another module's data only through its public port or by consuming its events.

| Module | Owns | Responsibility | Public port (used by others) | Publishes | Consumes |
| --- | --- | --- | --- | --- | --- |
| `identity` | `identity` | Auth exchange and refresh, users, roles, student and mentor profiles, mentor applications | `UserDirectory`: `Get`, `GetPublic`, `HasRole`, `MentorCards(ids)` | `user.registered`, `mentor.application.submitted`, `mentor.approved`, `profile.updated` | none |
| `catalog` | `catalog` | Tracks, roles, skills, role requirements, job requirements, roadmaps (versioned), rubrics, review and publish workflow | `Catalog`: `Roadmap(id, version)`, `Tracks`, `Skills(ids)`, `RoleRequirements(roleID)`, `Rubric(id)` | `roadmap.published`, `rubric.published` | none |
| `learning` | `learning` | Student roadmaps, topic progress and notes, roadmap advisor, activity days and streaks, gap reports | `Learning`: `ProgressSummary`, `Streak`, `RecordActivity` | `topic.status.changed`, `roadmap.started`, `streak.updated` | `evidence.added`, `room.session.ended`, `simulation.run.completed`, `submission.created`, `action_item.completed` |
| `sim` | `sim` | Simulations, runs, steps, reflections, Career Fit Report | `Simulations`: `LatestFit(student)` | `simulation.run.completed`, `career_fit.updated` | none |
| `mission` | `mission` | Missions, enrollment, teams, submissions, process log, artifacts | `Missions`: `Submission(id)`, `SubmissionsForStudent` | `mission.enrolled`, `submission.created`, `submission.state.changed` | `verification.completed` |
| `verify` | `verify` | Reviewer profiles, capacity, assignment, reviews | `Verification`: `ReviewsFor(submission)` | `review.assigned`, `verification.completed` | `submission.created` |
| `evidence` | `evidence` | Immutable evidence, skill confidence, Proof Profile read model | `Evidence`: `Record(tx, ...)` (same-transaction, called only by `verify`), `ForStudent`, `Profile(handle)`, `Confidence(student, skills)` | `evidence.added`, `skill_confidence.updated` | `evidence.added` (its own, to recompute confidence) |
| `mentoring` | `mentoring` | Availability, bookings, session notes, action items, session feedback, meeting link adapter | `Mentoring`: `Upcoming`, `OpenActionItems`, `BookingDetails` | `booking.held`, `booking.confirmed`, `booking.cancelled`, `booking.completed`, `booking.no_show`, `action_item.created`, `action_item.completed` | none in MVP |
| `rooms` | `rooms` | Rooms, members, messages, sessions, goals | `Rooms`: `Membership`, `Upcoming` | `room.created`, `room.session.ended` | none |
| `notify` | `notify` | Inbox, per-user sync log and cursor, devices, preferences, delivery channels | `Notifier`: `Send(intent)` (used inside worker flows only) | none | Most domain events |
| `search` | `search` | Postgres full-text documents, search queries | `Search`: `Mentors`, `Roadmaps`, `Missions`, `Rooms` | none | `mentor.approved`, `profile.updated`, `roadmap.published`, `mission.*`, `room.created` |
| `admin` | `admin` | Reports and moderation, audit log queries, flag management | none | `report.created`, `report.resolved` | none |

`platform/*` is shared plumbing, not a module: configuration, database access and transaction runner, outbox, jobs, rate limiting, flags, auth middleware, HTTP helpers, observability, media storage, clock, ids.

## 5. Allowed dependencies

- A module may call another module's `app` port **synchronously** only for reads that are part of the current request, and only the ports listed above.
- Everything else is an **event**. Projections (gap reports, skill confidence, search docs, inbox rows) are built by consumers.
- `internal/composition/*` is the only place that calls several modules to build one response (for example `composition/dashboard`). It contains no business rules and no SQL.
- **Two named exceptions share the caller's transaction** (ADR-0012), both in the review flow so a verdict, the submission state and the evidence can never diverge: `verify` calls `mission.MarkReviewed(ctx, tx, ...)` and `evidence.Record(ctx, tx, ...)`. These ports accept the transaction handle. No other cross-module call may do this.
- No module imports `adapters` or `domain` of another module. CI enforces this with `depguard` rules (see `10-scaffold-configs.md`).
- `platform/*` never imports `modules/*`.

## 6. Request lifecycle (REST)

Middleware order, outermost first:

1. Panic recovery (turn panics into 500 problem responses, log with stack)
2. Request id and trace context
3. Access log (method, route pattern, status, duration, ids only)
4. Security headers and CORS allowlist
5. IP rate limit (coarse)
6. Authentication (JWT verification, loads `Principal` into context)
7. Identity rate limit (per user and route class, token bucket in Redis)
8. Body size limit
9. Idempotency (for routes that require it)
10. Handler (decode, validate, call use case, encode)
11. Error mapper (`apperr` kind to problem+json status and code)

Handlers are thin: decode and validate the DTO, build a command, call exactly one use case, map the result. No SQL, no business decisions.

## 7. Transactions and consistency

- A use case that changes state runs inside one transaction started in `app` through `TxRunner`. The repository methods take the transaction.
- Within the same transaction it appends the outbox rows for events other modules need.
- No network call inside a transaction. If an outside call is required (payment gateway later, meeting link provider), commit an intent first, then call, then finalise in a second transaction, with a reconciliation job as a safety net.
- Invariants live in the database: unique constraints, exclusion constraints, `CHECK`, guarded `UPDATE ... WHERE state = ...`. Go code translates constraint errors to domain errors (`23P01` to `ErrSlotTaken`, `23505` to the relevant conflict).
- Isolation level is `READ COMMITTED`. Retries on `40001` and `40P01` through the transaction helper.

## 8. Key flows (MVP)

**A. Book a free session.** `POST /v1/bookings` (idempotent) runs one transaction: expire stale holds in the window, insert the booking (exclusion constraint guards overlap), append `booking.confirmed` (free sessions skip the hold). Worker consumers: create meeting link through the provider adapter, notify both sides, schedule reminders.

**B. Mission to evidence.** Student uploads artifacts with signed URLs, then `POST /v1/submissions` creates the submission and `submission.created`. The `verify` consumer assigns a reviewer (capacity guarded, `SKIP LOCKED`). The reviewer posts a review: one transaction writes the review, appends the evidence item(s), and emits `verification.completed`. The submission state is set in that same transaction. Consumers update skill confidence, gap reports, streaks, notifications and search documents, each idempotently.

**C. Room.** `POST /v1/rooms/{id}/join` claims a seat atomically and returns a WebSocket ticket. The `ws` binary authenticates the ticket, subscribes the connection to its room hub, writes durable messages with a per-room sequence in Postgres, then publishes through Redis for other nodes. Presence uses Redis keys with TTL. The shared timer is server-authoritative.

**D. Notification and sync.** A consumer decides recipients and channels, writes the inbox row and the `sync_log` entry (same transaction, next per-user sequence), then delivers by WebSocket, web push or email. Clients catch up from `GET /v1/sync?since=`.

## 9. Asynchronous processing (MVP)

- **Outbox:** table `platform.outbox` (partitioned by day). Relay in `worker` claims unpublished rows with `FOR UPDATE SKIP LOCKED`, enqueues River jobs per consumer, marks rows published. At-least-once delivery.
- **Consumers** are River workers. They are idempotent (natural upserts or `platform.processed_events`), order-tolerant (events carry the aggregate version), retry with backoff and go to a dead-letter state with an alert.
- **Scheduled jobs** use River periodic jobs. Details in `06-events-and-jobs.md`.

## 10. Caching and read path

| Data | Layer | TTL | Invalidation |
| --- | --- | --- | --- |
| Roadmaps, skills, rubrics | In-process plus Redis, key includes version | 5 min | New version means new key |
| Mentor cards | Redis | 60 s | `mentor.approved`, `profile.updated` |
| Mentor availability | Redis | 30 s | Booking or rule change |
| Public Proof Profile | CDN plus Redis | 60 s plus stale-while-revalidate | `evidence.added` purge |
| Dashboard aggregate | Redis per user | 15 s | User's own writes |

Rules: cache-aside, `singleflight` on misses, TTL jitter, never cache a decision that consumes capacity or money, Redis failure falls back to Postgres behind a limiter. After a write, a short cookie pins that user's reads to the primary for 5 seconds when replicas exist.

## 11. Realtime

WebSocket via `coder/websocket`. Single-use ticket (60 s) bound to user and room. Two goroutines per connection, bounded outbound buffer (256), slow consumers are dropped with a `resync` hint. One actor goroutine per active room. Heartbeat 25 s. Limits: 4 KB per message, 10 messages per second per connection, 5 connections per user. Details and code in `12-go-concurrency-performance.md` and `04-api-contract.md`.

## 12. Files and media

Presigned `PUT` upload straight to object storage. A worker job validates real content type, scans (ClamAV), strips metadata, creates thumbnails, then marks the object `available`. Private downloads use 5-minute signed `GET` URLs after an authorization check. User content is served from a separate cookieless domain. Code submissions record the repository URL and the commit SHA, and the SHA is snapshotted into storage so the work cannot change after review.

## 13. Configuration and environments

Environment variables only (12-factor), parsed into one typed `Config` struct at startup, validated, and the process fails fast on bad config. Environments: local (docker compose), staging, production. Secrets from a secret manager. Full variable list in `09-security-ops-ci.md`.

## 14. Observability hooks (built in from M0)

OpenTelemetry traces across HTTP, DB, Redis, outbox and jobs. Prometheus metrics: RED per route, DB pool stats, outbox oldest-event age, River queue depth, WebSocket connections, replica lag (when present), review turnaround. Structured JSON logs with request and trace ids. Health endpoints: `/healthz` (liveness), `/readyz` (readiness, checks Postgres and Redis).

## 15. Failure behaviour (summary)

Postgres failover: writes return `503` with `Retry-After` briefly, reads continue, idempotency makes client retries safe. Redis down: caches bypassed behind a limiter, rate limiting falls back to in-process, Rooms degrade to polling. Outbox backlog: alert when the oldest unpublished row is older than 2 minutes. Poison event: dead-letter after retries, stream keeps flowing. Provider failure (email, push, meeting links): per-channel queue with backoff and circuit breaker. Full table in the system design section 18.

## 16. Growth path (do not build early)

| When this is true | Do this |
| --- | --- |
| Primary CPU above 60% sustained | Add read replicas and route read-only methods |
| A table above about 50 GB | Partition it by month (append-only tables are partitioned from day one) |
| Outbox polling is expensive or consumers multiply | Relay publishes to NATS JetStream |
| Arabic relevance or facets outgrow Postgres FTS | Add OpenSearch, feed it from the same events |
| Realtime nodes need ordering at larger scale | Per-room subjects on JetStream |
| Write throughput exceeds one primary | Shard by `student_id` (see system design section 9) |
