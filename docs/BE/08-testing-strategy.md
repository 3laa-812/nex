# 08 — Testing Strategy

The guarantees that matter most (no double booking, no over-full room, evidence never rewritten, no lost event) live in the database and in concurrency. So tests run against a **real PostgreSQL** and prove invariants under contention, not only on the happy path.

## 1. Layers

| Layer | What | Tools | Speed |
| --- | --- | --- | --- |
| Unit (domain) | Pure rules, state machines, scoring, availability, advisor, confidence | `testing`, `testify`, table tests, fuzz where parsers exist | Milliseconds |
| Unit (app) | Use cases with in-memory fakes for ports | Fakes, fake `clock.Clock` and `id.Generator` | Milliseconds |
| Integration (adapters) | Repositories, handlers, consumers against real Postgres, Redis, MinIO | `testcontainers-go` | Seconds |
| Concurrency | Invariants under parallel load (section 3) | goroutines, `-race`, `-count=20` | Seconds |
| End-to-end journeys | API + worker + ws in one process against real dependencies | `httptest`, real containers | Tens of seconds |
| Contract | Responses match OpenAPI, produced events match JSON Schema | `kin-openapi` validator, JSON Schema | Seconds |
| Authorization matrix | Every operation by every role | Generated from OpenAPI | Seconds |
| Benchmarks | Hot paths with allocation reports | `testing.B`, `benchstat` | Minutes (CI nightly and on PRs touching hot paths) |
| Load | Traffic model and latency budgets | k6 against staging | Minutes (pre-release) |

## 2. Rules

1. **No mocks of the database.** Repositories are tested against Postgres. Use in-memory fakes only for ports at the `app` layer.
2. **Isolation:** one Postgres container per test binary (started in `TestMain`), migrations applied once into a template database, and each test gets a fresh database cloned from the template (`CREATE DATABASE ... TEMPLATE`). Tests run in parallel safely.
3. **Determinism:** inject `clock.Clock` and `id.Generator`. No `time.Sleep`. Use `require.Eventually` with a timeout for asynchronous assertions.
4. **Test names describe behaviour:** `TestBooking_Create_RejectsOverlap`. Table tests use clear case names.
5. **Builders:** `testkit` package with builders for users, mentors, roadmaps, missions, submissions (`testkit.NewMentor(t, db, opts...)`). Tests state only what matters to them.
6. **Every bug fix starts with a failing test.**
7. **Race detector and leaks:** CI runs `go test -race ./...`. Packages that start goroutines call `goleak.VerifyTestMain`.
8. **Flaky tests are bugs.** A test that fails intermittently is fixed or deleted within the day, never retried in CI.
9. Test code follows the same standards as production code (`02-code-standards.md`).

## 3. Mandatory concurrency tests

Each runs with `-race` and repeats (`-count=20` in CI nightly). These are release-gate items.

| Test | Setup | Assertion |
| --- | --- | --- |
| `TestBooking_Concurrent_SameSlot` | 100 goroutines book the same mentor slot with different students | Exactly 1 success, 99 `slot_taken`, one row in `held` or `confirmed` |
| `TestBooking_Concurrent_StudentOverlap` | One student books 20 overlapping slots with different mentors at once | Exactly 1 success |
| `TestBooking_MentorWeeklyCap` | Cap 5, 30 concurrent bookings in one week | At most 5 confirmed |
| `TestRoom_Join_LastSeat` | Capacity 10, 100 users join concurrently | Exactly 10 members, `member_count = 10`, 90 `room_full` |
| `TestTeam_Join_LastSeat` | Team max 4, 40 students join | Exactly 4 |
| `TestReviewerCapacity_NoOverAssign` | 3 reviewers cap 5, 50 submissions created at once, several workers | No reviewer exceeds 5, no submission has two assignments from one reviewer, extra submissions stay unassigned |
| `TestAssignment_TwoWorkers_NoDouble` | Two assignment workers process the same event | One assignment |
| `TestIdempotency_ConcurrentSameKey` | 20 identical requests with one key | One effect, all others get the replayed response or `409 request_in_progress` |
| `TestIdempotency_CrashTakeover` | First attempt holds the lock and dies | Lock expires and a retry completes once |
| `TestOutbox_MultiRelay_NoDoubleClaim` | 4 relays, 10,000 rows | Each row's consumer job created exactly once effect, none skipped |
| `TestOutbox_CrashMidBatch` | Kill the relay transaction | Rows are claimed again, effects stay idempotent |
| `TestReview_Atomicity` | Inject a failure after the evidence insert | Review, evidence and submission state all roll back |
| `TestEvidence_AppendOnly` | Try `UPDATE` and `DELETE` as the application role | Both rejected |
| `TestConfidence_ConcurrentRecompute` | Many recomputes with interleaved new evidence | Final row equals a fresh recompute, `computed_at` never goes backwards |
| `TestProgress_OptimisticLock` | Two clients update the same topic with the same version | One succeeds, one gets `412` |
| `TestMessages_Seq_Contiguous` | 200 concurrent messages in one room | Unique, gapless `seq`, duplicates by `client_id` collapsed |
| `TestSyncCursor_Gapless` | Concurrent notifications to one user | `seq` values are contiguous and unique |
| `TestStreak_ConcurrentActivities` | 50 concurrent activities on one day | One activity-day row, streak counted once |
| `TestRefreshToken_Reuse_RevokesFamily` | Use an old refresh token after rotation | Whole family revoked |
| `TestRateLimit_Concurrent` | 1,000 requests across simulated nodes | Admitted count within bucket capacity plus refill |
| `TestWS_SlowConsumer_Dropped` | One client never reads, others read | Slow client gets `resync` and disconnects, others unaffected, no goroutine leak |
| `TestHub_NoDataRace` | Join, leave, publish concurrently | No race reported |

## 4. End-to-end journeys (acceptance for the MVP)

| Id | Journey |
| --- | --- |
| J1 | Sign in, onboard, get roadmap recommendations with reasons, start a roadmap, update progress, add notes |
| J2 | Run three simulations with reflections, receive a Career Fit Report |
| J3 | See a gap report, enroll in a mission, upload, submit with process log, receive a mentor review, evidence and confidence appear, gap report updates, public profile shows the skill |
| J4 | Team mission: form a team, last seat race, submit, review gives evidence to members with contributions |
| J5 | Book a mentor, mentor sees the brief, adds action items, completes session, student marks items done, both rate |
| J6 | Create and join a room across two `ws` nodes, ordered messages, goals, timer, reconnect and resume |
| J7 | Notifications on all devices, push skipped when a socket is active, offline mutations replayed without duplicates |
| J8 | Admin approves a mentor, publishes a roadmap and a mission, resolves a report, flips a flag |
| J9 | Account deletion: tokens revoked, profile gone, purge event handled by every module |

Each journey is one Go test file under `test/e2e` with a readable step-by-step narrative.

## 5. Contract and authorization tests

- **OpenAPI conformance:** a test middleware validates every response in integration tests against `api/openapi.yaml`.
- **Event schemas:** every produced event is validated against `events/schemas`. CI fails on a breaking schema change.
- **Authorization matrix:** generated from OpenAPI (operation, documented roles). For each operation it calls as anonymous, as each role, and as a different owner, and asserts 401, 403 or success as documented. A new route without role metadata fails the build.

## 6. Performance tests

- **Benchmarks** (required): confidence scoring, advisor scoring, availability computation, dashboard JSON encoding, outbox batch build, text normalisation, room hub broadcast, rate-limit decision. CI compares to the main branch with `benchstat` and fails above 10% slowdown or any increase in allocations per operation without an explanation.
- **Load (k6)** scenarios in `loadtest/`: `browse-and-progress` (read-heavy), `booking-burst` (contended slots), `submission-flow` (upload, submit, review), `room-chat` (WebSocket fan-in and fan-out), `notification-sync`. Thresholds mirror `12-go-concurrency-performance.md` section 9: p95 budgets and error rate under 0.1%.

## 7. Coverage and quality gates

- Domain packages: at least 90% statement coverage. App layer: at least 80%. Adapters are covered by integration tests, tracked but not gated by a number.
- Coverage is a floor, not a goal. Reviewers look for missing cases (edge, failure, concurrency), not only the percentage.
- Fuzz tests for parsers and validators (handle, commit SHA, repo URL, text normalisation).

## 8. CI stages

1. `make generate` and `git diff --exit-code` (generated code is current).
2. Lint, `go vet`, `govulncheck`.
3. Unit tests with `-race`.
4. Integration and concurrency tests (testcontainers).
5. E2E journeys.
6. OpenAPI breaking-change check (`oasdiff`) and event schema compatibility.
7. Benchmarks on PRs that touch hot paths, nightly for all.
8. Build images and scan them. On main: deploy to staging, run smoke and k6 smoke, promote with canary.
