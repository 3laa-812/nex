# 11 — Architecture Decision Records

Decisions that are not reopened without a new ADR that supersedes the old one. Format: context, decision, consequences. All decisions here are consistent with the Backend System Design.

## ADR-0001 Modular monolith with three binaries

**Context.** A small team must ship fast and keep the option to extract services later. Microservices would multiply operational cost, distributed failure modes and deployment complexity.
**Decision.** One Go module, modules under `internal/modules`, shipped as `api`, `ws` and `worker` binaries built from the same code.
**Consequences.** Simple deploys and local development. Module boundaries are enforced by an architecture test so extraction stays possible. Binaries scale independently (stateless `api`, connection-bound `ws`, queue-bound `worker`).

## ADR-0002 Transactional outbox and River now, broker later

**Context.** Events must never be lost and must not require a broker on day one.
**Decision.** Domain events are rows in `platform.outbox`, written in the same transaction as the change. A relay turns them into River jobs per consumer. NATS JetStream replaces the relay's target when fanout or consumer count grows.
**Consequences.** Exactly-once effects through idempotent consumers. No dual-write bug. Producers and consumer code do not change at migration time.

## ADR-0003 PostgreSQL is the system of record, one schema per module, no cross-schema foreign keys

**Context.** Modules must stay independently extractable and shardable.
**Decision.** Each module owns a schema. No SQL or foreign keys across schemas. Cross-module data moves through ports or events.
**Consequences.** Referential integrity across modules is application-level and verified by tests and reconciliation jobs. Moving a schema to its own cluster is a connection-string change.

## ADR-0004 UUIDv7 identifiers generated in Go

**Decision.** `uuid` primary keys, UUIDv7 from `id.Generator`. Event and queue ordering uses `bigint` sequences where order is required.
**Consequences.** Time-ordered ids keep index inserts local and make keyset pagination natural. Ids can be created before insertion, which suits idempotency and offline clients.

## ADR-0005 pgx and sqlc, no ORM

**Decision.** SQL in `.sql` files compiled by sqlc into typed Go on top of `pgx/v5`.
**Consequences.** Queries are explicit, reviewable and fast. Compile-time type safety without runtime reflection. Developers must know SQL. Generated code is never edited.

## ADR-0006 Contract-first OpenAPI with generated server and client

**Decision.** `api/openapi.yaml` is written first. `oapi-codegen` generates the server interface and models. A TypeScript client is generated from the same file for the Next.js app. `oasdiff` blocks breaking changes in CI.
**Consequences.** Frontend and backend cannot drift. Validation rules live in the spec.

## ADR-0007 Backend-owned identity

**Decision.** The backend issues EdDSA JWT access tokens (15 min) and rotating refresh tokens with reuse detection. Google sign-in is verified server-side. NextAuth in the Next.js app only drives the sign-in UI.
**Consequences.** One authority for sessions and roles, usable by the WebSocket gateway and future clients. We own token security and key rotation (JWKS, 90 days).

## ADR-0008 Invariants are enforced by the database first

**Decision.** Use exclusion constraints, unique constraints, `CHECK`, guarded `UPDATE ... WHERE state = ...` and per-key sequences. Go code translates violations into domain errors.
**Consequences.** Correct under any concurrency and across any number of instances. Required concurrency tests prove each invariant.

## ADR-0009 Evidence is append-only and everything derived is a rebuildable projection

**Decision.** `evidence.evidence_items` rejects update and delete (trigger and privileges). Corrections are new rows with `supersedes_id`. `skill_confidence`, gap reports and profiles are projections rebuilt by replay.
**Consequences.** Employers can trust the record. Changing confidence rules never needs a data migration, only a replay.

## ADR-0010 External meeting links in the MVP, self-hosted LiveKit later

**Decision.** One-to-one sessions use a provider-generated meeting link behind an adapter. Rooms are text, presence, goals and a server-authoritative timer. A Go-based SFU (LiveKit) is considered when video demand and cost are measured.
**Consequences.** Video, the largest cost driver, is deferred. The session workspace stays ours.

## ADR-0011 Postgres full-text search first, search module fed by events

**Decision.** The `search` module owns denormalised document tables built from events, with text normalised for Arabic in Go. OpenSearch is introduced only when relevance or facets outgrow Postgres, fed from the same events.
**Consequences.** No second datastore in the MVP, and no module reads another's tables. Migration to a search engine does not change producers.

## ADR-0012 Same-transaction collaboration is limited to the review flow

**Context.** A verdict, the submission state and the evidence must never diverge, but modules do not share tables.
**Decision.** Exactly two ports accept the caller's transaction: `mission.MarkReviewed(ctx, tx, ...)` and `evidence.Record(ctx, tx, ...)`, called only by `verify`. All other cross-module effects are asynchronous.
**Consequences.** Strong consistency where trust depends on it, loose coupling elsewhere. Adding a third such port requires a new ADR.

## ADR-0013 In-house feature flags behind a small interface

**Decision.** `platform.flags` evaluated in memory with deterministic bucketing, behind an OpenFeature-style interface. Flags have owners and expiry. The client receives resolved values only.
**Consequences.** No network call per check. A hosted flag service can replace it later without touching callers.

## ADR-0014 Keyset pagination only

**Decision.** Lists use opaque cursors over a stable order. No `OFFSET`.
**Consequences.** Stable performance at any depth. Clients cannot jump to page N.

## ADR-0015 Structured and bounded concurrency

**Decision.** Goroutines have owners and stop conditions tied to `context`. Fan-out is bounded (`errgroup.SetLimit`, worker pools). Stateful hubs use the actor pattern. See `12-go-concurrency-performance.md`.
**Consequences.** Predictable resource use and clean shutdown. Reviews check every goroutine against the checklist, tests use `-race` and `goleak`.

## ADR-0016 Idempotency keys on create endpoints

**Decision.** Routes that create money, bookings, submissions, enrollments or reviews require `Idempotency-Key`. The MVP idempotency table is not partitioned (hourly batched cleanup). Partitioning by day is introduced if volume demands.
**Consequences.** Safe client retries and offline replays. A small write overhead on those routes.

## ADR-0017 Tunable business values live in one place per module

**Decision.** Values marked **[ASSUMPTION]** are named constants in `rules.go` (or configuration), with table tests, never repeated literals.
**Consequences.** Product can change a threshold by editing one file. Confidence weights and similar values can be replayed over stored evidence.

## ADR-0018 Observability and operations are built from the first milestone

**Decision.** Structured logs, OpenTelemetry, Prometheus metrics, health endpoints, graceful shutdown, partition and cleanup jobs, restore drills and runbooks are part of the plan, not afterthoughts.
**Consequences.** Slightly slower first milestone, far safer operation.
