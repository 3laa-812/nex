# NEX — Master Backend Implementation & Production Readiness Plan

**Repository:** `https://github.com/3laa-812/nex`  
**Reviewed ref:** `main`  
**Latest main commit observed during this review:** `a357684f300bbac9159be1c1301a5f3a74300ed3` — `feat(docs): add implementation plan and production readiness status`  
**Review date:** 2026-12-27  
**Scope:** Backend/product decisions, backend code, API contract, provider configuration, privacy, reliability, and release readiness. Frontend feature implementation is explicitly excluded from this backend plan, except for API/BFF contract compatibility and end-to-end proof.

> This is a repository-backed planning assessment, not a claim that tests were executed during this review. GitHub source files and project documentation were inspected. Do not treat older audit tables as current code truth without revalidation. No commits or repository changes were made as part of this review.

## 1. Executive summary

NEX has a substantial Go modular-monolith backend. The existing platform already contains identity/auth, catalog, learning, simulations, missions, verification, evidence, mentoring, rooms/WebSocket, notifications/sync, search, admin/moderation, PostgreSQL persistence, Redis integration, an outbox/River worker architecture, idempotency middleware, rate-limiting infrastructure, audit support, and production deployment configuration.

The backend is **not production-ready yet**. The gap is not “build the backend from scratch”; it is to reconcile the expanded approved MVP, close the remaining business workflows, harden provider guarantees, verify privacy and event semantics, and prove the whole journey in a real staging environment.

### Most important conclusions

1. **Do not rebuild existing modules.** M0–M13 are marked complete in `docs/BE/PROGRESS.md`; the current task is targeted completion and verification.
2. **The decision set expands the old MVP contract.** In particular: full CMS for Roadmaps/Rubrics/Missions/Simulations, Weekly Digest, account/role administration, moderation targets, multi-Career-Target support, mission attempt/deadline policies, and richer mentoring/review lifecycles.
3. **Production configuration is not yet aligned with the approved provider decision.** The code accepts SMTP or Brevo and does not require Redis in `Config.validate()`. Redis failures can fall back to in-process rate limiting. The approved production contract requires PostgreSQL, Redis, JWT signing keys, and Brevo HTTPS.
4. **Idempotency has a critical transaction gap.** The current middleware reserves a key, runs the handler, then persists the completed response in a separate operation. A crash after the business effect but before completion can replay a state-changing request. The approved decision requires atomicity with the business effect for critical operations.
5. **Account purge is partly implemented, but object-storage deletion and retention semantics are not proven.** Worker code subscribes multiple modules to `user.purge`; the media/object-storage cleanup path and anonymized retained records still need explicit coverage.
6. **Mentoring session completion is materially different from the approved decision.** Current service code allows only the Mentor to complete a booking immediately. The approved behavior allows either participant to confirm, opens a 24-hour objection window, and finalizes automatically if no objection occurs.
7. **Current contract does not expose the full approved mentoring workflow.** The checked OpenAPI booking operations include booking, cancel, complete, no-show, meeting link, feedback, and action items; no reschedule/objection/reply operations were found in the inspected booking section.
8. **Recent code changes are ahead of some status documents.** Brevo HTTPS was added in commits `48899b2` and `ce468f7`; the auth/onboarding branch was merged as PR #3 (`7fcf452`); latest docs commit is `a357684`. `PROGRESS.md`, the Phase-0 audit, traceability, and implementation plan still contain historical observations that must be reconciled rather than blindly followed.

## 2. Sources inspected and evidence quality

### Current repository evidence inspected

- `docs/product/MVP-SCOPE.md`
- `docs/adr/FRD.md`
- `docs/BE/implementation-plan-remaining.md`
- `docs/BE/MVP-production-readiness.md`
- `docs/BE/PROGRESS.md`
- `docs/BE/path-to-production.md`
- `docs/BE/01-architecture.md`
- `docs/BE/04-api-contract.md`
- `docs/BE/05-domain-rules.md`
- `docs/BE/06-events-and-jobs.md`
- `backend/docs/OPEN-QUESTIONS.md`
- `docs/release/MVP-PHASE-0-BACKEND-AUDIT.md`
- `docs/release/MVP-REQUIREMENTS-TRACEABILITY.md`
- `backend/api/openapi.yaml`
- `backend/cmd/api/main.go`
- `backend/cmd/worker/main.go`
- `backend/internal/platform/config/config.go`
- `backend/internal/platform/idempotency/middleware.go`
- `backend/internal/modules/mentoring/app/service.go`

### Recent repository history observed

- `a357684` — add implementation plan and production readiness status.
- `d07101b` — update Swagger UI and public access tests.
- `7fcf452` — merge auth/onboarding PR #3.
- `e412650` — profile lint fixes.
- `3ba7525` — auth/onboarding implementation commit.
- `ce468f7` — worker notifications switched to Brevo HTTPS and `NEX_BREVO_API_KEY` documented.
- `48899b2` — Brevo HTTPS mailer added for identity verification.

### Evidence labels used in this plan

- **Implemented (code evidence):** relevant current source code or route was inspected and the behavior is present.
- **Partial:** some underlying capability exists, but it does not satisfy the approved behavior end-to-end.
- **Missing (contract/code evidence):** the inspected API contract/source does not contain the required operation/behavior. Before implementation, search all relevant modules and tests once more.
- **Historical / stale:** old audit or progress status conflicts with later source changes or commits.
- **Not verified:** source hints exist, but integration/runtime/production behavior was not proven here.

## 3. Reconciliation: old scope versus approved decisions

Update `docs/product/MVP-SCOPE.md` and `docs/release/MVP-REQUIREMENTS-TRACEABILITY.md` before treating the old release plan as authoritative.

| Area | Old documented scope/status | Approved decision | Required reconciliation |
|---|---|---|---|
| Admin role bootstrap | Old remaining-work plan calls for CLI bootstrap and reviewer grant | CLI first Admin; Admin-managed role API after bootstrap | Keep CLI; add audited Admin/Reviewer role management; protect last Admin |
| Account lifecycle | 30-day grace and identity anonymization described | Explicit immediate deactivation, 30-day restore, final purge; retain only necessary records anonymized | Define category-by-category purge/retain/anonymize matrix |
| Admin suspension | Historical FRD gap / partial | Suspend/reactivate with reason, revoke sessions, audit | Add explicit Admin workflow and tests |
| CMS | Old MVP only Roadmaps/Rubrics; Missions/Simulations seeded | Roadmaps, Rubrics, Missions, Simulations full CMS | Expand scope, CRUD, lifecycle, versioning, permissions, audit |
| Weekly Digest | Old events/jobs doc says P1 / not MVP | Included in MVP | Add schedule, bilingual templates, preference, unsubscribe, dedupe, retry tests |
| Mentor rating reply | Old FRD gap | One private participant-only Mentor reply | Add reply model/endpoint/authorization/moderation |
| Roadmap customization | Existing roadmap progress only; old scope partial | Student add/hide topics; Mentor suggestions; personal history | Add personal overlay model and endpoints, not mutate published version |
| Simulations | Old core journey may imply simulation first | Optional, never gates Missions | Remove any backend prerequisite; test mission access without runs |
| Public profile | Existing visibility setting exists | Private by default, selected Evidence only, immediate hide | Verify default and per-Evidence visibility in API and caches |
| Career Targets | Current onboarding commit added `targetRoleId`; current model may be single-target | Multiple active targets, max 3, per-target progress/gap/roadmap | Migrate from single target to multi-target model without losing history |
| Evidence across targets | Not represented in old single-target flow | One Evidence can link to multiple targets, no duplicate file | Add explicit relationship model and independent target evaluations |
| Mission attempts | Existing resubmit route/state exists | Admin-configured per-Mission attempt limit; unlimited supported | Add per-Mission policy and concurrency-safe enforcement |
| Mission deadline | Not represented in inspected OpenAPI mission fields | Optional deadline per Mission | Add timezone-safe deadline semantics and started-at-deadline policy |
| Evidence versions | Resubmit route exists | Each resubmission creates immutable version with prior Reviews preserved | Verify current resubmit semantics; implement explicit version snapshots if absent |
| Evidence delete | Append-only Evidence model | Archive/withdraw only after review; preserve history | Add lifecycle state without deleting review history |
| Reports | Existing report queue exists; old targets limited | Profiles, Evidence, Mentor replies, published CMS content | Extend target types and moderation actions |
| Content pinning | Catalog published versions exist; mission attempt pinning not proven | Pin Mission/Rubric version at attempt start | Add immutable version references to attempt/submission/review |
| CMS publishing | Old workflow may include submit-review/two-person flag concepts | One authorized Admin may publish | Remove unnecessary second-Admin requirement for these content types; retain audit |
| Mentoring reschedule | Not present in inspected API contract | Either party requests; other accepts/rejects; original remains confirmed | Add reschedule request lifecycle with slot revalidation and history |
| Cancellation | Old docs mention 24h cutoff | Cancel any time; flag <24h as late; no automatic penalty | Remove blocking 24h cancellation rule; persist late flag |
| Booking confirmation | Existing instant booking | Instant confirmation | Already aligned; verify DB exclusion/locking under concurrency |
| Mentor booking cap | Existing availability/capacity logic | No global booking count cap | Ensure weekly availability/capacity is not incorrectly interpreted as a total active-booking cap |
| Session duration | Existing API accepts `minutes` | System-defined fixed list | Restrict server-side to approved configured values |
| Session rating | Existing service accepts feedback from either participant when booking state is completed | Student-only, once, after final completion, immutable | Restrict author to student and require finalized completion |
| No-show | Existing service allows Mentor-only no-show | Either present participant may report other party; 24h reporting window | Replace/extend endpoint semantics and introduce reviewable report state |
| Session completion | Existing service immediately transitions Mentor-confirmed booking to completed | Either party confirms; 24h objection; auto-finalize; admin dispute resolution | Add completion proposal/confirmation/objection/finalization states |
| Unique email | Email auth exists | One account per normalized verified email; new-address verification; no merge | Verify DB constraint and normalization; add tests |
| Profile edits | Profile/onboarding exists | Allow ordinary profile edits; protect system fields | Audit editable fields and validation against decision |
| Reviewer reassignment | Existing assignment sweep handles queue/expiry | Admin manual reassignment with reason/history | Add explicit Admin operation and immutable assignment history |
| Conflict of interest | Existing reviewer assignment conflict rules are noted in Progress | Block self/Mentor relationship; audited Admin override | Verify conflict definition, add override endpoint/permission/tests |
| Multiple reviewers | Existing peer-review fallback exists | One Reviewer default; Admin may request independent second review; blind until submit | Ensure no first-review leakage; preserve separate evaluations |
| Review disagreement | Existing Mentor escalation/peer agreement exists | Admin final decision, reason, audit deviation | Add explicit adjudication state and final decision record |
| Evidence appeal | Existing old plan marks appeals P1/no appeal | No formal appeal in MVP | Keep out of scope; do not create appeal workflow |
| Mission content updates | Catalog versions exist | Attempts remain pinned to starting version | Add Mission/Rubric version pinning and tests |
| Mentor approval | Mentor application/approval exists | Manual Admin approve/reject with reason | Mostly aligned; verify reason and audit fields |
| No-show deadline | Not explicit | 24h after scheduled session | Add expiry rule/job or server-side time-window check |

## 4. Current implementation status

### 4.1 Existing capabilities to preserve

The current progress record marks M0–M13 complete, including:
- Platform core: outbox, River jobs, idempotency middleware, auth core, rate limiter, feature flags, media, audit, cleanup, cache.
- Identity: auth, refresh/logout, profiles, mentor application/approval, WebSocket tickets.
- Catalog: published reads, roadmap/rubric CMS and versioning.
- Learning: roadmap progress, notes, advisor, streak/activity, skill state/gap report, dashboard.
- Simulations: runs, branching scripts, reflection, Career Fit report.
- Missions: enrollment, teams, uploads, submissions, resubmit, process log.
- Verification: reviewer capacity, assignment, review, peer review.
- Evidence: append-only ledger, confidence, public profile visibility.
- Mentoring: availability, instant bookings, cancel/complete/no-show, meeting links, notes, action items, feedback.
- Rooms/WebSocket: room lifecycle, messages, sessions, moderation hooks.
- Notifications/sync: inbox, sync feed, delivery channels, preferences/devices.
- Search and Admin: search module, reports, flags, analytics.

These are not accepted as release-complete merely because the progress checklist says done. Preserve their architecture and verify them through focused tests.

### 4.2 Verified or strongly evidenced current behavior

| Capability | Current evidence | Assessment |
|---|---|---|
| Brevo HTTPS mailer | `cmd/api/main.go` and `cmd/worker/main.go` select Brevo when `NEX_BREVO_API_KEY` and sender are set; recent commits `48899b2`, `ce468f7` | Implemented in code; production config still allows SMTP and must be tightened to approved Brevo requirement |
| JWT multi-key verification | API reads `NEX_AUTH_ACTIVE_KID`, `NEX_AUTH_PUBLIC_KEYS_FILE`, and calls `auth.ValidateKeyRing`; JWKS is built from public key map | Implemented in code; rotation runbook and overlap tests/production rehearsal still required |
| `user.purge` module subscribers | Worker subscribes catalog, learning, sim, mission, verify, evidence, mentoring, rooms, notify, search, admin; registry checks required events | Implemented for listed DB modules; object storage and retention matrix remain open |
| `Registry.Missing()` | Called in worker startup for a required event list | Implemented; ensure the list is complete and event schemas are validated |
| `action_item.created` | Mentoring `CreateActionItem` appends the event in the same DB transaction; Worker requires its consumer | Implemented; do not repeat old audit claim that no producer exists |
| Redis limiter in API | `newLimiter` rejects a nil Redis client in deployed environments, but Redis client ping failure only logs a warning and Guarded limiter can fall back | Partial; Redis is not a strict production dependency and outage may degrade silently |
| Production config | PostgreSQL is required by env parser; JWT key and Google client ID required; Brevo OR SMTP required; Redis has localhost default; ClamAV required only when S3 configured | Partial; does not match D-15 |
| Idempotency | Middleware validates UUID key, fingerprints method/route/user/body, detects reuse/in-progress, replays stored response | Partial; final response is stored after handler returns, outside the business transaction |
| Booking instant confirmation | Current service/domain and MVP scope support instant booking; database overlap protection described in docs | Implemented; retain and re-test concurrency |
| Booking completion | `CompleteBooking` checks Mentor identity and immediately transitions to completed | Conflicts with D-26 |
| Booking no-show | `NoShowBooking` checks Mentor identity and directly changes booking state | Conflicts with D-25 |
| Action Item completion | Participant can update Action Item state; no `action_item.completed` event was found in the worker required-event list | Partial; add event end-to-end and confirm who is allowed to mark completion |
| Reschedule | No reschedule route was found in inspected OpenAPI booking section | Missing in inspected contract |
| Mentor rating reply | No reply route/model was found in inspected feedback contract | Missing in inspected contract |
| Weekly Digest | `docs/BE/06-events-and-jobs.md` lists it as P1/not MVP; current worker schedule excerpt does not register it | Missing / scope conflict |
| Search SQLC | Historical audit says raw pgx; latest code search index and search adapter exist, but current SQLC integration was not revalidated in this pass | Not verified; keep as targeted engineering audit item, not assumed blocker |
| Reports | `POST /v1/reports`, Admin report queue and resolution exist | Partial; approved target types and hide/restore actions need expansion |
| CMS | Roadmap/Rubric CMS operations exist; older MVP scope seeds Missions/Simulations | Partial against D-14 |
| Account export | API constructs an export job client, but historical traceability says identity-owned JSON only; cross-module export/integrity/24h expiry must be verified | Partial / not verified |
| Media purge | `user.purge` subscribers do not include a media/object-storage consumer in the inspected worker list | Missing for S3 object deletion |
| Admin bootstrap/role assignment | Old remaining plan specifies CLI bootstrap and role API; no dedicated `cmd/admin` was found in the reviewed paths, and role endpoint is not listed in inspected OpenAPI | Missing / revalidate exact current path before coding |
| Public metrics | Old audit found `/metrics` on public router; current Ops listener exists in docs, but exact router exposure must be revalidated | Not verified; security gate |
| BFF refresh on server navigation | Prior plan identified refresh-on-API-only issue; latest auth/onboarding merge may have changed the BFF. Reproduce before acting | Not verified |

### 4.3 Historical documents that must not be copied blindly

- `docs/release/MVP-PHASE-0-BACKEND-AUDIT.md` records commit `f55b8f9` and findings that are partly superseded by later commits.
- `docs/BE/PROGRESS.md` has a historical production-readiness summary that still describes SMTP as the configured provider and predates Brevo HTTPS integration.
- `docs/BE/path-to-production.md` was reviewed at `4704167` and already notes that some Phase-0 findings became stale, but it still contains older assumptions.
- `docs/BE/implementation-plan-remaining.md` contains unresolved decision rows that have since been answered by the product owner. Replace those rows with links to the approved decision register; do not ask the same questions again.
- `docs/product/MVP-SCOPE.md` has an older CMS boundary and says SMTP; update it to the decisions in D-09, D-14, D-15 and other approved decisions.
- `backend/docs/OPEN-QUESTIONS.md` still contains old operational/API contract questions. Reconcile them against the latest OpenAPI and code; retain only genuinely open technical questions.

## 5. Priority model

- **P0 — release blocker:** data loss/privacy/security risk, core journey cannot work, or required provider is not enforced.
- **P1 — approved MVP completeness:** approved business behavior is missing or incomplete.
- **P2 — operational hardening:** important for production operation; may be explicitly deferred only with owner and deadline.
- **Deferred / out of scope:** explicitly not part of MVP. Do not implement without a new product decision.

## 6. Execution plan

### Phase 0 — Source-of-truth reconciliation (P0, documentation first)

**Goal:** make the repository docs agree before adding code.

Tasks:
1. Use the existing `docs/product/NEX-BACKEND-DECISIONS-REGISTER.md` as the decision source. Do not create a second decision file.
2. Update `docs/product/MVP-SCOPE.md`:
   - add Weekly Digest to MVP;
   - expand CMS to Roadmaps, Rubrics, Missions, Simulations;
   - make Brevo HTTPS and Redis required in deployed environments;
   - explicitly define optional S3/VAPID and ClamAV upload gating;
   - record no Evidence appeal in MVP;
   - record optional Simulation gating;
   - add all approved Mentoring, Career Target, Mission, Review, Reports, privacy rules.
3. Update `docs/release/MVP-REQUIREMENTS-TRACEABILITY.md` with decision IDs, backend API/code, migrations, jobs, and tests.
4. Replace answered questions in `docs/BE/implementation-plan-remaining.md` with approved decisions. Preserve genuinely open operational details as open configuration, not product blockers.
5. Update `backend/docs/OPEN-QUESTIONS.md`:
   - keep `sync_expired` contract resolution only if still relevant;
   - explicitly retain idempotency transaction atomicity as a technical blocker;
   - remove stale SMTP assumptions;
   - document any remaining unknown API behavior.
6. Update `docs/BE/06-events-and-jobs.md` and `04-api-contract.md` after event/workflow design is finalized.
7. Add a source precedence note: approved decision register > MVP scope > FRD (except explicitly deferred requirements) > system design/API contract > current code/tests > dated audit reports.

Acceptance:
- No approved product decision is still phrased as an unanswered question.
- No old MVP table contradicts the approved scope.
- Every D-01…D-47 has at least one traceability row or an explicit “no implementation required” row (for example D-37 no appeal).

### Phase 1 — Production dependency enforcement and provider correctness (P0)

**Goal:** make deployed API/worker behavior match D-15.

Tasks:
1. Make `NEX_REDIS_URL` required for staging/production; remove localhost default for deployed config.
2. Add startup connection checks and fail fast for Redis in API and Worker. Do not merely log a warning and continue with in-memory fallback in deployed environments.
3. Ensure `/readyz` reflects Redis dependency for services that require it; keep liveness independent.
4. Require `NEX_BREVO_API_KEY` and `NEX_SMTP_FROM` (or rename the sender setting if the implementation is generalized) for staging/production. Brevo HTTPS is the selected provider. SMTP may remain local/dev or a deliberately supported fallback only if it does not weaken the production contract.
5. Confirm Brevo is used by identity verification/password reset and worker notifications, with correct locale, sender, retries, timeout, error mapping, and no secret/token logging.
6. Keep `NEX_AUTH_PRIVATE_KEY_PEM` or `NEX_AUTH_PRIVATE_KEY_FILE` required in deployed environments; retain multi-key public verification via `NEX_AUTH_PUBLIC_KEYS_FILE` and `NEX_AUTH_ACTIVE_KID`.
7. Keep S3 optional. If absent, upload routes return an explicit disabled/unavailable result, not a misleading successful flow.
8. If S3 is configured, require ClamAV and fail upload processing closed if the scanner is unavailable or returns an error. No file becomes `available` before a successful scan.
9. Keep VAPID optional; when absent, Web Push is explicitly disabled and in-app/email behavior remains correct.
10. Add a deployment config matrix and startup tests for missing/unreachable required services.

Acceptance:
- API and Worker refuse to start in staging/production without reachable PostgreSQL, Redis, valid JWT key config, and Brevo config.
- Redis outage cannot silently downgrade production security controls.
- S3 absent disables uploads; S3 present without ClamAV is rejected at startup.
- VAPID absence only disables Web Push.

### Phase 2 — Account lifecycle, Admin governance, privacy (P0)

**Goal:** ensure roles and privacy lifecycle are safe before real users.

Tasks:
1. Implement guarded `cmd/admin bootstrap`:
   - target email must resolve to a registered, verified account;
   - refuse if an active Admin already exists;
   - make the command idempotent only in a safe, explicitly defined way;
   - audit bootstrap;
   - never expose a public bootstrap endpoint.
2. Implement Admin role-management API for Admin/Reviewer grants/revocations:
   - Admin authorization;
   - mandatory reason;
   - prevent self-escalation;
   - protect last active Admin;
   - revoke affected sessions/refresh tokens or force role refresh;
   - append-only audit event/record.
3. Implement account suspension/reactivation:
   - reason mandatory;
   - revoke sessions/tokens immediately;
   - block login/refresh and authenticated access;
   - preserve account data;
   - audited reactivation.
4. Build a data-retention matrix for deletion:
   - identity/contact/auth credentials;
   - profile and public handles;
   - submissions and private files;
   - Evidence and Review records;
   - Mentor/session records;
   - messages/rooms;
   - notifications/devices;
   - reports and audit records;
   - achievements and derived projections.
5. Modify each `user.purge` consumer to delete or irreversibly anonymize according to that matrix. Do not indiscriminately erase retained Reviews/achievements; do not preserve linkable PII.
6. Add a media/object-storage purge consumer that deletes all objects owned by the user, including uploads, thumbnails, snapshots, derivatives, and incomplete multipart uploads. Make it idempotent/retriable and safe if the object is already missing.
7. Ensure storage purge failure is observable and retried; do not mark the entire purge complete while private files remain.
8. Complete account deletion:
   - immediate deactivation;
   - restore only within 30 days;
   - final purge after grace;
   - no restore after final purge;
   - no stale session/token remains.
9. Complete data export:
   - export relevant cross-module categories;
   - generate ZIP JSON/CSV + permitted files;
   - re-authenticate before download;
   - temporary 24-hour download URL;
   - integrity/completeness manifest/checksum;
   - audit request/download;
   - rate limit;
   - automatic expiry/deletion.
10. Protect audit log append-only semantics, avoid sensitive metadata, and define retention as an operational policy before launch.

Acceptance:
- Bootstrap and role changes are integration-tested.
- Suspended users cannot use old sessions or refresh tokens.
- Restore works only during the grace period.
- Final purge removes all required files and data, while only approved anonymized records remain.
- Export can be downloaded only by the owner after re-verification and expires/deletes after 24 hours.

### Phase 3 — Idempotency and event correctness (P0)

**Goal:** eliminate duplicate effects under retries, crashes, and concurrent requests.

Tasks:
1. Preserve existing idempotency middleware behavior for key validation, fingerprint mismatch, in-progress requests, and response replay.
2. Design a transaction-aware idempotency port usable by app use cases:
   - reserve/check key within the business transaction;
   - write business effect and outbox event;
   - persist completed response/result in the same transaction;
   - commit once.
3. Migrate critical flows first:
   - booking create/reschedule/cancel;
   - Mission submission/resubmission;
   - upload completion/processing transitions;
   - Action Item completion;
   - account deletion/export request;
   - Admin role changes;
   - event consumer effects/jobs.
4. Ensure key uniqueness is scoped by actor + route/operation; request hash includes normalized relevant payload.
5. Same key/same request returns original response; same key/different payload conflicts.
6. Define and document retention/cleanup. Existing 48-hour API contract is a candidate, not an immutable product decision.
7. Add crash-window tests (effect before response persistence), same-key concurrency tests, payload mismatch tests, retry tests.
8. Add `action_item.completed` schema and producer in the Action Item state transition transaction.
9. Add only the required consumers for `action_item.completed`; each must use processed-event idempotency in the same transaction as its side effect.
10. Confirm `Registry.Missing()` checks every event that must have a consumer. Do not add a consumer for events intentionally emitted only for external/audit purposes.
11. Add/verify schema validation at event append/consumer boundary for registered schemas.
12. Remove any boot-time event production that can duplicate content events; `mission.published` should be emitted by the publication transaction, not by a startup sweep.
13. Add integration tests for outbox producer→consumer and duplicate delivery.

Acceptance:
- No critical business effect can commit without its idempotency result being committed.
- Replaying the same event/request has no duplicate effect.
- The worker fails fast if a required consumer is missing.
- Event schema/producer/consumer contracts agree.

### Phase 4 — Mentoring booking and session lifecycle (P0/P1)

**Goal:** implement D-19…D-26 and D-38 without breaking instant booking.

Tasks:
1. Keep instant booking and existing database overlap/exclusion constraint.
2. Verify Mentor availability and fixed duration validation on the server.
3. Rescheduling:
   - request by either participant;
   - pending/accepted/rejected/expired states;
   - original booking remains confirmed until accepted;
   - acceptance atomically re-checks slot availability and moves booking;
   - reject stale/concurrent requests safely;
   - preserve immutable history;
   - notify both participants;
   - idempotent endpoints.
4. Cancellation:
   - allow any authorized participant to cancel at any time;
   - compute `late_cancellation` when less than 24 hours before start;
   - no automatic penalties;
   - persist actor, timestamp, late flag, and reason if supplied.
5. Completion:
   - either participant can confirm completion;
   - store who confirmed and when;
   - open 24-hour objection window;
   - automatically finalize if no objection;
   - if objected, create an Admin resolution case;
   - ratings remain unavailable until final completion.
6. No-show:
   - either participant may report the other after the scheduled session;
   - enforce 24-hour reporting deadline;
   - do not equate a report with an automatic punitive action;
   - Admin handles repeated/contested cases;
   - no completed-session rating for no-show.
7. Session feedback:
   - only the student can create;
   - only after final completion;
   - unique constraint per booking;
   - 1–5 stars, optional comment;
   - immutable in MVP.
8. Mentor reply:
   - at most one reply per rating;
   - visible only to booking participants;
   - never on public profile;
   - moderation/report integration.
9. Action Items:
   - clarify and enforce who may mark complete based on current product semantics;
   - publish `action_item.completed` exactly once.
10. Keep no global Mentor booking cap; rely on availability/overlap and abuse rate limits.
11. Add notifications and audit entries for every lifecycle transition.

Acceptance:
- Concurrency test proves no double booking during booking and reschedule acceptance.
- State-machine tests cover all valid/invalid transitions.
- Tests cover 24-hour boundaries and timezone/UTC behavior.
- Ratings are impossible before final completion and impossible for Mentor authors.
- No-show and objection flows are independently tested.

### Phase 5 — Mission attempts, Evidence versions, Review governance (P1)

**Goal:** implement D-32…D-41 and D-39/D-40 while preserving existing verification code.

Tasks:
1. Add per-Mission `maxAttempts` policy; allow unlimited as a configured value.
2. Enforce attempts atomically under concurrency; use a database guard/unique or locked counter so parallel submissions cannot exceed the limit.
3. Add optional `deadlineAt`; no deadline means open. Reject late new submissions server-side.
4. Define behavior for an attempt started before the deadline but submitted after it as a documented open policy; use a conservative default only after reviewing FRD/product intent.
5. Model Mission attempt/version explicitly:
   - Mission content version;
   - Rubric version;
   - start timestamp;
   - Submission version;
   - attempt index;
   - final review result.
6. Pin attempt to the published Mission and Rubric versions at start. Existing attempts never silently migrate to newer content.
7. Resubmission creates a new immutable version; preserve prior file refs, Reviews, rejection reasons, and decisions.
8. Evidence can be associated with up to multiple Career Targets without duplicating the underlying Evidence/file.
9. Store target-specific evaluation/relevance separately. Do not transfer a result automatically between targets.
10. Add archive/withdraw lifecycle for already-reviewed Evidence; preserve immutable review/version history and exclude archived items from active/public projections.
11. Reviewer reassignment:
   - Admin-only;
   - mandatory reason;
   - immutable assignment history;
   - new Reviewer evaluates independently;
   - prior evaluation is never overwritten.
12. Conflict of interest:
   - prevent self-review;
   - prevent review where Reviewer has a Mentor relationship with the submitter;
   - Admin override only with mandatory reason and audit.
13. Multiple reviews:
   - one Reviewer by default;
   - Admin can request second independent review;
   - second Reviewer cannot read first evaluation before submitting;
   - store both;
   - Admin adjudicates material disagreement and records final reason.
14. No formal student appeal workflow in MVP. A new Submission version is the improvement path.

Acceptance:
- Attempt limits remain correct under concurrent requests.
- Deadline behavior is deterministic at exact boundary.
- A submission can always be evaluated against the exact versions it started with.
- Prior Reviews remain immutable after resubmission/reassignment.
- COI and second-review visibility rules have authorization tests.
- No Evidence appeal routes or tables are introduced for MVP.

### Phase 6 — Career Targets, Roadmaps, and Proof Profile privacy (P1)

**Goal:** implement D-10…D-13 and D-29…D-31.

Tasks:
1. Replace the single-target assumption (`targetRoleId`) with a multi-target model, preserving the current onboarding target as the first active target during migration.
2. Enforce at most three active targets per student; central configuration default = 3.
3. Each target has independent Gap Report, Roadmap, progress, and history.
4. Career Target change/deactivation preserves Evidence/Reviews/achievements and recalculates the affected Gap Report.
5. Evidence can be linked to multiple targets through a relationship table; never duplicate file or core Evidence record.
6. Personal Roadmap overlay:
   - add personal topic;
   - hide a published topic for that user;
   - Mentor suggestion;
   - accept/reject suggestion;
   - personal change history;
   - published roadmap remains immutable.
7. Verify public profile default is private.
8. Add per-Evidence visibility selection and immediate hide behavior.
9. Purge/invalidate CDN and Redis cache on profile/Evidence privacy changes; test no stale public data leaks.
10. Ensure optional Simulations never block Mission endpoints or route guards.

Acceptance:
- Existing single target migrates without data loss.
- Fourth active target is rejected with a stable conflict/validation code.
- Same Evidence ID/file can link to multiple targets and produce distinct target-level assessments.
- Public profile and caches never expose private/hidden Evidence.
- Mission access works for users with zero simulation runs.

### Phase 7 — CMS and moderation expansion (P1)

**Goal:** implement D-14, D-42, D-44, D-45.

Tasks:
1. Extend CMS from Roadmaps/Rubrics to Missions and Simulations.
2. CRUD permissions per content type; Admin only.
3. Draft/Published/Archived state machine.
4. Immutable published versions; publish creates a new version.
5. Validation before publication (required fields, valid references, supported locale strings, rubric consistency, deadline/attempt policy constraints).
6. Single authorized Admin can publish; no second-Admin approval in MVP.
7. Mission/Simulation publishing emits events in the same transaction as the publish action; remove startup duplicate publication.
8. Pin Mission attempts to versions (Phase 5).
9. Expand Reports target types to Public Profile, Evidence, Mentor Reply, Roadmap, Rubric, Mission, Simulation, plus existing supported targets where appropriate.
10. Report workflow with open/reviewing/actioned/dismissed states, reason taxonomy, assignment/decision history, and Admin notes.
11. Add moderation actions: hide/unhide profile, Evidence, reply, or content; preserve original record and audit action.
12. Enforce public/private visibility and do not leak private Evidence to reporters.
13. Apply report rate limits, duplicate/abuse controls.
14. Mentor application approval/rejection remains manual Admin; mandatory reason and audit. Approved Mentor must not gain Reviewer automatically.

Acceptance:
- Every content type has CRUD, validation, draft/publish/archive, immutable version history.
- Reports can target every approved resource type.
- Hide/unhide immediately affects public APIs and cache.
- Single Admin can publish and all actions are audited.

### Phase 8 — Weekly Digest, notification events, and channel preferences (P1)

**Goal:** implement D-09 and complete event-driven notifications.

Tasks:
1. Add weekly digest job and idempotent per-user/per-week delivery key.
2. Aggregate only useful activity/progress; do not include private data or data the recipient cannot access.
3. Add Arabic/English email templates delivered through Brevo HTTPS.
4. Add per-user subscription preference and unsubscribe handling.
5. Define operational schedule defaults centrally (weekday/time/timezone/default opt-in) and document them; these do not need another product clarification round.
6. Add retry/backoff and provider failure handling.
7. Ensure action-item completion notification uses `action_item.completed` and only required consumers.
8. Test duplicate schedule invocation, retry after provider failure, locale, unsubscribe, and weekly boundary.
9. Keep in-app notifications functional when Web Push is disabled.
10. VAPID remains optional per D-15.

Acceptance:
- Same user receives no duplicate digest for one reporting week.
- Unsubscribe is respected by every scheduled run.
- Digest uses correct locale and Brevo delivery.
- A provider retry does not duplicate the business event or create duplicate inbox rows.

### Phase 9 — Security, abuse protection, audit, and operational reliability (P0/P1)

Tasks:
1. Wire per-action rate limits for auth, public reads, authenticated reads, writes, uploads, booking, submission, review, search, reports, and WebSocket messages.
2. Use Redis-backed shared limits in deployed environments; fail closed for security-sensitive classes.
3. Forward trusted client IP through BFF/proxy and configure explicit trusted proxy ranges; never trust `*`.
4. Verify `/metrics` and pprof are only on private Ops listener; public routes return 404.
5. Verify BFF session refresh works on direct server navigation after access token expiry; reproduce before changing code.
6. Complete JWT rotation runbook and overlap test: publish old+new public keys, switch active KID, wait maximum token TTL/leeway, remove old key only after safe overlap.
7. Append-only audit log:
   - all required actions;
   - reason/actor/target;
   - no secrets or excess PII;
   - immutable API behavior;
   - retention/archival policy.
8. Add admin governance invariants (no self-escalation, last Admin protection, COI override audit).
9. Add tests for SSRF-safe meeting links, upload scanning fail-closed, public-profile cache invalidation, role/session revocation, and rate limits across replicas.
10. Review security headers, CORS, secret rotation, dependency vulnerabilities, and data exposure.
11. Keep error codes aligned to OpenAPI; resolve `sync_expired` response documentation and remove stale `cursor_expired` prompt references.

Acceptance:
- No public metrics/debug endpoint.
- Shared limits work across API replicas.
- JWT rotation does not force unnecessary logout.
- Audit records cannot be changed through application endpoints.
- No malware-scanned file is made available before scanner success.
- No private data appears in public API/cache or logs.

### Phase 10 — Test strategy, release proof, and deployment (P0)

**Goal:** prove the product works as a deployed service, not just that packages compile.

Tasks:
1. Run `make check` on clean checkout.
2. Run unit tests with race detection.
3. Run all integration-tagged tests with real Postgres and Redis/Testcontainers.
4. Add missing integration coverage for:
   - admin bootstrap/role governance;
   - deletion/purge including S3 objects and retained anonymized records;
   - cross-module export and expiry;
   - idempotency crash window and concurrent retry;
   - action_item.completed producer/consumer;
   - booking/reschedule/completion objection/no-show/rating/reply;
   - Mission attempt/deadline/version pinning;
   - multi-target Evidence;
   - CMS publish/versioning and moderation.
5. Add E2E J1–J9 or an equivalent minimum set covering:
   - register/verify/login;
   - onboarding and multiple targets;
   - simulation optionality and gap report;
   - mission enrollment/attempt/submission;
   - upload/scan;
   - reviewer assignment/review/evidence;
   - public profile opt-in and selective visibility;
   - mentor application/approval/instant booking/session finalization;
   - reports/moderation/export/deletion.
6. Run OpenAPI lint and codegen drift checks.
7. Run SQLC generation/drift checks and migration fresh-install/upgrade checks.
8. Run load tests for auth, mission submission, upload, review, search, booking concurrency, rooms and notification fanout.
9. Complete backup/restore drill with documented RPO/RTO.
10. Complete observability dashboards/alerts and controlled game day.
11. Verify Railway staging configuration for API, WS, Worker, PostgreSQL, Redis, Brevo, optional S3+mandatory ClamAV, optional VAPID, and frontend BFF.
12. Run production smoke tests and rollback rehearsal.
13. Record exact commit SHA and CI/test evidence in release docs.

Acceptance:
- All required unit/integration/E2E checks pass.
- Fresh deploy and migration works.
- `/readyz` verifies required dependencies.
- Backup can be restored.
- Real Arabic-first user journey works.
- Release owner signs off.

## 7. Suggested delivery order (PR sequence)

Do not make one giant PR. Keep each PR narrowly scoped and update progress/traceability in the same PR.

1. `docs: reconcile approved backend decisions and MVP scope` (Phase 0).
2. `fix(config): require production Redis and Brevo` (Phase 1).
3. `feat(admin): bootstrap first admin and manage roles safely` (Phase 2).
4. `fix(privacy): complete purge retention and object storage deletion` (Phase 2).
5. `feat(export): complete cross-module verified ZIP export` (Phase 2).
6. `fix(idempotency): commit keys with critical business effects` (Phase 3).
7. `feat(events): add action_item.completed end-to-end` (Phase 3).
8. `feat(mentoring): add mutual rescheduling and late cancellation semantics` (Phase 4).
9. `feat(mentoring): add completion objection, no-show reporting and student-only rating` (Phase 4).
10. `feat(mentoring): add private mentor rating reply` (Phase 4).
11. `feat(missions): add attempt limits, deadlines and immutable version pinning` (Phase 5).
12. `feat(verification): add reviewer reassignment, COI override and second review adjudication` (Phase 5).
13. `feat(evidence): add multi-target linking and archive/withdraw` (Phase 5/6).
14. `feat(career): support up to three active career targets` (Phase 6).
15. `feat(roadmaps): add personal topics and mentor suggestions` (Phase 6).
16. `feat(cms): add mission and simulation lifecycle management` (Phase 7).
17. `feat(moderation): extend reports and content hide/unhide` (Phase 7).
18. `feat(notifications): add weekly digest through Brevo` (Phase 8).
19. `hardening: complete rate limits, audit, metrics, JWT and security gates` (Phase 9).
20. `test(release): prove full backend journey and staging readiness` (Phase 10).

The order can be adjusted only for dependency reasons. Do not start feature work that depends on a missing domain model before the model/API decisions are documented.

## 8. Open operational defaults — no new product questionnaire

Resolve these as engineering configuration proposals, document them, and avoid blocking unrelated tasks:
- Weekly Digest schedule/default subscription.
- Audit retention duration.
- Exact session duration list.
- Exact content disagreement threshold.
- Mission started-before-deadline behavior.
- Data export file/type/size limits.
- Report reason taxonomy and moderation action matrix.
- Storage deletion retry/alert thresholds.
- Last-Admin emergency recovery runbook.

Where a default changes user-facing policy materially, document it as a proposed default in the PR and request approval only if genuinely necessary.

## 9. Explicitly deferred / out of scope for this backend MVP

Unless the product owner changes scope:
- Evidence appeal workflow (D-37).
- Payments and subscriptions.
- Employer/recruiter/opportunity marketplace.
- Company Reviewer workflow.
- LiveKit/audio/video.
- Recurring Study Room schedules/RSVP.
- Automatic penalties for late cancellation or no-show.
- Simulation prerequisite for Missions.
- AI-generated simulations or clinical/career decisions not defined by the FRD.
- Native mobile apps.

## 10. Definition of Done

A task is Done only when:
- API contract and domain rules are updated.
- Migration is reversible/expand-safe where applicable.
- Business invariants are enforced server-side and in DB where possible.
- Authorization and privacy tests exist.
- Unit tests and relevant integration/concurrency tests pass.
- Events are schema-valid, idempotent, and emitted in the business transaction.
- OpenAPI/codegen/SQLC drift checks pass.
- Progress and traceability are updated.
- No duplicate implementation or unnecessary architecture replacement is introduced.

## 11. Current release verdict

**Backend status: substantial implementation, not production-ready.**

Immediate blockers to prioritize:
1. Enforce required production dependencies (Redis + Brevo) and upload scan fail-closed.
2. Complete Admin bootstrap/role governance and suspension.
3. Finish purge + object storage deletion + anonymized retention rules.
4. Close idempotency transaction atomicity for critical operations.
5. Implement approved mentoring completion/reschedule/no-show/rating rules.
6. Expand CMS and reports to approved MVP scope.
7. Add mission attempt/deadline/version and multi-target Evidence policies.
8. Run integration/E2E/restore/load/release proof.

Do not report “production ready” based on module checkboxes alone.
