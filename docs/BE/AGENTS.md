# AGENTS.md — NEX Backend operating manual

You are building the backend of **NEX**, a Go + PostgreSQL modular monolith. Quality, correctness and simplicity matter more than speed. Read this file fully before any task.

## 1. Stack and shape

- Go (latest stable, set in `go.mod`), PostgreSQL 17+, Redis, S3-compatible object storage. NATS JetStream is **not** in the MVP.
- Three binaries from one module: `cmd/api` (REST), `cmd/ws` (WebSocket gateway), `cmd/worker` (jobs, outbox relay, consumers). `cmd/migrate` runs migrations.
- Modular monolith: `internal/modules/<module>` with layers `domain`, `app`, `adapters`. Shared plumbing lives in `internal/platform`.
- Libraries: `chi`, `oapi-codegen`, `pgx/v5`, `sqlc`, `goose`, River (`riverqueue/river`), `coder/websocket`, `go-redis`, OpenTelemetry, `log/slog`, `testcontainers-go`, `testify`. Adding any other dependency needs an ADR.

## 2. Source of truth

Order when documents disagree: `11-adrs.md` > `01-architecture.md` > `05-domain-rules.md` > `03-database.md` > `04-api-contract.md` > `02-code-standards.md` and `12-go-concurrency-performance.md`. Record conflicts in `docs/OPEN-QUESTIONS.md`.

## 3. Commands

```
make up            # start postgres, redis, minio, mailpit
make migrate       # apply all migrations
make generate      # sqlc + oapi-codegen (must leave no git diff after running)
make lint          # golangci-lint
make test          # unit tests
make test-int      # integration tests (testcontainers, real Postgres)
make run-api | run-ws | run-worker
make check         # generate + lint + test + test-int, what CI runs
```

## 4. Workflow for every task

1. Read the task in `07-implementation-plan.md` and every doc it references.
2. **Contract first:** update `api/openapi.yaml` (and `events/schemas/*.json` if events change), then `make generate`.
3. **Schema:** add a new migration file in `migrations/<module>/`. Never edit a migration that has been applied or merged.
4. **Queries:** write SQL in `internal/modules/<module>/adapters/postgres/queries/*.sql`, then `make generate`.
5. **Domain:** entities, value objects and rules in `domain/`, no I/O, no framework imports.
6. **Use case:** in `app/`, one struct per use case or a small service with explicit methods. Transactions start here.
7. **Adapters:** Postgres repository, HTTP handler, event publisher/consumer. Thin, no business rules.
8. **Tests:** unit tests for domain, integration tests for repositories and handlers, concurrency tests for any invariant listed in `08-testing-strategy.md`.
9. Run `make check`. Fix everything, do not skip or silence.
10. Update `PROGRESS.md`, and update docs if behaviour changed.
11. Commit using Conventional Commits, one task per commit or PR: `feat(mentoring): hold and confirm bookings (M10-T3)`.

## 5. Hard rules (never)

- Never import another module's `adapters` or `domain` internals. Cross-module calls go through the other module's `app` interface (defined in its `app/port.go`) or through events.
- Never write SQL that touches another module's schema. Never create foreign keys across schemas.
- Never use global mutable state, `init()` for wiring, or package-level singletons. Wire everything in `cmd/*/main.go` with constructors.
- Never call `time.Now()`, `uuid.New()` or `rand` in `domain` or `app`. Use the injected `clock.Clock` and `id.Generator`.
- Never use `float` for money. Money is `int64` minor units plus a currency code.
- Never use `OFFSET` pagination. Use keyset (cursor) pagination.
- Never `SELECT *`. Never build SQL by string concatenation.
- Never ignore an error, never `panic` in request paths, never return a raw database error to a client.
- Never log secrets, tokens, emails or other personal data. Log ids.
- Never perform a network call inside a database transaction.
- Never edit generated code. Never commit secrets, `.env`, or credentials.
- Never mutate `evidence.evidence_items`. It is append-only (a trigger enforces it, do not work around it).
- Never skip a test to make a build pass. Never lower a lint rule without an ADR.

## 6. Always

- Context is the first parameter of any function that does I/O. Respect cancellation and deadlines.
- Wrap errors with `%w` and add context. Map domain errors to API errors in one place (`httpx.WriteError`).
- Guard invariants in the database first (constraints, guarded `UPDATE`), then in Go.
- Every state change that other modules care about writes an **outbox event in the same transaction**.
- Every `POST` that creates money, bookings, submissions or invitations honours `Idempotency-Key` (see `04-api-contract.md`).
- Editable aggregates carry `version` and honour `If-Match`.
- Prefer small interfaces defined where they are used. Prefer clarity over cleverness.
- Keep functions short and single-purpose. Keep files focused. Name things for the domain (`Booking`, `Evidence`), never `Manager`, `Helper`, `Util`.

## 6b. Use Go's strengths on purpose (read `12-go-concurrency-performance.md`)

NEX is in Go for concurrency, low latency and cheap, dense deployments. Build accordingly:

- **Structured, bounded concurrency.** Every goroutine has an owner, a bound and a stop condition tied to `ctx`. Fan out with `errgroup.SetLimit` or a worker pool. Never spawn a goroutine per unbounded item, never fire and forget in a request path.
- **Parallelise independent reads.** Aggregate endpoints (for example `GET /v1/me/dashboard`) fan out to module ports in parallel with a section deadline and **partial results** (`degraded` list). Keep concurrency below the DB pool size and never share a `pgx.Tx` between goroutines.
- **Stateful hubs are actors.** Room hubs and similar state are owned by one goroutine reached through channels. No locks held across I/O.
- **Cut round trips.** Batch with `pgx.Batch` or `= ANY($1)`, never N+1. `COPY` for bulk loads. Select only needed columns. Keyset pagination.
- **Backpressure everywhere.** Bounded channels and buffers with a defined overflow behaviour. Slow consumers are dropped, not buffered forever.
- **Measure, then optimise.** Hot paths have benchmarks (`-benchmem`) and budgets from `12` section 9. Use `pprof` (internal port), `go tool trace`, `-race` and `goleak`. Do not add `sync.Pool`, third-party JSON or other micro-optimisations without a profile that justifies it.
- **Production shape.** Static binaries, `GOMEMLIMIT` set, explicit `http.Server` timeouts, graceful shutdown with drain, PGO file for `api` and `ws`.

## 7. Definition of done (every task)

- [ ] Behaviour matches `04-api-contract.md`, `05-domain-rules.md`, `03-database.md`.
- [ ] OpenAPI and event schemas updated, generated code up to date.
- [ ] Migration added, forward-only, safe (expand/contract), has indexes for its queries.
- [ ] Domain unit tests, repository and handler integration tests, and required concurrency tests pass.
- [ ] `make check` is green. No new lint warnings.
- [ ] Errors are mapped to the catalog. No sensitive data in logs. Metrics and a trace span exist for new use cases.
- [ ] Concurrent code passes the review checklist in `12` section 10 (owned, bounded, cancellable goroutines), `-race` and `goleak` are clean, and hot paths have a benchmark within budget.
- [ ] Docs updated where behaviour changed. `PROGRESS.md` updated.

## 8. Decide yourself vs ask

**Decide yourself and note it in the PR** when: the choice is a naming or structure detail, a doc already answers it, or the **[ASSUMPTION]** value is already defined (use it as is).

**Stop and write to `docs/OPEN-QUESTIONS.md`, choose the safer option, and continue** when: documents conflict, a requirement is ambiguous, a value marked **[ASSUMPTION]** has no default, or a legal or privacy question appears.

**Stop and ask a human** when: a task needs a new dependency, a new cloud service, a breaking change to an applied migration or published API, anything touching payments or personal-data retention, or a security trade-off.

## 9. Performance and safety defaults

- API request deadline 10 s, DB statement 5 s, outside calls 3 s. `lock_timeout` 2 s.
- Every list endpoint is paginated (default 20, max 100). Every query that can grow is indexed.
- Rate limits and idempotency are middleware, not per-handler code.
- Treat all client input as hostile: validate at the edge, validate invariants in the domain.
