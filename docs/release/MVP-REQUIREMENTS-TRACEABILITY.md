# MVP Requirements Traceability

Scope source: `docs/product/MVP-SCOPE.md`. Contract: `backend/api/openapi.yaml`
(136 operations). Status values: Implemented, Partial, Missing, Deferred.

**Phase 0 backend revalidation:** 2026-12-25 baseline is recorded in
`docs/release/MVP-PHASE-0-BACKEND-AUDIT.md` (commit `f55b8f97cfa7213db728127ae69a0ec83daad141`,
dirty working tree). Backend columns/status were revalidated in this pass.
Frontend integration was not revalidated because this pass is backend-only;
frontend notes below are the existing baseline only.

| FRD ID | Requirement | Backend module | API / code | Database | Frontend | Test | Status | Evidence |
|---|---|---|---|---|---|---|---|---|
| FR-AUTH-02 | Role choice; one user can be student and mentor | identity | `/v1/auth/exchange`, `/v1/auth/email/*`, `/v1/me`, role middleware | `identity.users`, `identity.user_roles` | `(auth)/sign-in`, BFF cookie session | auth app unit tests; integration-tag tests added (not run locally) | Partial | Google exchange, email login/register and HttpOnly BFF session done; duplicate email/linking, suspension and approved mentor role covered by tests; role-based UI guards done |
| FR-AUTH-03 | Student onboarding | identity | `GET/PUT /v1/me/student-profile` | `identity.student_profiles` | missing | app/domain tests + integration-tag test added (not run locally) | Partial | API done, required onboarding fields enforced, progress survives refresh/login in tests; UI missing |
| FR-AUTH-04 | Student profile + privacy | identity, evidence | profile endpoints, `PATCH /v1/me/profile-visibility` | profiles, `evidence.profile_settings` | missing | handler + app tests | Partial | API done; suspended users and pending mentor headlines are hidden from public profile lookups; evidence visibility tests exist; UI missing |
| FR-AUTH-05 | Mentor application + admin approval | identity, admin | `/v1/mentor-applications*`, approve/reject | `identity.mentor_applications` | baseline only (not revalidated) | app unit tests + integration-tag test added (not run locally) | Partial | Backend API and admin queue done; event schemas present; submit/reject/re-apply/approve/profile permissions covered by app tests; approve/reject frontend gap remains. |
| FR-AUTH-06 | Arabic-first RTL + English | — | — | — | `src/app/[locale]`, messages | `check-messages` | Partial | Locale shell done; feature screens missing |
| FR-SIM-01..06,08 | Simulation library, steps, reflection, Career Fit | sim, catalog | `/v1/simulations*`, `/v1/simulation-runs*`, `/v1/simulation-runs/{id}/reflection`, `/v1/me/career-fit` | `sim.*` | baseline only (not revalidated) | sim unit + integration files (integration not run) | Partial | Backend endpoints implemented; `simulation.run.completed` and `career_fit.updated` have schemas but no consumers. |
| FR-GAP-01..07 | Taxonomy, gap report, updates after verification | catalog, learning | `/v1/me/gap-report`, `/v1/me/skill-state` | `learning.gap_reports`, `skill_state` | missing | consumer tests | Partial | Backend evidence-derived; UI missing |
| FR-MIS-01..09,12 | Missions, teams, submissions, process log | mission, media, verify | `/v1/missions*`, `/v1/teams*`, `/v1/submissions*`, uploads | `mission.*`, `platform.media_objects` | missing | integration + concurrency | Partial | Backend done; UI missing |
| FR-VER-01..06,11,12 | Reviewer assignment, rubric review, evidence, immutable reviews | verify, evidence | `/v1/reviewer/*`, `POST /v1/submissions/{id}/reviews` | `verify.*`, `evidence.evidence_items` | missing | integration (rollback, concurrency) | Partial | Backend done; UI missing |
| FR-PRF-01..03 | Skills, evidence details, public share link | evidence | `/v1/me/evidence`, `/v1/profiles/{handle}` | evidence ledger + confidence | missing | handler tests | Partial | API done; UI missing |
| FR-RM-01..05,07,08,10,11 | Roadmaps, advisor, progress, notes, brief | catalog, learning, mentoring | `/v1/roadmaps*`, `/v1/me/roadmaps*`, `/v1/bookings/{id}/brief` | `catalog.*`, `learning.*` | missing | unit + integration | Partial | Backend done; UI missing |
| FR-MB-01,03,04,05 | Mentor search, profile, availability, instant booking | search, mentoring | `/v1/search/mentors`, `/v1/mentors*`, `/v1/bookings` | `search.documents`, `mentoring.*` | missing | app + provider + integration files | Implemented | Approved-only mentor search, availability validation, instant booking, capacity and overlap checks, idempotency, notifications and audit; UI missing |
| FR-SES-01 | External video link with booking | mentoring | `NEX_MEETING_BASE_URL` provider, `Booking.meetingUrl`, `PUT /v1/bookings/{id}/meeting-link` | `mentoring.bookings.meeting_url` | mentor workspace lists bookings | provider + validation + app tests | Implemented | Jitsi-compatible HTTPS links; mentor can replace link with validated public HTTPS URL; link included in booking notification email |
| FR-SES-02..05 | Notes, action items, reminders, no-show | mentoring, notify | `/v1/bookings/{id}/notes`, action items, feedback, jobs | `mentoring.*` | baseline only (not revalidated) | app + integration files (integration not run) | Partial | Notes, action items, feedback gating and audit are tested; mentoring now emits `booking.completed`, `booking.no_show` and `action_item.created` with tests. |
| FR-ROOM-01,02,04,05,07,10 | Rooms, messages, goals, timers, moderation | rooms, ws | `/v1/rooms*`, `/v1/room-sessions*`, WS gateway | `rooms.*` | baseline only (not revalidated) | unit files + integration/gateway files tagged; not run (Docker unavailable) | Partial | Backend done; runtime/gateway verification blocked. Redis optional config disables WS tickets/realtime. |
| FR-PRG-01,02,04,05 | Dashboard, streaks, commitments | learning, mentoring | `/v1/me/dashboard`, `/v1/me/streak` | `learning.activity_days` | student home dashboard | unit | Partial | Home dashboard reads streak, bookings, action items and recommendations; commitments UI missing |
| FR-ACD-01,03 | Academic course catalog and discovery | catalog | — | — | — | — | Deferred | `MVP-SCOPE.md` decision 3 |
| FR-OPP-01..08 | Employer and opportunities | employer | — | — | — | — | Deferred | Post-MVP |
| FR-AUTH-01 | Email + Google sign-in, email verification | identity | `/v1/auth/exchange`, `/v1/auth/email/{register,verify,login,resend}`, `/v1/auth/password/{forgot,reset}`, `/v1/auth/account/restore` | `identity.email_credentials`, `identity.email_tokens`, `identity.users`, `identity.auth_identities` | `(auth)/sign-in`, `/reset-password` page | app/domain tests + integration-tag tests added (not run locally); reset form unit test | Implemented | Google verifier rejects unverified email; email auth hashed single-use tokens, 24h verify / 1h reset TTL, resend, recovery, unverified login blocked, bilingual SMTP mailer (Arabic default/English), no token/recipient logging; strict auth IP rate limit. Gap: live Google/SMTP operational verification blocked by credentials. |
| NFR — Deletion | Account deletion request and purge | identity, all modules | `POST/DELETE /v1/me/deletion`, `POST /v1/auth/account/restore`, `user.purge`, worker `identity.purge.accounts` | `identity.users.deletion_purged_at` | baseline only (not revalidated) | domain tests; end-to-end pending | Partial | Request revokes sessions, password-confirmed restore inside 30-day grace, purge sweep anonymizes identity and emits user.purge. **Blocker:** no module consumers for `user.purge`; linked module data is not erased. |
| NFR — Export | User data export | identity | `GET /v1/me/export` | identity tables | baseline only (not revalidated) | no handler/integration test found | Partial | Synchronous JSON export of account, roles, profiles and latest application; background generation, expiry and cross-module categories pending |
| FR-CAR-01,02,03,06 | Career mentoring: mentor discovery/profile, availability, sessions, rooms | search, mentoring, rooms | `/v1/mentors*`, `/v1/search/mentors`, `/v1/bookings`, `/v1/rooms*` | `search.mentor_docs`, `mentoring.*`, `rooms.*` | baseline only (not revalidated) | unit + integration files (not run) | Partial | Backend core done; search raw SQL/no integration test; frontend baseline gap. |
| FR-RM-09 | Roadmap admin publish/versioning (partial by scope) | catalog | `/v1/admin/roadmaps*`, `/v1/admin/rubrics*` | `catalog.roadmaps`, `catalog.roadmap_versions` | baseline only (not revalidated) | catalog unit + integration files (integration not run) | Implemented | Admin CMS, working copy ETag, publish snapshots and validation block are implemented. |
| FR-MB-02 | Mentor profile review/application (partial by scope) | identity, admin | `/v1/mentor-applications*`, admin approve/reject | `identity.mentor_applications` | baseline only (not revalidated) | integration file present; not run | Partial | Backend flow done; frontend baseline gap. |

### Requirement IDs classified partial or deferred by `MVP-SCOPE.md`

| Scope group | Backend mapping |
|---|---|
| FR-SIM-07,10; FR-GAP-08; FR-MIS-10; FR-RM-06,12,13,14; FR-MB-06; FR-SES-06; FR-ROOM-02 mock-interview/06,08,09; FR-PRG-06,07,08; FR-AUTH-07 | Deferred / out of MVP scope; no backend work required for first release. |
| FR-VER-07..10 and company reviewer part of FR-VER-01 | Deferred/partial by scope; peer + mentor review implemented. |
| FR-PRF-04,05; FR-MIS-11; FR-CAR-04,05; FR-RM-09; FR-MB-02; FR-ACD-01,03 | Partial by scope; backend coverage noted in the rows above or by `MVP-SCOPE.md`. |
| FR-OPP-01..08 and payments | Deferred; `employer`/`payment` modules are placeholders only. |


## Workflow integration test coverage

| Workflow | Integration test | Notes |
|---|---|---|
| Auth exchange/refresh/logout | `identity/adapters/http/identity_integration_test.go` | Real Postgres testcontainers |
| Booking slot exclusion | `mentoring/adapters/postgres/mentoring_integration_test.go` | Concurrency test |
| Review + evidence transaction | `internal/integration/review_integration_test.go` | Atomic evidence/mission state |
| Rooms WebSocket fan-out | `cmd/ws/gateway_integration_test.go` | Redis + Postgres |
| End-to-end J1–J9 | Missing | Release blocker REL-028 |

## Endpoints without frontend consumers

Frontend consumers now cover the BFF cookie session (`frontend/src/app/api/[...path]/route.ts`),
sign-in/register/google exchange/verify-email/restore, student home dashboard, mentor bookings,
admin analytics and application queue, and account settings export/deletion.
Most feature operations (catalog, learning, simulations, missions, evidence, rooms, mentoring
booking flows, reviewer console, admin CMS) still have no frontend UI; tracked by REL-020/REL-021.


## Phase 0 backend findings and gaps

### Requirements with no or partial backend implementation

| Area | Backend status | Gap to close |
|---|---|---|
| Account purge across modules | Partial | `user.purge` emitted daily; add erase consumers in every module and an end-to-end deletion test. |
| Data export | Partial | Identity-only synchronous export; add cross-module categories and optional async export/expiry. |
| Notifications | Partial | Inbox/sync/delivery/channels exist; `action_item.created` is now emitted by mentoring, Web Push keys are not required in production config, admin/notify have no unit tests. |
| Event contracts | Partial | Missing schemas for `booking.confirmed`, `booking.cancelled`, `review.assigned`, `review.unassigned`, `mission.published`; no startup `Registry.Missing` or schema validation; `mission.published` emitted at worker boot. |
| Per-action rate limits | Partial | Only global IP and `/v1/auth/*` are mounted; upload/write/read policies are unused. |
| Search module | Partial | Raw pgx SQL (no sqlc block/`queries/search`), no integration test. |
| Identity email auth | Implemented in code | Domain test only; app/handler/integration tests missing; email templates are English-only. |
| Admin / notify modules | Partial (runtime) | Integration files exist but Docker is unavailable; no unit tests. |
| JWT key rotation | Missing | Single static key/one JWKS key; no rotation procedure. |
| Sync expiry contract | Partial | `/v1/sync` lacks documented `410 sync_expired`; open question Q2. |
| Frontend integration matrix fields | Not revalidated | Backend-only pass; existing frontend notes are baseline only. |

### Backend workflows without integration tests in this environment

- All 33 integration-tagged test files were skipped. None ran because Docker is unavailable.
- Workflows covered by existing integration files (not run): auth exchange/refresh/logout, booking slot exclusion/concurrency, review + evidence transaction, rooms WebSocket fan-out, catalog/learning/sim/mission/mentoring/notify/verify postgres paths, platform media/outbox/idempotency/partitions/retention/flags/ratelimit/audit/wsticket, notification persistence.
- Missing integration coverage: `search` module; `identity` email-auth/account-lifecycle HTTP flows; end-to-end J1–J9 user journeys.

### Requirements intentionally deferred (confirmed by `MVP-SCOPE.md`)

Academic catalog/discovery (FR-ACD except mentor kinds/sessions/rooms), employer/opportunities (FR-OPP), payments, LiveKit/audio/video, recurring room schedules/RSVP, and other post-MVP items remain Deferred.
