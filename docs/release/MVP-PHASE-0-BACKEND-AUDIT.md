# MVP Phase 0 — Backend Repository Revalidation and Release Baseline

**Date:** 2026-12-25  
**Scope:** Backend only (`backend/` and backend release docs). No frontend files were changed or revalidated in this pass.

## 1. Baseline

| Item | Value |
|---|---|
| Branch | `main` |
| Local HEAD | `f55b8f97cfa7213db728127ae69a0ec83daad141` |
| `origin/main` after `git fetch origin main` | `f55b8f97cfa7213db728127ae69a0ec83daad141` |
| HEAD commit | `2026-12-24T23:36:30+02:00 feat(search): implement PostgreSQL adapter for search module` |
| Working tree | Dirty: 93 changed/untracked paths from the current MVP work (backend auth, booking events, admin analytics, privacy endpoints, frontend UI, docs). |
| Contract | `backend/api/openapi.yaml` — 136 operations, no duplicate `operationId`. |
| Toolchain | Go 1.27.5; golangci-lint v2.15.0; sqlc v1.31.1; oapi-codegen v2.9.0; River v0.51.2; pgx v5.13.0 (`docs/VERSIONS.md`). |
| Docker | Unavailable in this environment. Integration tests and a fresh migration run were not executed. |

**Release baseline note:** `main` on the remote is still the pre-MVP-work commit. The current changes are not committed, so this tree cannot be tagged or deployed as a release until the work is reviewed and committed.

## 2. Verification run in this pass

| Check | Result |
|---|---|
| `go test -short ./...` | Pass; 47 packages `ok`. |
| `go test ./internal/archtest -v` | Pass; module boundary guard passes. |
| `sqlc diff` | Pass; no SQLC drift. |
| `oapi-codegen` regeneration | Completed; generated file remains tracked-modified from current work. |
| OpenAPI lint (`@redocly/cli@2`) | Valid; 0 errors, 0 warnings. |
| Integration tests (`-tags=integration`) | Not run: 33 tagged files require Docker/Postgres/Redis. |

## 3. Module and application service inventory

| Module | App services / use cases | HTTP handlers | Migrations / queries | Jobs / adapters | Test baseline |
|---|---|---|---|---|---|
| `identity` | auth exchange/refresh/logout, email register/verify/login/resend/password reset, account restore/delete/export, profiles, mentor applications, ws ticket | 26 handler methods | 3 migrations (`00001`–`00003`), sqlc package `identitydb` | Google verifier, Noop local fallback, SMTP mailer, `identity.purge.accounts` daily | 5 unit files + 1 integration file; email-auth app/handler tests still missing |
| `catalog` | public catalog reads, admin roadmap/rubric CRUD/publish | 16 methods (`handler.go` + `admin.go`) | 1 migration, sqlc `catalogdb` | review-expiry daily, links-check weekly | 6 unit files + 1 integration file |
| `learning` | roadmap progress, notes, advisor, streak/activity, skill state, gap report, dashboard, event consumers | 13 methods | 4 migrations, sqlc `learningdb` | streak rollover daily, skill-state/gap/activity consumers | 6 unit files + 1 integration file |
| `sim` | simulation list/read, runs, steps, reflection, career fit | 8 methods | 2 migrations, sqlc `simdb` | stale-run abandon daily | 1 unit file + 1 integration file |
| `mission` | missions/enrollments, teams, submissions, resubmit, process log, snapshot worker | 11 methods (`handler.go` + `processlog.go`) | 2 migrations, sqlc `missiondb` | submission snapshot worker when S3 is configured | 9 unit files + 3 integration files |
| `verify` | reviewer settings, assignment consumer/sweep, review submission, reviewer queue/assignment | 4 methods | 1 migration, sqlc `verifydb` | assign sweep 5m, capacity rollover weekly | 5 unit files + 1 integration file |
| `evidence` | evidence ledger, confidence projection/recompute, profile visibility/public profile | 3 methods | 3 migrations, sqlc `evidencedb` | confidence consumer, decay daily, rebuild on demand | 7 unit files + 1 integration file |
| `mentoring` | availability, instant bookings, cancellation/complete/no-show, meeting-link update, brief, notes, action items, feedback, mentor discovery bridge | 18 methods | 2 migrations, sqlc `mentoringdb` | hold expiry 5m, no-show sweep 5m | 7 unit files + 3 integration files |
| `rooms` | rooms/membership/messages, moderation, sessions/goals/check-ins, reports | 15 methods | 3 migrations, sqlc `roomsdb` | auto-end 1m, reminders 1m, counter reconcile daily | 6 unit files + 1 integration file |
| `notify` | inbox notifications, sync feed/mutations, preferences, devices, delivery worker | 7 methods | 1 migration, sqlc `notifydb` | inbox consumer, delivery worker; WS/Web Push/SMTP channels | 1 integration file only; no unit tests |
| `search` | ranked mentor/roadmap/room search, search index consumers | 3 methods | 2 migrations; **raw pgx SQL only, no `queries/search`, no sqlc block** | mentor/roadmap/room/mission search consumers | 1 domain unit file; no integration file |
| `admin` | reports/resolution, flags, audit log reader, analytics snapshot | 7 methods | 1 migration, sqlc `admindb` | none | 1 integration file only; no unit tests |
| `employer`, `payment` | placeholders only (`doc.go`, `.gitkeep` dirs) | none | none | none | none; deferred by `MVP-SCOPE.md` decisions 3 and 9 |

## 4. OpenAPI, router, and auth verification

- Contract has **136 operations**; module and media handlers expose **132 methods** plus 4 platform operations (`healthz`, `readyz`, `ping`, `getJwks`) = **136**. Generated strict server enforces interface implementation.
- Public surface: **22 paths** have `security: []`. `cmd/api/authz_matrix_test.go` and `internal/platform/authz/authz_matrix_test.go` pass and match `isPublicPath` against the contract.
- Admin paths under `/v1/admin/*` require the `admin` role. Reviewer-only paths require the `reviewer` role. Ownership/membership checks live in service handlers.
- Upload operations always exist in the contract, but the media handler is mounted only when `NEX_S3_ENDPOINT` is set. Without it, `POST /v1/uploads/presign` and `POST /v1/uploads/{id}/complete` return `501 not_implemented`.
- `If-Match` contract now documents `412 version_conflict`, so open question Q1 is resolved.
- `/v1/sync` still has no documented `410 sync_expired` response in OpenAPI; table-driven Q2 remains open.
- Only two rate-limit policies are mounted in `cmd/api`: global IP limit and strict `/v1/auth/*` policy. `PublicRead`, `AuthenticatedRead`, `Write`, and `Upload` policies exist in `platform/ratelimit` but are unused. Per-action limits are not implemented.
- Access JWTs use one static Ed25519 key from `NEX_AUTH_PRIVATE_KEY_FILE`; JWKS publishes one key. No multi-key rotation window exists yet.

## 5. Database migrations and SQLC

- **34 SQL migration files** across 13 schema folders. `migrations.Order` includes all 13 active schemas; `payment` is commented out and `employer` has no migration folder.
- `sqlc.yaml` has 12 blocks (platform + identity, catalog, learning, sim, mission, verify, evidence, mentoring, rooms, admin, notify).
- **Gap:** `search` has no sqlc block or `queries/search` folder. Its store uses handwritten pgx SQL, so SQLC drift checks do not cover search queries.
- SQLC conventions debt found during scan: 41 `CREATE INDEX` statements have no adjacent comment naming the query they serve; 38 foreign-key columns are not inline `PK`/`UNIQUE` and need review to confirm explicit indexes. This is a review list, not proof that every index is missing.
- Fresh migration execution and rollback/expand checks were not run because Docker is unavailable.

## 6. Background jobs and schedules

`cmd/worker` registers workers for: catalog review expiry and link checks, simulation abandon, learning streak rollover, evidence rebuild/decay, identity account purge, verify sweep/capacity rollover, mentoring hold expiry/no-show sweep, rooms auto-end/reminders/counter reconcile, notify delivery, mission snapshot (optional S3), partitions ensure, retention cleanups (idempotency/outbox/processed events), media process/sweep (optional S3).

Periodic entries found: platform partitions ensure (24h), idempotency cleanup (1h), outbox cleanup (24h), processed cleanup (24h), catalog review expiry (24h), catalog links check (7d), simulation abandon (24h), evidence decay (24h), identity purge (24h), verify assign sweep (5m), verify capacity rollover (7d), mentoring holds expiry (5m), mentoring no-show sweep (5m), rooms auto-end (1m), rooms reminders (1m), rooms counter reconcile (24h), media sweep (1h when S3 configured).

## 7. Outbox events: schemas, producers, consumers

Produced event types (19): `user.registered`, `mentor.application.submitted`, `mentor.approved`, `profile.updated`, `user.purge`, `booking.confirmed`, `booking.cancelled`, `submission.created`, `room.created`, `room.session.ended`, `simulation.run.completed`, `career_fit.updated`, `roadmap.published`, `evidence.added`, `skill_confidence.updated`, `verification.completed`, `review.assigned`, `review.unassigned`, plus `mission.published`.

Event schema files present: 14. **Missing schema files for produced events:** `booking.confirmed`, `booking.cancelled`, `review.assigned`, `review.unassigned`, `mission.published`.

Consumer mapping:
- `notify.inbox`: `booking.confirmed`, `booking.cancelled`, `action_item.created`, `review.assigned`, `verification.completed`, `mentor.approved`.
- `learning`: `skill_confidence.updated`, `evidence.added`, `roadmap.published`, `room.session.ended`.
- `evidence.confidence`: `evidence.added`.
- `verify.assign`: `submission.created`.
- `mission.snapshot`: `submission.created`.
- `search`: `mentor.approved`, `profile.updated`, `roadmap.published`, `room.created`, `mission.published`.
- **Produced events with no registered consumer:** `user.registered`, `mentor.application.submitted`, `user.purge`, `simulation.run.completed`, `career_fit.updated`, `review.unassigned`.
- **Subscribed event with no producer found:** `action_item.created` (notify inbox subscribes, but mentoring never appends this event). Action-item notifications will not fire.
- **Privacy blocker:** `user.purge` has no module erase consumers. Identity anonymizes itself, but mentoring/evidence/mission/learning/rooms/notify rows for the account are not erased by the purge sweep.
- `mission.published` is emitted by a startup goroutine in `cmd/worker` that walks all missions and appends events on every boot, not by a mission transaction. This can emit duplicates at startup and has no schema file.
- `Registry.Missing()` exists but is not called at worker startup; the worker does not fail fast on a produced event without consumers. No runtime JSON-schema validation is wired.

## 8. Auth, providers, and production config

- Google provider: real RS256 verifier against Google JWKS with issuer, audience, expiry, `iat` skew, and key-cache max-age checks. `Noop` is used only when `NEX_GOOGLE_CLIENT_ID` is empty (local); production requires it.
- Production config requires `NEX_AUTH_PRIVATE_KEY_FILE`, `NEX_GOOGLE_CLIENT_ID`, `NEX_SMTP_ADDR`, `NEX_SMTP_FROM`. It validates SMTP `host:port`, S3 credentials when `NEX_S3_ENDPOINT` is set, and ClamAV `host:port` when set.
- Production config does **not** require `NEX_S3_ENDPOINT`, `NEX_VAPID_PUBLIC_KEY`/`NEX_VAPID_PRIVATE_KEY`, `NEX_CLAMAV_ADDR`, or a reachable Redis. Consequences: upload routes return 501 without S3, Web Push is disabled without VAPID (documents say Web Push is a launch channel), Redis outage disables WS tickets/realtime and falls back to memory rate limiting. These are release config gaps for later phases.
- Local SMTP absence logs only a warning; it does not send mail and does not log the recipient or the verification/reset link. Identity SMTP templates are bilingual (Arabic default, English for `en`).
- Meeting provider uses Jitsi-compatible HTTPS links under `NEX_MEETING_BASE_URL`; mentor replacement link is validated (`HTTPS`, public host). No fake `meet.example.com` remains.
- S3 uses a small custom SigV4 implementation; ClamAV scan is optional and skipped when not configured; Web Push uses custom VAPID implementation.

## 9. Test and workflow verification status

- Unit baseline passes. 33 integration-tagged test files exist; Docker is unavailable, so none ran here.
- Integration coverage gaps by module: `search` has no integration test; `admin` and `notify` have integration tests only and no unit tests; `identity` integration file now covers auth basics, the email register/verify/login/resend/reset flow, onboarding persistence, suspension, duplicate email/linking and mentor approval/profile update (compiled, not run here because Docker is unavailable); `identity` app unit tests cover these use cases.
- End-to-end J1–J9 tests are still missing.
- Existing integration workflows (not run here): auth exchange/refresh/logout, booking slot exclusion/concurrency, review + evidence transaction, rooms WebSocket fan-out. Plan/verify these when Docker is available.

## 10. Previous audit findings revalidated

| Previous finding | Current status |
|---|---|
| Identity provider is Noop / no real sign-in provider | Resolved in code: Google verifier implemented and wired; production requires client ID. Operational Google client credentials remain open. |
| Learning advisor returns empty placeholder | Resolved: rules-based catalog-aware advisor implemented with `RecommendRoadmaps`, signals/profile fill, tests. |
| Mentor discovery returns empty stub | Resolved in backend: search module + search consumers wired; `/v1/mentors` uses search-backed discovery. Search uses raw SQL and has no integration test. |
| Meeting link uses `meet.example.com` | Resolved: Jitsi-compatible HTTPS provider and validated mentor link update endpoint. |
| Reflection save endpoint not obvious | Resolved: `POST /v1/simulation-runs/{id}/reflection` is in contract and handler. |
| Notifications missing / unclear | Implemented: 7 notify endpoints, inbox consumer, sync, preferences/devices, delivery worker and channels. Gaps: VAPID not production-required, no unit tests, action-item event has no producer. |
| Admin mission management absent | Resolved by scope: missions/simulations are seeded by `cmd/migrate/seed` (decision 7); no admin mission CRUD is required for MVP. |
| Career-fit semantics need documentation | Backend endpoint/rules implementation exists; keep formula/provenance review in Phase 4 verification. |
| Rooms realtime not verified | Backend gateway, tickets, Redis pub/sub and integration tests exist; runtime verification is blocked by Docker. |
| Frontend auth/route/dashboard gaps | Auth sign-in/verify-email and `/reset-password` exist with Arabic/English messages; BFF cookie session and reset form are tested/buildable. Student onboarding and mentor application/admin review UI remain missing. |

## 11. Blocking findings for later phases (prioritized)

1. **Privacy:** add module `user.purge` erase consumers and tests; current purge only anonymizes identity rows.
2. **Events:** add schemas for 5 missing event types; fix or remove `action_item.created` subscriber (or emit the event from mentoring action-item creation); call `Registry.Missing()` and validate schemas.
3. **Rate limits:** wire `Upload`/`Write`/`PublicRead` per-action policies (login already strict).
4. **Production configuration:** require S3 (or explicit disable path), VAPID keys for Web Push, Redis readiness and clarify ClamAV policy.
5. **Search persistence:** decide sqlc coverage for search queries and add search integration tests.
6. **Tests:** add identity email-auth app/handler/integration tests, admin/notify unit tests, and run all 33 integration files in an environment with Docker; add E2E J1–J9.
7. **JWT key rotation:** add key ring/rotation procedure and JWKS multi-key support before production.
8. **Database conventions:** resolve index-comment and FK-index review items; run fresh migrations.
9. **Export/deletion contract:** cross-module export categories, async export/expiry if required, and end-to-end deletion test.
10. **Contract:** document `410 sync_expired` on `/v1/sync` or confirm final code with the frontend team.
