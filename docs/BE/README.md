# NEX Backend — Implementation Pack

NEX ("your next step") is a career-proof platform for students: mentoring (academic and career), a Career Proof Network (simulations, skill gaps, missions, verification, evidence profile, opportunities), and Study Rooms. This pack contains everything a coding agent or a developer needs to build the backend: architecture, standards, schema, API contract, domain rules, events, a milestone plan, tests, security, and scaffold configs.

The backend is **Go + PostgreSQL**, built as a **modular monolith** with three binaries (`api`, `ws`, `worker`). It follows the backend system design (sections referenced below as "SD §n").

## How to use this pack

1. Read `AGENTS.md` first. It is the operating manual and the definition of done.
2. Read `00-product-context.md` to understand what is being built and why.
3. Read `01-architecture.md`, `11-adrs.md` and `12-go-concurrency-performance.md` before writing any code. The last one is how we get the speed and scalability Go offers: bounded concurrency, parallel fan-out, actor hubs, batching, profiling, and performance budgets.
4. Execute `07-implementation-plan.md` milestone by milestone. Each task names the docs to read, what to build, and how it is verified.
5. Keep `PROGRESS.md` (create it from the template in `07-implementation-plan.md`) up to date.

## Files and where they go in the repository

| File | Repo location | Purpose |
| --- | --- | --- |
| `AGENTS.md` | `/AGENTS.md` | Operating manual for the agent: rules, workflow, definition of done |
| `README.md` | `/docs/README.md` | This index |
| `00-product-context.md` | `/docs/` | Product, users, core loop, MVP scope, glossary |
| `01-architecture.md` | `/docs/` | Components, modules, boundaries, data flows, NFR targets |
| `02-code-standards.md` | `/docs/` | Clean-code rules for Go, with reference implementation |
| `03-database.md` | `/docs/` | Schema conventions and the full MVP DDL, migration by migration |
| `04-api-contract.md` | `/docs/` | REST conventions, error catalog, MVP endpoints, WebSocket protocol |
| `05-domain-rules.md` | `/docs/` | Invariants, state machines, scoring rules per module |
| `06-events-and-jobs.md` | `/docs/` | Outbox, event catalog, consumers, scheduled jobs |
| `07-implementation-plan.md` | `/docs/` | Milestones M0 to M14, tasks, acceptance criteria |
| `08-testing-strategy.md` | `/docs/` | Test pyramid, mandatory concurrency tests, fixtures |
| `09-security-ops-ci.md` | `/docs/` | Config, security checklist, observability, CI/CD, runbooks |
| `10-scaffold-configs.md` | `/docs/` | Ready-to-copy `docker-compose.yml`, `Makefile`, lint, sqlc, Dockerfile, CI |
| `11-adrs.md` | `/docs/adr/` or `/docs/` | Architecture decisions that are not up for debate without a new ADR |
| `12-go-concurrency-performance.md` | `/docs/` | How to use Go's concurrency and performance strengths on purpose: patterns, budgets, profiling, review checklist |
| `PROGRESS.md` | `/PROGRESS.md` | Task checklist the agent keeps current |
| `OPEN-QUESTIONS.md` | `/docs/OPEN-QUESTIONS.md` | Product decisions needed and conflicts found while building |

## Target repository layout

```
/AGENTS.md
/Makefile  /docker-compose.yml  /Dockerfile  /.golangci.yml  /sqlc.yaml  /.env.example
/cmd/api  /cmd/ws  /cmd/worker  /cmd/migrate
/internal/platform/{config,db,cache,events,outbox,jobs,ratelimit,flags,auth,httpx,obs,media,clock,id}
/internal/modules/<module>/{domain,app,adapters/{postgres,http,events,jobs}}
/api/openapi.yaml
/migrations/<module>/*.sql
/events/schemas/*.json
/docs/...
```

## Precedence when documents disagree

`11-adrs.md` > `01-architecture.md` > `05-domain-rules.md` > `03-database.md` > `04-api-contract.md` > `02-code-standards.md` and `12-go-concurrency-performance.md` > everything else. If two files disagree, follow the higher one, record the conflict in `docs/OPEN-QUESTIONS.md`, and continue. Do not silently pick a third option.

## Assumptions flagged for product sign-off

Items marked **[ASSUMPTION]** (scoring weights, limits, durations) are initial values. They are implemented as named constants or configuration so they can change without a migration. Do not hard-code them in several places.

## Document status

Version 1.0, aligned with the Backend System Design and FRD v0.2. Phase scope: **MVP (FRD phase 1, all P0)**. P1 and P2 items are listed only to keep the design extensible; do not build them yet.
