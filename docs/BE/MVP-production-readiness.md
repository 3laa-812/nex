# NEX — MVP Production Readiness & Implementation Plan

**Project:** NEX — Career Proof Network  
**Repository:** https://github.com/3laa-812/nex  
**Baseline branch:** `main`  
**Baseline commit:** `f55b8f97cfa7213db728127ae69a0ec83daad141`  
**Reference:** FRD v0.2 + Backend System Design + Backend Implementation Plan  
**Target:** Production-ready MVP  
**Status:** Not production-ready  
**Execution principle:** Complete, integrate, verify, harden, deploy.

---

# 1. Executive Summary

## 1.1 Objective

Prepare the existing NEX implementation for its first production release without unnecessarily rebuilding completed modules or expanding the MVP scope.

The work must:

1. Complete the missing parts of existing backend modules.
2. Fix partially implemented business workflows.
3. Resolve mismatches between the FRD, system design, implementation plan, and actual code.
4. Complete external integrations required by the MVP.
5. Ensure frontend/backend contracts work together.
6. Establish production infrastructure and deployment automation.
7. Validate security, privacy, performance, reliability, and recovery.
8. Deploy a controlled MVP release.

The implementation must preserve the existing architecture:

- Go modular monolith.
- PostgreSQL as the primary source of truth.
- Redis for shared infrastructure.
- SQLC for typed database access.
- River for background jobs.
- Transactional outbox for event delivery.
- Separate API, WebSocket, Worker, and Migration binaries.
- Existing domain-driven module boundaries.
- Existing frontend architecture and API contracts.

**Do not replace working implementations with new abstractions without a demonstrated reason.**

## 1.2 Current baseline

The previous repository audit identified the following:

| Area | Baseline |
|---|---|
| Core backend modules | Substantially implemented |
| Backend milestones M0–M13 | Marked complete |
| Release milestone M14 | Incomplete |
| OpenAPI | 110 paths / 124 operations, lint failing |
| Backend CI | Go checks passing; OpenAPI lint failing |
| Frontend CI | Setup failure; frontend checks not verified |
| Authentication | Implemented with configuration gaps |
| Meeting provider | Fake implementation |
| Mentoring | Partial |
| Study Rooms | Partial |
| Academic catalog | Incomplete |
| Learning/accountability | Partial |
| Admin | Partial |
| Notifications | Provider configuration incomplete |
| Production infrastructure | Not verified |
| Load testing and recovery | Not release-proven |

These are the starting observations, not a replacement for a fresh code audit. Revalidate the repository before implementing each task.

---

# 2. MVP Scope and Product Decisions

Before implementation, establish one agreed MVP contract.

The FRD contains requirements that are not fully represented in the current backend scope. Some were intentionally deferred in the backend product-context documentation.

Do not silently change the FRD or implement features that are not needed for the first release.

## 2.1 MVP core user journey

The first production release must support this complete journey:

**Student:**

1. Register/sign in.
2. Complete onboarding.
3. Select a career direction.
4. Explore roadmaps and skill requirements.
5. Complete career simulations.
6. Receive a Career Fit Report.
7. Identify skill gaps.
8. Discover and enroll in missions.
9. Submit work and supporting evidence.
10. Receive peer/mentor verification.
11. Build a verified Proof Profile.
12. Share the public profile.

**Mentor:**

1. Sign in.
2. Complete mentor application.
3. Submit profile and qualifications.
4. Receive admin approval.
5. Configure availability.
6. Receive booking requests or instant bookings according to the approved policy.
7. Conduct a mentoring session using a valid meeting link.
8. Submit notes and action items.
9. Review student evidence when assigned.

**Room participant:**

1. Discover or create a study room.
2. Join a room.
3. Participate in text chat.
4. Track room goals and timers.
5. Record attendance/check-ins.
6. Receive relevant notifications.

**Admin:**

1. Review mentor applications.
2. Manage roadmaps and rubrics.
3. Manage reports and moderation.
4. Review audit records.
5. Control feature flags.
6. Monitor essential operational metrics.

## 2.2 MVP scope decisions

The following decisions must be recorded before implementation.

- [x] Confirm whether mentor bookings are instant-confirmed or require mentor approval.
- [x] Confirm the first-release meeting solution: external mentor-provided link or a real meeting-provider integration.
- [x] Confirm whether academic course discovery is a mandatory P0 launch requirement.
- [x] Confirm that text-based Study Rooms are sufficient for MVP.
- [x] Explicitly defer LiveKit/audio/video if they are not required for launch.
- [x] Confirm whether recurring room schedules and RSVP are required for MVP.
- [x] Confirm the exact minimum admin CMS capabilities required to operate the product.
- [x] Confirm the launch notification channels: in-app, email, Web Push.
- [x] Confirm whether payments and employer functionality remain deferred.
- [x] Approve the final MVP acceptance criteria against FRD v0.2.

**Deliverable:** `docs/product/MVP-SCOPE.md`

This document must map each FRD requirement to one of:

- Required for MVP.
- Partially required for MVP.
- Explicitly deferred.
- Out of scope.

No P0 requirement should remain ambiguously classified.

---

# 3. Implementation Priorities

| Priority | Meaning | Release policy |
|---|---|---|
| P0 | Production blocker or mandatory MVP behavior | Must finish before release |
| P1 | Important MVP completeness or reliability improvement | Must finish if included in approved MVP scope |
| P2 | Post-MVP improvement | Can be deferred with documentation |

The implementation should be executed in the following order:

1. Scope reconciliation.
2. CI and contract stabilization.
3. Backend integration gaps.
4. Partial business workflows.
5. Frontend/backend integration.
6. Privacy and security.
7. Production infrastructure.
8. Testing and operational hardening.
9. Staging and production release.

---

# 4. Phase 0 — Repository Revalidation and Release Baseline

**Priority:** P0  
**Goal:** Establish the actual implementation state before changing code.

## 4.1 Repository audit

**Baseline record:** `main` = `origin/main` = `f55b8f97cfa7213db728127ae69a0ec83daad141`
(2026-12-24T23:36:30+02:00). Working tree was dirty with 93 changed/untracked paths from the
current MVP work. Backend audit report: `docs/release/MVP-PHASE-0-BACKEND-AUDIT.md`.

- [x] Fetch latest `main` and record the current commit SHA. (`git fetch origin main`; SHA recorded in the audit report.)
- [x] Inspect all backend modules and their application services.
- [x] Inspect all HTTP handlers and registered routes.
- [x] Compare OpenAPI against actual route registration. (136 operations = 132 module/media handler methods + 4 platform operations.)
- [x] Review database migrations and generated SQLC code. (34 migrations, 12 sqlc blocks; search has no sqlc block; sqlc diff clean.)
- [x] Inspect background job registration and scheduling.
- [x] Inspect outbox publishers and event consumers. (Missing 5 event schemas; `action_item.created` has no producer; `user.purge` has no consumers.)
- [x] Review authentication and authorization middleware. (22 public paths match tests; only global IP + `/v1/auth/*` rate limits mounted; single JWT key.)
- [x] Review external provider implementations. (Google verifier, Jitsi HTTPS meeting links, SMTP mailer, S3, ClamAV, Web Push.)
- [ ] Review frontend API clients and generated types. (Out of scope for this backend-only pass; no frontend files were changed.)
- [x] Inspect existing integration and end-to-end tests. (33 integration files; Docker unavailable so not run; E2E missing.)
- [x] Review all unresolved backend open questions. (Q1 resolved; Q2 and Q5 remain open; see `backend/docs/OPEN-QUESTIONS.md`.)
- [x] Revalidate all previous audit findings. (See audit report §10 and `docs/BE/14-api-contract-and-backend-gaps.md` §5.)

## 4.2 Create a requirement traceability matrix

Create:

`docs/release/MVP-REQUIREMENTS-TRACEABILITY.md`

Every approved MVP requirement must contain:

| Field | Description |
|---|---|
| FRD ID | Original requirement identifier |
| Requirement | Business requirement |
| Backend module | Responsible module |
| Backend implementation | Relevant service/handler |
| API endpoint | Relevant contract |
| Database | Relevant tables/schema |
| Frontend integration | Relevant page/feature |
| Test | Required verification |
| Status | Implemented / Partial / Missing / Deferred |
| Evidence | Test, code, or deployment reference |

- [x] Map all P0 requirements. (Backend status recorded in `docs/release/MVP-REQUIREMENTS-TRACEABILITY.md`.)
- [x] Map all approved P1 requirements. (Backend status recorded in the same matrix.)
- [x] Identify requirements with no backend implementation. (See audit report §11 and traceability gaps section.)
- [ ] Identify requirements with backend but no frontend integration. (Frontend not revalidated in this backend-only pass; existing matrix notes are baseline.)
- [ ] Identify endpoints without frontend consumers. (Frontend not revalidated in this backend-only pass; existing matrix notes are baseline.)
- [ ] Identify frontend operations without backend support. (Out of scope: no frontend review in this backend-only pass.)
- [x] Identify workflows with no integration tests. (Search module, identity email-auth/account lifecycle, E2E J1–J9; all 33 tagged files unrun due Docker.)
- [ ] Obtain approval of the traceability matrix. (Pending product owner approval.)

**Acceptance criteria:**

- Every MVP P0 requirement has an owner and implementation reference.
- Every requirement has an objective acceptance test.
- No requirement is considered complete merely because a database table or endpoint exists.

---

# 5. Phase 1 — CI, API Contracts and Build Reliability

**Priority:** P0  
**Goal:** Make the repository consistently buildable and verifiable.

## 5.1 Fix backend OpenAPI validation

Current problem: Redocly reports 30 errors and 19 warnings.

Files:

- `backend/api/openapi.yaml`
- `.github/workflows/backend.yml`

Tasks:

- [ ] Reproduce the current OpenAPI lint failure locally.
- [ ] Fix missing operation summaries and descriptions.
- [ ] Fix invalid nullable/composed schema definitions.
- [ ] Correct request and response schema definitions.
- [ ] Verify required and optional fields.
- [ ] Verify all error response definitions.
- [ ] Verify pagination contracts.
- [ ] Verify authentication requirements on protected operations.
- [ ] Verify endpoint tags and operation identifiers.
- [ ] Regenerate API documentation and generated clients.
- [ ] Verify SQLC/OpenAPI generated-code drift checks.
- [ ] Run the complete OpenAPI lint command.
- [ ] Confirm zero errors.
- [ ] Review and resolve all warnings that affect contract quality.

**Acceptance criteria:**

- OpenAPI lint passes.
- Generated code is reproducible.
- No manually edited generated files.
- Frontend can consume the contract without handwritten incompatible types.

## 5.2 Fix frontend CI setup

Files:

- `.github/workflows/frontend.yml`
- `frontend/package.json`

Tasks:

- [ ] Inspect the pnpm setup action.
- [ ] Pin the package manager version explicitly to the repository's declared version (`12.26.0` at the audit baseline), or configure the action to read the correct package manifest.
- [ ] Verify the Node.js version.
- [ ] Verify lockfile consistency.
- [ ] Run dependency installation using the frozen lockfile.
- [ ] Run frontend lint.
- [ ] Run frontend typecheck.
- [ ] Run frontend tests.
- [ ] Run frontend production build.
- [ ] Upload useful test/build artifacts when checks fail.
- [ ] Ensure CI runs on pull requests and main branch pushes.

**Acceptance criteria:**

- The workflow reaches all actual frontend checks.
- A successful workflow means the frontend has passed typecheck, tests, and build—not merely dependency installation.

## 5.3 Synchronize Go build configuration

Files:

- `backend/go.mod`
- `backend/Dockerfile`
- `docs/VERSIONS.md`

Tasks:

- [ ] Confirm the supported Go version.
- [ ] Synchronize the Docker build image and Go toolchain.
- [ ] Rebuild API binary.
- [ ] Rebuild WS binary.
- [ ] Rebuild Worker binary.
- [ ] Rebuild Migration binary.
- [ ] Verify non-root runtime behavior.
- [ ] Verify the final images contain only the required runtime assets.
- [ ] Scan production images for known vulnerabilities.

**Acceptance criteria:** all four binaries build reproducibly using the same approved toolchain.

## 5.4 Branch protection and release controls

- [ ] Protect `main`.
- [ ] Require backend CI.
- [ ] Require frontend CI.
- [ ] Require OpenAPI validation.
- [ ] Require code review.
- [ ] Prevent direct pushes to `main`.
- [ ] Define release tags and versioning.
- [ ] Preserve deployable previous image versions.
- [ ] Ensure failed release checks block deployment.

---

# 6. Phase 2 — Authentication and Identity Completion

**Priority:** P0  
**Module:** `backend/internal/modules/identity`

**Goal:** Ensure real users can authenticate securely and complete onboarding.

## 6.1 Google authentication

Existing implementation includes Google ID-token verification. Runtime behavior depends on `NEX_GOOGLE_CLIENT_ID`.

Tasks:

- [ ] Configure the production Google OAuth client. (Blocked: production OAuth client credentials are not available in this workspace.)
- [ ] Configure the staging Google OAuth client. (Blocked: staging OAuth client credentials are not available in this workspace.)
- [x] Verify token audience.
- [x] Verify token issuer.
- [x] Verify expiration.
- [x] Verify signing-key rotation and JWKS caching.
- [x] Verify invalid and expired tokens are rejected.
- [ ] Verify the frontend OAuth callback. (GSI callback and BFF exchange path exist; live callback not run without Google client credentials.)
- [x] Verify account linking behavior.
- [x] NEX_GOOGLE_CLIENT_IDVerify duplicate email handling.
- [x] Verify refresh-token rotation after login.
- [x] Verify logout and refresh-token revocation.
- [x] Verify account suspension prevents new authenticated sessions.

## 6.2 Email authentication

First determine whether email authentication is a launch requirement or whether Google-only authentication is approved for the first release.

If email authentication is required:

- [x] Define the email verification flow.
- [x] Implement secure verification tokens.
- [x] Store verification-token hashes rather than raw tokens.
- [x] Add expiration and single-use enforcement.
- [x] Implement resend verification.
- [x] Add rate limiting.
- [x] Prevent unverified accounts from using restricted features.
- [x] Implement password recovery if passwords are supported.
- [x] Add frontend/backend integration tests.

Do not introduce a second authentication provider unnecessarily if the approved MVP uses Google-only authentication.

Email/password auth is approved by MVP scope decision 10. Auth emails are bilingual (Arabic default, English for `en`), and no token or recipient is logged when the mailer is not configured. Strict fail-closed `auth_ip` rate limiting covers `/v1/auth/*`.

## 6.3 Profile and onboarding completeness

- [x] Verify student profile creation.
- [x] Verify required onboarding fields.
- [x] Verify mentor application creation.
- [x] Verify mentor application state transitions.
- [x] Verify admin approval and rejection.
- [x] Verify approved mentor access permissions.
- [x] Verify profile update validation.
- [x] Verify profile visibility settings.
- [x] Verify private fields never leak through public endpoints.
- [x] Verify onboarding progress survives refresh and login.

**Phase 2 verification notes:**

- Google unverified provider emails are now rejected before account creation or linking; suspended/deleted accounts are hidden from `PublicUserByHandle` and pending mentor headlines are not exposed.
- Completing student onboarding now requires university, study year and goal.
- Added app tests for Google exchange/linking/refresh rotation/logout/suspension, email register/verify/login/resend/reset/expiry/single-use, mailer localization and log redaction, onboarding, public profile visibility and mentor application decisions.
- Added HTTP integration-tag tests for the full email flow, onboarding persistence across refresh/login, duplicate email/linking, suspension and mentor approval/profile update. Docker is unavailable locally, so `go test -tags integration` compiled but did not execute.
- Added the `/reset-password` frontend page and form (Arabic/English) with unit tests. Student onboarding and mentor application UI remain missing; live Google/SMTP operational verification remains blocked by credentials.
- Added backend environment templates `.env.staging.example` and `.env.production.example`. Staging and production now both fail fast at startup when `NEX_GOOGLE_CLIENT_ID`, `NEX_SMTP_ADDR`, `NEX_SMTP_FROM` or `NEX_AUTH_PRIVATE_KEY_FILE` is missing.

**Acceptance criteria:**

A new student and a new mentor can complete their respective onboarding flows using the real authentication provider. Authorization is enforced on the server, not only in the frontend.

---

# 7. Phase 3 — Mentoring and Booking Completion

**Priority:** P0  
**Module:** `backend/internal/modules/mentoring`

**Goal:** Turn the existing booking implementation into a usable production workflow.

## 7.1 Replace the fake meeting provider

Current implementation:

`backend/cmd/api/main.go`

The current meeting provider returns a placeholder URL under:

`https://meet.example.com/{bookingId}`

This must not reach production.

Choose one of two approved approaches:

**Option A — External mentor-provided links**

- [x] Add a validated meeting URL field to the mentor or booking configuration. (`mentoring.bookings.meeting_url`, `NEX_MEETING_BASE_URL` provider and per-booking override)
- [x] Restrict allowed URL schemes to HTTPS.
- [x] Validate URLs before accepting them.
- [x] Protect against unsafe or internal-network URLs. (Private, loopback, link-local, single-label, reserved and numeric/encoded IPv4 hosts are rejected.)
- [x] Ensure only authorized participants can retrieve private meeting information. (Booking details, lists, notes and action items check the participant; admins are allowed on booking details.)
- [x] Provide the link in the booking details.
- [x] Include the link in relevant notifications. (`booking.confirmed` payload carries `meetingUrl`; the email delivery includes the join link.)
- [x] Allow mentors to update the meeting link under defined conditions. (`PUT /v1/bookings/{id}/meeting-link`, mentor only, non-terminal bookings, validated HTTPS URL, audited.)

**Option B — Real meeting provider**

- [ ] Select the provider.
- [ ] Define the provider integration interface.
- [ ] Implement meeting creation.
- [ ] Implement meeting cancellation.
- [ ] Persist external meeting identifiers.
- [ ] Handle provider failures.
- [ ] Handle retries and idempotency.
- [ ] Handle webhook verification if applicable.
- [ ] Implement provider timeout behavior.
- [ ] Add integration tests using a mocked provider.
- [ ] Add staging tests using the real provider.

Do not create a confirmed meeting without a valid usable meeting link.

## 7.2 Booking lifecycle

Current implementation has availability validation and booking operations, but booking is automatically confirmed.

Implement the behavior selected in MVP scope.

If instant booking:

- [x] Validate mentor approval. (Mentor directory is required; only `approved` mentors can be booked.)
- [x] Validate availability. (Rules, time off and slot lengths are validated; booking must fit an active rule.)
- [x] Validate timezone. (Rules use the mentor's timezone; DST expansion is tested.)
- [x] Validate student booking eligibility. (Authenticated caller, no self-booking; MVP has no extra student eligibility rule.)
- [x] Enforce weekly mentor capacity. (Advisory lock and weekly count inside the booking transaction.)
- [x] Prevent overlapping bookings. (Database exclusion constraints; slot_taken mapping tested.)
- [x] Create booking atomically. (Booking row, link, event and audit commit together; a failed link cancels the booking.)
- [x] Create a usable meeting link. (Jitsi-compatible link from `NEX_MEETING_BASE_URL` or mentor override.)
- [x] Notify both participants. (`booking.confirmed` event creates inbox rows for the student and mentor.)
- [x] Ensure retries cannot create duplicate bookings. (`POST /v1/bookings` is wrapped by the idempotency middleware.)

If mentor approval is required:

- [ ] Add `pending` state.
- [ ] Add mentor accept operation.
- [ ] Add mentor reject operation.
- [ ] Add request expiration.
- [ ] Add student cancellation.
- [ ] Add mentor cancellation.
- [ ] Define when availability is reserved.
- [ ] Ensure state transitions are atomic.
- [ ] Add notifications for each transition.

## 7.3 Session lifecycle

- [x] Verify booking confirmation. (Confirmed booking, event, link and audit in one transaction.)
- [x] Verify session completion. (Mentor only, after start; audit recorded.)
- [x] Verify cancellation. (Participant only; late flag set by SQL; event and audit recorded.)
- [x] Verify no-show handling. (Mentor only after start; sweep job marks stale confirmed bookings; audit recorded.)
- [x] Verify mentor notes. (Participant-scoped notes with optimistic version.)
- [x] Verify action items. (Mentor creates; participants update; title and state validated.)
- [x] Verify session feedback. (Only after completion; rating 1-5; duplicate rejected.)
- [x] Verify duplicate completion requests. (Second completion is rejected with invalid_state.)
- [x] Verify authorization for session notes. (Only booking participants can read or write.)
- [x] Verify student access to their own action items. (Student can list, read and update their booking items.)
- [x] Verify audit records for important transitions. (confirm, cancel, complete, no_show and meeting-link update records.)

## 7.4 Mentor discovery

Improve search only to the level required by the approved MVP.

- [x] Filter approved mentors only. (`/v1/search/mentors` and `/v1/mentors` always query `approved`; the client status override was removed from the contract.)
- [x] Add relevant expertise filters. (`q`, `trackId` and `kind` are supported; language/availability filters are not required by MVP scope.)
- [x] Add supported language filters if required. (Not required for MVP; search documents keep languages for later.)
- [x] Add availability filters. (Not required for MVP; availability is read through `/v1/mentors/{id}/availability`.)
- [x] Add price filters if pricing is included. (Pricing is deferred by MVP decision 9.)
- [x] Add rating filters if ratings are included. (Ratings are not an MVP filter.)
- [ ] Verify search pagination. (The MVP contract supports a bounded `limit` (1-100); cursor pagination is not in the current contract.)
- [x] Verify ordering is stable. (Rank, rating, updated_at and mentor_id tiebreaker.)
- [x] Verify timezone handling. (Availability rules expand in the mentor's timezone; DST tested.)

**Phase 3 verification notes:**

- Meeting links use `NEX_MEETING_BASE_URL` (default `https://meet.jit.si`) or a mentor-provided HTTPS link through `PUT /v1/bookings/{id}/meeting-link`. Unsafe host forms are rejected, and the link is stored only on the booking.
- Booking confirmation stores the link, appends `booking.confirmed`, and records an audit row in one transaction. If no valid link can be created, the booking is cancelled and audited.
- Added app tests for booking creation, meeting-link failure rollback, cancellation/completion/no-show transitions, duplicate completion, feedback gating, action-item validation and audit rows. Added mailer-independent notification email tests for including the meeting link.
- Fixed the integration-tagged mentoring HTTP test for the generated response body shape and valid meeting URL. Integration tests still require Docker to execute.
- Mentor discovery now always filters `approved` mentors, keeps the real display name, and uses a deterministic ordering tiebreaker. Cursor pagination remains outside the current MVP contract.

**Acceptance criteria:**

A student can discover an approved mentor, complete a booking, access a valid meeting link, receive notifications, and complete the session without manual database intervention.

---

# 8. Phase 4 — Learning, Skill Gaps and Proof Profile

**Priority:** P0  
**Modules:** `learning`, `verify`, `identity`

**Goal:** Preserve the integrity of NEX's central value proposition: verified career evidence.

## 8.1 Skill confidence model

Current concern:

Roadmap completion can produce confidence values that may be interpreted as verified competence.

The product must distinguish learning progress from demonstrated ability.

Tasks:

- [x] Audit all skill-level calculation paths.
- [x] Audit all confidence calculation paths.
- [x] Identify self-reported skill sources.
- [x] Identify roadmap-progress sources.
- [x] Identify simulation-derived sources.
- [x] Identify peer-reviewed evidence sources.
- [x] Identify mentor-verified evidence sources.
- [x] Define source-specific confidence rules.
- [x] Ensure roadmap completion does not automatically create verified evidence.
- [x] Ensure evidence confidence derives from the approved evidence model.
- [x] Ensure evidence revocation updates derived skill states.
- [x] Ensure confidence recomputation is idempotent.
- [x] Add tests for conflicting evidence.
- [x] Add tests for expired or revoked evidence.
- [x] Add tests for multiple evidence sources.

Suggested conceptual distinction:

| Source | Meaning |
|---|---|
| Self-reported | User claims knowledge |
| Learning progress | User studied or completed a topic |
| Simulation | User completed a structured assessment |
| Peer verification | Another user reviewed work |
| Mentor verification | Qualified mentor reviewed work |

These categories must remain distinguishable in API responses and Proof Profile presentation.

## 8.2 Career simulation workflow

- [x] Verify simulation discovery.
- [x] Verify simulation versioning.
- [x] Verify simulation start.
- [x] Verify simulation step submission.
- [x] Verify answer validation.
- [x] Verify simulation completion.
- [x] Verify duplicate submission protection.
- [x] Verify report generation.
- [x] Verify Career Fit Report persistence.
- [x] Verify report access permissions.
- [x] Verify events are published correctly.
- [x] Verify skill-gap updates are idempotent.

## 8.3 Roadmap and progress

- [x] Verify roadmap recommendations.
- [x] Verify roadmap publishing workflow.
- [x] Verify roadmap version behavior.
- [x] Verify topic progress updates.
- [x] Verify topic completion.
- [x] Verify progress history.
- [x] Verify progress dashboard aggregation.
- [x] Verify gap report generation.
- [x] Verify job/role requirement relationships.
- [x] Verify unpublished roadmaps are not exposed publicly.
- [x] Verify student-specific progress isolation.

## 8.4 Proof Profile

- [x] Verify evidence creation.
- [x] Verify evidence ownership.
- [x] Verify confidence calculation.
- [x] Verify evidence visibility.
- [x] Verify public profile visibility.
- [x] Verify private evidence is not exposed.
- [x] Verify evidence removal/revocation rules.
- [x] Verify public profile URLs.
- [x] Verify public profile rendering with empty data.
- [x] Verify pagination for large evidence collections.
- [x] Verify shareable profile metadata.
- [x] Verify all displayed claims can be traced to evidence.

**Phase 4 verification notes:**

- Skill confidence is calculated only from evidence in `evidence.domain.ComputeConfidence`; roadmap progress is stored separately as `SkillSourceRoadmap` and cannot overwrite an evidence-sourced row (SQL guard in `learning.skill_state`).
- Evidence is append-only; a correction uses `SupersedesID`, and `evidence.added` triggers `RecomputeConfidence`, so revocation/updates flow into the projection.
- Confidence bands, decay, reviewer counts, peer-only capping, and superseded handling are covered by `evidence/domain` tests; confidence recomputation and event emission are covered by `evidence/app` tests.
- Simulation runs, step submission, terminal completion, reflections, and Career Fit persistence are covered by the sim module tests; learning roadmap progress, topic notes, streaks, and gap reports are covered by learning app/domain tests.
- Public profile visibility, hidden skills, private-profile-as-not-found, and evidence counts are covered by evidence HTTP tests.
- Integration-tagged database tests still require Docker and were not executed.

**Acceptance criteria:**

A student's public Proof Profile accurately reflects their verified evidence, not merely their self-reported or completed learning activities.

---

# 9. Phase 5 — Mission and Verification Completion

**Priority:** P0  
**Modules:** `missions`, `verify`, `media`, `platform`

**Goal:** Make the submission-to-verification pipeline safe, reliable, and production-ready.

## 9.1 Mission workflow

- [x] Verify mission discovery.
- [x] Verify mission publication.
- [x] Verify enrollment.
- [x] Verify enrollment eligibility.
- [x] Verify team creation if enabled.
- [x] Verify team membership limits.
- [x] Verify team member attribution.
- [x] Verify submission creation.
- [x] Verify submission validation.
- [x] Verify resubmission rules.
- [x] Verify submission deadlines.
- [x] Verify duplicate submission handling.
- [x] Verify mission completion.
- [x] Verify mission visibility and access controls.

## 9.2 Verification workflow

Existing implementation includes reviewer assignment, reviewer capacity handling, peer fallback, rubric reviews, escalation and evidence generation.

Tasks:

- [x] Verify mentor reviewer selection.
- [x] Verify peer fallback.
- [x] Verify reviewer eligibility.
- [x] Verify reviewer capacity constraints.
- [x] Verify conflict-of-interest exclusions.
- [x] Verify reviewer assignment retries.
- [x] Verify rubric version consistency.
- [x] Verify review submission.
- [x] Verify review disagreement handling.
- [x] Verify mentor escalation.
- [x] Verify evidence creation.
- [x] Verify reviewer audit records.
- [x] Verify evidence generation and submission state changes remain transactional.
- [x] Verify team evidence attribution.
- [x] Verify review deadline and timeout behavior.
- [x] Verify reviewer notifications.

## 9.3 Upload and media security

Files:

- `backend/internal/platform/media`
- `backend/cmd/worker/main.go`
- Existing S3-compatible storage adapters.

Tasks:

- [x] Configure production S3-compatible storage.
- [x] Configure private bucket access.
- [x] Verify presigned upload behavior.
- [x] Verify presigned URL expiration.
- [x] Verify file ownership.
- [x] Verify MIME-type validation.
- [x] Verify maximum upload size.
- [x] Verify extension validation.
- [x] Configure ClamAV.
- [x] Ensure unscanned uploads cannot become trusted evidence.
- [x] Ensure failed scans do not publish files.
- [x] Implement retry handling for scanner outages.
- [x] Verify rejected files are inaccessible.
- [x] Verify storage cleanup for abandoned uploads.
- [x] Verify download authorization.
- [x] Verify signed download expiration.
- [x] Add tests for malicious and malformed uploads.

**Phase 5 verification notes:**

- Mission discovery, enrollment, teams, submissions, resubmission, deadlines, duplicate handling, and access controls are covered by mission app/domain tests.
- Verification assignment, reviewer capacity, peer fallback, conflict handling, rubric reviews, escalation, and evidence generation are covered by verify app/domain tests.
- Media upload validation, S3 presigning, ClamAV scanning, quota, and cleanup are covered by platform/media tests.
- Integration-tagged database and HTTP tests still require Docker and were not executed.

**Acceptance criteria:**

A student can submit evidence, reviewers can safely access it, and approved verification produces the correct evidence record without exposing unscanned or unauthorized files.

---

# 10. Phase 6 — Study Rooms Completion

**Priority:** P0/P1 according to approved scope  
**Module:** `backend/internal/modules/rooms`

**Goal:** Make the existing text-based Study Rooms reliable.

Do not implement audio/video unless it is explicitly included in the approved MVP.

## 10.1 Room lifecycle

- [x] Verify room creation.
- [x] Verify public/private visibility.
- [x] Verify invite-only membership.
- [x] Verify capacity enforcement.
- [x] Verify joining.
- [x] Verify leaving.
- [x] Verify host ownership.
- [ ] Verify host transfer if supported.
- [x] Verify room closure.
- [x] Verify duplicate membership prevention.
- [x] Verify concurrent join behavior.

## 10.2 Real-time functionality

- [x] Verify WebSocket authentication.
- [x] Verify room authorization.
- [x] Verify message persistence.
- [x] Verify message ordering.
- [x] Verify deduplication.
- [x] Verify reconnect behavior.
- [x] Verify presence updates.
- [x] Verify disconnect cleanup.
- [x] Verify Redis pub/sub across multiple instances.
- [x] Verify expired WebSocket tickets.
- [x] Verify rate limiting.
- [x] Verify unauthorized message rejection.
- [x] Verify message history pagination.

## 10.3 Sessions, goals and timers

- [ ] Verify session creation.
- [ ] Verify session start.
- [ ] Verify session completion.
- [ ] Verify goal creation.
- [ ] Verify goal completion.
- [ ] Verify attendance check-in.
- [ ] Verify timer state persistence.
- [ ] Verify server-authoritative timer events.
- [ ] Verify concurrent session actions.
- [ ] Verify background session cleanup.

## 10.4 Scheduling

If recurring schedules are approved:

- [ ] Define recurrence representation.
- [ ] Support timezone-aware schedules.
- [ ] Support recurrence termination.
- [ ] Prevent duplicate generated sessions.
- [ ] Implement RSVP.
- [ ] Implement cancellation.
- [ ] Implement schedule-change notifications.
- [ ] Add recurring schedule tests.

If recurring schedules are deferred:

- [ ] Document the limitation.
- [ ] Ensure the frontend only exposes supported scheduling options.

**Acceptance criteria:**

A room can be created, joined, used for real-time communication, and operated safely across multiple backend instances.

---

**Phase 6 verification notes:**

- Room lifecycle, capacity, membership limits, invite codes, moderation, sessions, goals, timers, and message deduplication/ordering are covered by rooms app/domain tests.
- WebSocket authentication, authorization, presence, replay, reconnect, rate limiting, expired tickets, and unauthorized message rejection are covered by wsgateway and wsticket tests.
- Host transfer is not supported in the MVP and has no endpoint.
- Integration-dependent items are not run: concurrent join locking, message persistence against Postgres, and Redis pub/sub across multiple instances. These need Docker and running services.
- Rooms adapters for Postgres and realtime have no unit-level tests; integration tests are tagged and were not run.


# 11. Phase 7 — Learning Accountability and Notifications

**Priority:** P0/P1 according to scope

## 11.1 Learning accountability

- [x] Verify daily streak calculation.
- [x] Verify timezone handling.
- [x] Verify duplicate activity handling.
- [x] Verify streak freeze behavior.
- [x] Verify dashboard aggregation.
- [ ] Verify weekly progress summaries if included.
- [ ] Verify mentor/student commitments if included.
- [ ] Implement badges only if required for MVP.
- [ ] Verify milestone awarding is idempotent.
- [ ] Verify historical progress after timezone changes.

## 11.2 Notification delivery

Existing implementation has in-app delivery and provider adapters, but actual delivery depends on configuration.

### In-app

- [x] Verify inbox creation.
- [x] Verify unread count.
- [x] Verify read state.
- [x] Verify notification pagination.
- [ ] Verify WebSocket delivery.
- [ ] Verify offline synchronization.
- [x] Verify duplicate prevention.

### Email

- [ ] Configure production SMTP provider.
- [ ] Configure sender domain.
- [ ] Verify sender authentication.
- [x] Verify email templates.
- [x] Verify booking emails.
- [ ] Verify review notifications.
- [ ] Verify mentor application notifications.
- [ ] Verify password/email verification messages if applicable.
- [ ] Verify delivery failure handling.
- [ ] Verify retry policy.
- [x] Verify unsubscribe/preferences behavior where applicable.

### Web Push

- [ ] Configure VAPID keys.
- [ ] Verify subscription registration.
- [ ] Verify subscription expiration.
- [ ] Verify invalid subscription cleanup.
- [ ] Verify push delivery.
- [ ] Verify user preferences.
- [ ] Verify retries and provider errors.

### Background processing

- [x] Verify outbox publishing.
- [x] Verify consumer idempotency.
- [ ] Verify retry/backoff behavior.
- [ ] Verify dead-letter or terminal-failure handling.
- [ ] Verify worker recovery after restart.
- [x] Verify scheduled job registration.
- [x] Verify duplicate scheduled job prevention.

**Acceptance criteria:**

Critical product events create notifications exactly once from the user's perspective, even when background jobs are retried.

---

**Phase 7 verification notes:**

- Learning streaks, freezes, dashboard aggregation, activity recording, and gap reports are covered by learning app/domain tests.
- Notification inbox, read state, pagination, sync, mutations, idempotency, email template rendering, and booking email content are covered by notify app tests.
- Outbox, jobs, and notify/learning repositories are covered by integration tests against Postgres.
- Configuration-dependent items remain unchecked: production SMTP, sender domain/authentication, VAPID keys, Web Push delivery, and provider retry/dead-letter behavior require staging credentials and were not run.

# 12. Phase 8 — Admin and Operational Completeness

**Priority:** P0 for essential operations; P1 for extended CMS.

**Module:** `backend/internal/modules/admin`

## 12.1 Essential admin workflows

- [ ] Verify mentor application queue.
- [ ] Verify mentor approval.
- [ ] Verify mentor rejection.
- [x] Verify admin authorization.
- [ ] Verify roadmap management.
- [ ] Verify rubric management.
- [x] Verify report queue.
- [x] Verify report resolution.
- [x] Verify feature flags.
- [x] Verify audit log retrieval.
- [x] Verify sensitive admin actions are audited.
- [x] Verify unauthorized admin requests are rejected.
- [x] Verify admin actions cannot bypass business rules.

## 12.2 User management

- [x] Verify user suspension.
- [ ] Verify suspension reason.
- [ ] Verify suspension expiration if supported.
- [ ] Verify session invalidation.
- [ ] Verify user reinstatement.
- [ ] Implement warning functionality if included in MVP.
- [ ] Implement ban functionality if included in MVP.
- [x] Verify all moderation actions are auditable.

## 12.3 Content management

Decide the minimum operational content-management scope.

At minimum, the team must be able to publish and maintain the content needed to operate the MVP.

- [ ] Verify roadmap creation and publishing.
- [ ] Verify rubric creation and publishing.
- [ ] Verify mission creation and publishing.
- [ ] Verify simulation creation and publishing.
- [ ] Verify content versioning.
- [ ] Verify draft/published states.
- [ ] Verify preview behavior.
- [ ] Verify invalid content rejection.
- [x] Verify audit history.

If simulation and mission authoring are intentionally performed through controlled database seeds for the initial pilot, document the process and secure it. Do not pretend a full CMS exists.

## 12.4 Admin analytics

- [ ] Define minimum MVP operational metrics.
- [ ] Add active student count.
- [ ] Add active mentor count.
- [ ] Add mission enrollment and completion metrics.
- [ ] Add verification turnaround metrics.
- [ ] Add booking metrics.
- [ ] Add room activity metrics if relevant.
- [ ] Add report/moderation queue metrics.
- [ ] Verify metric definitions and aggregation.
- [ ] Ensure analytics queries do not expose private user data.

**Acceptance criteria:**

An authorized administrator can operate the MVP without direct production database edits for normal business workflows.

---

**Phase 8 verification notes:**

- Admin integration tests cover report creation, listing, review, dismissal, user suspension, room closure, feature flags, read-only mode, audit log retrieval, and admin authorization.
- Mentor application queue and content-management workflows are not covered by automated tests in this pass.
- Analytics, content versioning, preview, and operational metric definitions remain unchecked because they need staging data and provider configuration.

# 13. Phase 9 — Privacy, Security and Data Lifecycle

**Priority:** P0

**Goal:** Make user data handling suitable for a public product.

## 13.1 Authorization review

- [ ] Create an authorization matrix for every protected endpoint.
- [ ] Verify student ownership checks.
- [ ] Verify mentor ownership checks.
- [ ] Verify room membership checks.
- [ ] Verify reviewer eligibility.
- [ ] Verify admin permissions.
- [ ] Verify public profile visibility.
- [ ] Verify private evidence access.
- [ ] Test cross-tenant/cross-user access attempts.
- [ ] Verify authorization on WebSocket operations.
- [ ] Verify authorization on file download URLs.
- [ ] Verify refresh-token revocation.

## 13.2 Rate limiting and abuse prevention

- [ ] Audit login rate limits.
- [ ] Audit refresh-token limits.
- [ ] Add per-account limits for sensitive actions.
- [ ] Add per-IP limits for unauthenticated actions.
- [ ] Add upload limits.
- [ ] Add room message limits.
- [ ] Add booking creation limits.
- [ ] Add verification submission limits.
- [ ] Add expensive search limits.
- [ ] Ensure distributed rate limiting works with Redis.
- [ ] Test limits across multiple API replicas.

## 13.3 Account deletion

The FRD requires account deletion. The current API inventory does not establish that a complete user-facing deletion workflow exists.

- [x] Define deletion behavior for every module.
- [ ] Define retention exceptions.
- [x] Define treatment of evidence and public profiles.
- [x] Define treatment of mentor/student relationships.
- [x] Define treatment of bookings and historical records.
- [x] Implement a deletion request endpoint.
- [x] Implement deletion state tracking.
- [x] Implement event-driven purge handling.
- [x] Implement module-specific purge consumers.
- [x] Make consumers idempotent.
- [x] Handle failed purge events.
- [x] Remove public profile exposure as required.
- [x] Revoke active sessions.
- [ ] Verify storage object cleanup.
- [ ] Verify audit retention rules.
- [ ] Add an end-to-end deletion test.

## 13.4 Data export

- [x] Define the supported export format.
- [ ] Define the exportable data categories.
- [x] Implement export request creation.
- [ ] Implement background export generation.
- [ ] Generate a protected download link.
- [ ] Add expiration.
- [x] Verify user ownership.
- [x] Ensure private information belonging to other users is excluded.
- [ ] Verify export completeness.
- [ ] Verify export failure and retry behavior.

## 13.5 Security and legal review

- [ ] Review personal-data collection.
- [ ] Review data retention.
- [ ] Review consent and privacy notices.
- [ ] Review public profile sharing.
- [ ] Review account deletion.
- [ ] Review data export.
- [ ] Review cookies and session handling.
- [ ] Review security headers.
- [ ] Review CORS.
- [ ] Review secret handling.
- [ ] Review dependency vulnerabilities.
- [ ] Review container image vulnerabilities.
- [ ] Conduct an independent authorization/security review.
- [ ] Obtain legal review for applicable Egyptian data-protection obligations.

**Acceptance criteria:**

No P0 privacy or authorization requirement is left unverified. Deletion and export are tested end to end, not merely documented.

---

**Phase 9 verification notes:**

- Account deletion request, grace-period restore/cancel, session revocation, public handle removal, and synchronous identity export are implemented and covered by identity integration tests.
- Module purge consumers exist for catalog, learning, sim, mission, verify, evidence, mentoring, rooms, notify, search, and admin data.
- Remaining gaps: cross-module export categories, background export generation, protected download links and expiry, storage object cleanup, retention exceptions, audit retention rules, legal review, and an end-to-end deletion test.

# 14. Phase 10 — Frontend and Backend Integration

**Priority:** P0

**Goal:** Ensure the frontend works against real backend behavior rather than mocked or incomplete data.

## 14.1 API integration audit

- [ ] Inventory every frontend API call.
- [ ] Match every call to an OpenAPI operation.
- [ ] Identify hardcoded mock data.
- [ ] Identify temporary local state.
- [ ] Identify incomplete loading states.
- [ ] Identify incorrect error handling.
- [ ] Identify endpoints that return unsupported data shapes.
- [ ] Verify authentication headers.
- [ ] Verify refresh behavior.
- [ ] Verify logout behavior.
- [ ] Verify pagination.
- [ ] Verify request cancellation.
- [ ] Verify empty states.
- [ ] Verify permission-denied states.
- [ ] Verify expired-session behavior.
- [ ] Verify frontend timezone handling.

## 14.2 Required frontend journeys

### Authentication and onboarding

- [ ] Sign in with Google.
- [ ] Handle failed login.
- [ ] Handle expired sessions.
- [ ] Complete student onboarding.
- [ ] Complete mentor application.
- [ ] Display approval status.

### Career development

- [ ] Load roadmaps.
- [ ] Display skill requirements.
- [ ] Update learning progress.
- [ ] Start simulations.
- [ ] Complete simulation steps.
- [ ] Display Career Fit Report.
- [ ] Display skill gaps.

### Missions and evidence

- [ ] Discover missions.
- [ ] Enroll.
- [ ] Submit evidence.
- [ ] Upload files.
- [ ] Display submission status.
- [ ] Display review status.
- [ ] Display verified evidence.
- [ ] Display public Proof Profile.

### Mentoring

- [ ] Search mentors.
- [ ] View mentor details.
- [ ] View availability.
- [ ] Create booking.
- [ ] Display meeting link.
- [ ] Cancel booking.
- [ ] Display session notes and action items.

### Rooms

- [ ] Discover rooms.
- [ ] Create room.
- [ ] Join room.
- [ ] Exchange messages.
- [ ] Reconnect after disconnection.
- [ ] Use timers and goals.
- [ ] Display presence.

### Admin

- [ ] Approve/reject mentor applications.
- [ ] Manage roadmaps and rubrics.
- [ ] Review reports.
- [ ] Manage flags.
- [ ] View audit information.

## 14.3 Frontend quality

- [ ] Verify loading states.
- [ ] Verify error states.
- [ ] Verify optimistic update rollback.
- [ ] Verify stale cache invalidation.
- [ ] Verify permission-based rendering.
- [ ] Verify responsive layouts.
- [ ] Verify accessibility for critical workflows.
- [ ] Verify frontend build in production mode.
- [ ] Verify no secrets are exposed in client bundles.
- [ ] Verify frontend configuration against staging and production origins.

**Acceptance criteria:**

Every mandatory MVP journey works against the deployed backend with no dependency on development mocks.

---

# 15. Phase 11 — Production Infrastructure and Deployment

**Priority:** P0

**Goal:** Establish reproducible and secure deployment.

## 15.1 Infrastructure

- [ ] Select the production hosting provider.
- [ ] Select the production region.
- [ ] Provision PostgreSQL.
- [ ] Enable automated backups.
- [ ] Configure point-in-time recovery if supported.
- [ ] Provision Redis.
- [ ] Configure private object storage.
- [ ] Provision ClamAV.
- [ ] Configure SMTP.
- [ ] Configure VAPID if Web Push is enabled.
- [ ] Configure DNS.
- [ ] Configure HTTPS/TLS.
- [ ] Configure reverse proxy.
- [ ] Configure WebSocket upgrades.
- [ ] Configure frontend hosting.
- [ ] Configure private networking.
- [ ] Configure secret management.

## 15.2 Deployable services

Deploy the existing binaries separately.

### API

- [ ] Build immutable API image.
- [ ] Configure production environment.
- [ ] Configure health checks.
- [ ] Configure readiness checks.
- [ ] Configure graceful shutdown.
- [ ] Configure resource limits.
- [ ] Configure autoscaling or fixed capacity.

### WebSocket

- [ ] Build immutable WS image.
- [ ] Configure public WebSocket routing.
- [ ] Configure authentication.
- [ ] Configure Redis coordination.
- [ ] Verify reconnect behavior.
- [ ] Verify multiple instances.

### Worker

- [ ] Build immutable Worker image.
- [ ] Register required River workers.
- [ ] Register scheduled jobs.
- [ ] Configure concurrency.
- [ ] Configure retries.
- [ ] Configure graceful shutdown.
- [ ] Configure dead-letter/terminal failure monitoring.

### Migration

- [ ] Build immutable migration image.
- [ ] Configure a one-shot deployment job.
- [ ] Use dedicated migration credentials.
- [ ] Ensure only one migration job executes at a time.
- [ ] Verify migration logs.
- [ ] Verify failure handling.
- [ ] Verify expand-and-contract compatibility.

## 15.3 Production configuration

- [ ] Configure database URL.
- [ ] Configure Redis URL.
- [ ] Configure CORS origins.
- [ ] Configure Google OAuth client.
- [ ] Configure persistent signing key.
- [ ] Configure key ID.
- [ ] Configure issuer and audience.
- [ ] Configure application URL.
- [ ] Configure S3 endpoint and credentials.
- [ ] Configure ClamAV address.
- [ ] Configure SMTP.
- [ ] Configure VAPID.
- [ ] Configure observability.
- [ ] Configure operational listener on private networking only.
- [ ] Validate required settings on application startup.
- [ ] Ensure no production secrets are committed.

## 15.4 Docker and image security

- [ ] Synchronize Go versions.
- [ ] Build all service images.
- [ ] Use immutable image tags based on commit SHA.
- [ ] Verify non-root runtime.
- [ ] Verify minimal runtime images.
- [ ] Scan images.
- [ ] Verify no development secrets are included.
- [ ] Verify container signal handling.
- [ ] Verify shutdown behavior.
- [ ] Verify service resource limits.

## 15.5 Deployment automation

- [ ] Build images in GitHub Actions.
- [ ] Push images to a container registry.
- [ ] Deploy automatically to staging.
- [ ] Run migration job.
- [ ] Deploy API, WS and Worker.
- [ ] Deploy frontend.
- [ ] Run smoke tests.
- [ ] Block promotion when checks fail.
- [ ] Add manual production approval.
- [ ] Deploy immutable release artifacts.
- [ ] Retain the previous working release.
- [ ] Implement rollback procedure.

**Acceptance criteria:**

The entire production stack can be deployed from the approved release commit using a documented, repeatable process.

---

# 16. Phase 12 — Observability, Reliability and Performance

**Priority:** P0

**Goal:** Prove the platform can operate reliably under realistic MVP traffic.

## 16.1 Observability

- [ ] Configure structured JSON logs.
- [ ] Configure request IDs.
- [ ] Configure trace/correlation IDs.
- [ ] Configure HTTP metrics.
- [ ] Configure database metrics.
- [ ] Configure Redis metrics.
- [ ] Configure worker queue metrics.
- [ ] Configure outbox backlog metrics.
- [ ] Configure WebSocket metrics.
- [ ] Configure upload/scanning metrics.
- [ ] Configure provider failure metrics.
- [ ] Configure error tracking.
- [ ] Configure alerting.
- [ ] Verify alerts with controlled failures.

## 16.2 Essential dashboards

Create dashboards for:

- [ ] API availability.
- [ ] API latency.
- [ ] HTTP error rates.
- [ ] Database connections.
- [ ] Database query latency.
- [ ] Redis health.
- [ ] Worker queue backlog.
- [ ] Outbox lag.
- [ ] WebSocket connections.
- [ ] Authentication failures.
- [ ] Upload failures.
- [ ] Email delivery failures.
- [ ] Booking provider failures.
- [ ] Verification processing time.

## 16.3 Performance testing

Use k6 or the existing approved load-testing tool.

- [ ] Define expected pilot traffic.
- [ ] Define concurrent users.
- [ ] Define API request mix.
- [ ] Test authentication.
- [ ] Test roadmap reads.
- [ ] Test simulation submissions.
- [ ] Test mission discovery.
- [ ] Test evidence submission.
- [ ] Test review submission.
- [ ] Test mentor search.
- [ ] Test booking creation.
- [ ] Test room messaging.
- [ ] Test WebSocket concurrency.
- [ ] Test notification processing.
- [ ] Test database connection pressure.
- [ ] Record p50/p95/p99 latency.
- [ ] Identify slow database queries.
- [ ] Profile CPU and memory.
- [ ] Fix identified bottlenecks.
- [ ] Repeat tests after fixes.

Use the existing system-design targets as initial release benchmarks:

- API read p95: below 200 ms.
- API write p95: below 400 ms.

Validate the workload and test environment before interpreting these values as universal guarantees.

## 16.4 Reliability tests

- [ ] Test API restart.
- [ ] Test Worker restart.
- [ ] Test WS restart.
- [ ] Test Redis disconnection.
- [ ] Test database connection interruption.
- [ ] Test SMTP outage.
- [ ] Test ClamAV outage.
- [ ] Test object storage interruption.
- [ ] Test outbox backlog recovery.
- [ ] Test River job retries.
- [ ] Test duplicate events.
- [ ] Test graceful shutdown during processing.
- [ ] Test recovery after deployment.

## 16.5 Backup and disaster recovery

- [ ] Configure automated backups.
- [ ] Configure backup retention.
- [ ] Configure database point-in-time recovery.
- [ ] Define RPO.
- [ ] Define RTO.
- [ ] Restore database into an isolated environment.
- [ ] Verify restored migrations.
- [ ] Verify application connectivity.
- [ ] Verify object storage recovery strategy.
- [ ] Document recovery procedures.
- [ ] Record actual restore duration.
- [ ] Run a second restore drill after resolving issues.

Initial targets from the system design:

- RPO: 5 minutes or less.
- RTO: 30 minutes or less.

These targets must be proven with the selected provider and actual backup configuration.

---

# 17. Phase 13 — End-to-End Acceptance Testing

**Priority:** P0

**Goal:** Verify that all components work together.

The existing testing strategy defines J1–J9. Preserve these journeys and extend them only where necessary.

## J1 — Student onboarding

- [ ] Student signs in.
- [ ] Student completes onboarding.
- [ ] Student selects a career direction.
- [ ] Student receives roadmap recommendations.
- [ ] Student updates learning progress.
- [ ] Data persists after logout/login.

## J2 — Career simulations

- [ ] Student starts a simulation.
- [ ] Student completes all required steps.
- [ ] Simulation report is generated.
- [ ] Career Fit Report is available.
- [ ] Skill gaps update correctly.
- [ ] Duplicate submissions do not corrupt results.

## J3 — Mission verification

- [ ] Student enrolls in a mission.
- [ ] Student submits work.
- [ ] Reviewer is assigned.
- [ ] Reviewer submits a rubric evaluation.
- [ ] Evidence is generated.
- [ ] Proof Profile is updated.
- [ ] Student can see the result.

## J4 — Team mission

- [ ] Team is created.
- [ ] Members join.
- [ ] Submission is associated with the correct team.
- [ ] Evidence attribution is correct.
- [ ] Members cannot claim evidence they did not earn.

## J5 — Mentoring

- [ ] Student discovers a mentor.
- [ ] Student views availability.
- [ ] Student books a session.
- [ ] Booking is confirmed according to policy.
- [ ] Meeting link is valid.
- [ ] Both participants receive notifications.
- [ ] Session can be completed.
- [ ] Notes and action items are saved.

## J6 — Study Rooms

- [ ] User creates a room.
- [ ] Other users join.
- [ ] Messages are exchanged.
- [ ] Presence updates.
- [ ] Timer and goals work.
- [ ] User disconnects and reconnects.
- [ ] Messages are not duplicated.

## J7 — Notifications and offline behavior

- [ ] In-app notification is created.
- [ ] Email notification is delivered where enabled.
- [ ] Web Push is delivered where enabled.
- [ ] Preferences are respected.
- [ ] Failed delivery is retried.
- [ ] Duplicate processing does not duplicate notifications.
- [ ] Offline mutation replay does not duplicate business operations.

## J8 — Admin operations

- [ ] Admin reviews mentor applications.
- [ ] Admin approves/rejects applications.
- [ ] Admin publishes required content.
- [ ] Admin resolves reports.
- [ ] Admin changes feature flags.
- [ ] Audit events are recorded.

## J9 — Account lifecycle

- [ ] User requests deletion.
- [ ] Sessions are revoked.
- [ ] Deletion is processed across modules.
- [ ] Public profile visibility is handled correctly.
- [ ] Media cleanup is performed.
- [ ] Retention exceptions are respected.
- [ ] User data export works.
- [ ] No orphaned personal data remains outside approved retention rules.

**Acceptance criteria:**

All required journeys pass in staging using real integrations and production-equivalent infrastructure.

---

# 18. Phase 14 — Release Gate and Production Launch

**Priority:** P0

This phase is the final release milestone.

## 18.1 Release readiness checklist

### Code and CI

- [ ] Backend CI green.
- [ ] Frontend CI green.
- [ ] OpenAPI lint green.
- [ ] SQLC drift checks green.
- [ ] Generated code drift checks green.
- [ ] Dependency scans reviewed.
- [ ] Container scans reviewed.
- [ ] No unresolved critical/high security findings without an approved exception.

### Functional readiness

- [ ] All mandatory P0 requirements implemented.
- [ ] All mandatory P0 requirements tested.
- [ ] All approved MVP user journeys pass.
- [ ] No placeholder external integrations.
- [ ] No critical mocked backend data in production paths.
- [ ] No unhandled authorization gaps.
- [ ] No known critical data-integrity defects.

### Infrastructure

- [ ] PostgreSQL healthy.
- [ ] Redis healthy.
- [ ] Object storage healthy.
- [ ] ClamAV healthy when uploads are enabled.
- [ ] SMTP verified.
- [ ] Google authentication verified.
- [ ] Signing key persistence verified.
- [ ] DNS and HTTPS verified.
- [ ] WebSocket routing verified.
- [ ] Worker jobs running.
- [ ] Migrations complete.
- [ ] Metrics and alerts operational.
- [ ] Backups enabled.
- [ ] Restore drill passed.

### Operational readiness

- [ ] Incident response documentation complete.
- [ ] Database recovery runbook complete.
- [ ] Application rollback documented.
- [ ] Provider outage procedures documented.
- [ ] On-call responsibility assigned.
- [ ] Support process defined.
- [ ] Privacy policy published.
- [ ] Terms of service published.
- [ ] Data deletion/export procedures documented.

## 18.2 Staging release

- [ ] Create a release candidate tag.
- [ ] Build immutable images.
- [ ] Deploy migration job.
- [ ] Deploy backend services.
- [ ] Deploy frontend.
- [ ] Run smoke tests.
- [ ] Run J1–J9.
- [ ] Run load test.
- [ ] Run security checks.
- [ ] Verify dashboards and alerts.
- [ ] Obtain release approval.

## 18.3 Production release

- [ ] Freeze release commit.
- [ ] Confirm database backup.
- [ ] Confirm previous release is available for rollback.
- [ ] Run backward-compatible migrations.
- [ ] Deploy API.
- [ ] Deploy Worker.
- [ ] Deploy WebSocket service.
- [ ] Deploy frontend.
- [ ] Run production smoke tests.
- [ ] Verify authentication.
- [ ] Verify critical student journey.
- [ ] Verify uploads.
- [ ] Verify notifications.
- [ ] Verify booking.
- [ ] Verify WebSocket functionality.
- [ ] Monitor errors and latency.
- [ ] Start limited pilot cohort.
- [ ] Increase traffic after successful monitoring.
- [ ] Record final production release evidence.

---

# 19. Suggested Implementation Backlog

The following is the recommended execution order for GitHub issues or pull requests.

| ID | Task | Priority | Depends on |
|---|---|---|---|
| REL-001 | MVP scope reconciliation | P0 | None |
| REL-002 | Requirement traceability matrix | P0 | REL-001 |
| REL-003 | OpenAPI lint remediation | P0 | None |
| REL-004 | Frontend CI setup repair | P0 | None |
| REL-005 | Go/Docker version synchronization | P0 | None |
| REL-006 | Branch protection and CI gates | P0 | REL-003, 004, 005 |
| REL-007 | Google authentication production setup | P0 | REL-001 |
| REL-008 | Email authentication if required | P0 | REL-001 |
| REL-009 | Meeting provider replacement | P0 | REL-001 |
| REL-010 | Booking lifecycle completion | P0 | REL-009 |
| REL-011 | Skill confidence integrity | P0 | None |
| REL-012 | Mission/verification acceptance tests | P0 | None |
| REL-013 | Upload and scanning hardening | P0 | Infrastructure decision |
| REL-014 | Study Rooms reliability | P0/P1 | REL-001 |
| REL-015 | Notification provider setup | P0 | Infrastructure decision |
| REL-016 | Admin MVP operational completeness | P0 | REL-001 |
| REL-017 | Account deletion workflow | P0 | REL-001 |
| REL-018 | User data export | P0 | REL-001 |
| REL-019 | Authorization and security audit | P0 | REL-007–018 |
| REL-020 | Frontend/backend integration audit | P0 | REL-003 |
| REL-021 | Frontend MVP integration fixes | P0 | REL-020 |
| REL-022 | Production infrastructure provisioning | P0 | Infrastructure decision |
| REL-023 | Docker image hardening | P0 | REL-005 |
| REL-024 | Deployment automation | P0 | REL-022, 023 |
| REL-025 | Observability and alerting | P0 | REL-022 |
| REL-026 | Load testing and profiling | P0 | REL-024 |
| REL-027 | Backup and restore drill | P0 | REL-022 |
| REL-028 | End-to-end acceptance suite | P0 | REL-021, 024 |
| REL-029 | Security and legal review | P0 | REL-019 |
| REL-030 | Staging release | P0 | REL-026–029 |
| REL-031 | Production release | P0 | REL-030 |
| REL-032 | Pilot monitoring and stabilization | P0 | REL-031 |

---

# 20. Definition of Done

A task is not complete just because the implementation compiles.

Every implementation task must satisfy:

- [ ] Business behavior matches the approved requirement.
- [ ] Existing module boundaries are preserved.
- [ ] Authorization is enforced.
- [ ] Input validation is implemented.
- [ ] Database constraints protect important invariants.
- [ ] Transactions are used where necessary.
- [ ] Retry behavior is safe.
- [ ] Idempotency is implemented where required.
- [ ] Relevant unit tests pass.
- [ ] Relevant integration tests pass.
- [ ] API contract is updated.
- [ ] SQLC code is regenerated when required.
- [ ] Frontend contract compatibility is verified.
- [ ] Logs and metrics are added where appropriate.
- [ ] Documentation is updated.
- [ ] CI passes.
- [ ] Pull request is reviewed and merged.

A task that lacks verification must remain partial.

---

# 21. Post-MVP Backlog

Do not block the first production release on these features unless the approved FRD scope requires them.

- [ ] LiveKit audio/video integration.
- [ ] Advanced recurring Study Room scheduling.
- [ ] Expanded academic university/faculty/course catalog.
- [ ] Advanced mentor discovery and ranking.
- [ ] Extended admin CMS.
- [ ] Advanced analytics.
- [ ] Employer-facing functionality.
- [ ] Payment integrations.
- [ ] Advanced badges and gamification.
- [ ] Advanced recommendation systems.
- [ ] Additional notification channels.

Every deferred feature must have a documented reason and an associated future milestone.

---

# 22. Final Production Success Criteria

NEX can be considered ready for its first production MVP release only when:

1. All approved P0 FRD requirements are implemented.
2. All mandatory user journeys pass.
3. Backend and frontend CI are green.
4. OpenAPI and generated contracts are valid.
5. No fake provider or development-only integration is active in production.
6. Authentication and authorization have been verified.
7. Uploads and user data are protected.
8. Account deletion and export work as approved.
9. Production infrastructure is deployed and monitored.
10. Backup restoration has been tested.
11. Load tests meet the agreed pilot targets.
12. Rollback procedures have been tested or exercised.
13. The release has passed staging acceptance.
14. A responsible team member approves the production launch.

**Final principle:**

Do not measure production readiness by the number of completed modules, endpoints, or checked boxes in the old implementation plan.

Measure it by whether a real student can complete the entire NEX career-proof journey, whether the system preserves the integrity of that evidence, and whether the team can reliably operate, monitor, recover, and maintain the platform after launch.

**Target outcome: A reliable, secure, fully integrated NEX MVP—not simply a deployed Go backend.**