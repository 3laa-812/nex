# NEX — Backend Business Decisions Register

**Project:** NEX — Career Proof Network  
**Repository:** `3laa-812/nex`  
**Decision owner:** Product owner  
**Decision set:** 47 decisions confirmed in the product/backend clarification conversation  
**Status:** Approved decisions; implementation status is tracked separately in `NEX-MASTER-BACKEND-IMPLEMENTATION-PLAN.md`.

> This document is the product decision source for the decisions listed below. It does not claim that the current code already implements them. Where older FRD, MVP scope, API, or implementation documents conflict with these decisions, reconcile those documents and code to this register before implementation.

## 1. Identity, roles, and account lifecycle

### D-01 — First administrator bootstrap
- **Decision:** A — guarded CLI bootstrap command.
- Create the first Admin through a trusted command-line operation, not a public API.
- The target account must already exist and have a verified email.
- Refuse unsafe repeat execution once an Admin exists; require an explicit, separately guarded recovery procedure for exceptional cases.
- Record the bootstrap action in the append-only audit log.
- Do not expose public self-service Admin creation.

### D-02 — Role administration after bootstrap
- **Decision:** A — Admin-managed API.
- An authorized Admin can grant or revoke Admin and Reviewer roles through protected administrative operations.
- Record actor, target, role, action, reason, and timestamp in the audit log.
- Prevent self-escalation and protect the last active Admin from accidental removal/demotion.
- Reviewer assignment is separate from Mentor approval.

### D-03 — Reviewer appointment
- **Decision:** A — manual Admin appointment.
- Admin explicitly grants Reviewer access.
- Mentor approval does not automatically grant Reviewer.
- A Reviewer does not need to be a Mentor.
- Admin can revoke Reviewer access; require a reason and preserve assignment/revocation history.

### D-04 — Account deletion lifecycle
- **Decision:** A — immediate deactivation, 30-day recovery grace period, then hard purge.
- Deactivate the account immediately and revoke active sessions/refresh tokens.
- Permit recovery during the 30-day grace period.
- After the grace period, execute the final deletion/purge workflow.
- Legal/operational retention exceptions must be explicitly separated from ordinary account data.

### D-05 — Evidence and review records after account deletion
- **Decision:** Retain only necessary records after anonymization.
- During the 30-day grace period, preserve account data and content unchanged so the account can be restored.
- After final deletion, delete personal data and private Evidence/files that must not be retained.
- Retain only records necessary for platform integrity (for example, selected review/achievement history), after irreversible anonymization so they cannot be linked back to the deleted account.
- Define retention by data category. Do not blindly delete all records or blindly retain all records with identity.
- S3/object-storage deletion must be part of the purge workflow.

### D-06 — Suspend and reactivate accounts
- **Decision:** A — Admin-controlled suspension/reactivation.
- Admin can suspend an account with a mandatory reason.
- Suspension revokes sessions/refresh tokens and blocks authenticated use.
- Admin can reactivate the account.
- Record suspension/reactivation and reasons in the audit log.
- Appeals workflow is deferred from the MVP.

## 2. Events, notifications, roadmaps, and public proof

### D-07 — `action_item.completed`
- **Decision:** A — implement the event end-to-end.
- Add the event schema, producer, only the required consumers, and tests.
- Event handling must be idempotent.
- Do not add speculative consumers.

### D-08 — Mentor reply to a session rating
- **Decision:** B — one private Mentor reply.
- Mentor may post one reply to a rating.
- The reply is visible only to the session participants (the student and the Mentor).
- It must not appear on the public Mentor profile.
- The original student rating cannot be edited by the Mentor.
- Apply moderation/reporting rules to the reply.

### D-09 — Weekly Digest
- **Decision:** B — include Weekly Digest in MVP.
- Generate a weekly summary of activity and progress.
- Support Arabic and English templates.
- Provide subscription preferences and unsubscribe.
- Prevent duplicate delivery for the same user and reporting week.
- Test scheduling, retries, and idempotency.
- Exact weekday/time/timezone and default subscription behavior remain operational configuration to define; do not invent them.

### D-10 — Roadmap personalization
- **Decision:** A — published roadmap stays immutable; personal customization is separate.
- Published roadmap versions remain unchanged.
- A student may add personal topics or hide topics from their own roadmap.
- A Mentor may suggest personal roadmap changes.
- Personalization is per student and has its own change history.
- Do not mutate the shared published roadmap when a student personalizes it.

### D-11 — Simulation gating
- **Decision:** A — simulations are optional.
- A student can enter Missions without completing a Simulation.
- Simulations are a recommended exploration/learning path, not a hard prerequisite.

### D-12 — Public Proof Profile privacy
- **Decision:** A — private by default, opt-in sharing.
- A Proof Profile is private by default.
- The student explicitly enables sharing.
- The student chooses which Evidence items are public.
- The student can hide the profile or individual Evidence at any time.
- Public responses must never expose private Evidence or hidden profile fields.

### D-13 — Career Target changes
- **Decision:** A — allow changes and preserve history.
- A student can change Career Targets.
- Existing Evidence, Reviews, and achievements are retained.
- Recalculate the relevant Gap Report after a target change.
- Preserve Career Target history.

### D-14 — Admin CMS scope
- **Decision:** B — comprehensive CMS in MVP.
- Admin CMS must manage Roadmaps, Rubrics, Missions, and Simulations.
- Provide CRUD operations and authorization per content type.
- Support Draft, Published, and Archived states.
- Published content is versioned and immutable.
- Validate content before publication and audit all administrative changes.
- This expands the older MVP scope, which limited CMS to Roadmaps/Rubrics and seeded Missions/Simulations. The older scope must be updated.

## 3. Production providers and platform guarantees

### D-15 — Production provider requirements
- **Decision:** Core services are required; optional capabilities fail closed/disable explicitly.
- Required in staging/production:
  - PostgreSQL.
  - JWT signing key configuration.
  - Redis.
  - Brevo HTTPS transactional API.
- Brevo HTTPS is the production email provider. Do not require SMTP or make SMTP the only supported production path.
- Optional:
  - S3-compatible storage. If absent, uploads are disabled explicitly.
  - VAPID. If absent, Web Push is disabled explicitly.
- ClamAV is required whenever uploads are enabled. Never accept uploaded files without malware scanning.
- Production startup/readiness must verify required services are reachable, not merely that a URL is present.
- Do not silently fall back to in-memory Redis behavior in production.

### D-16 — User data export
- **Decision:** A — ZIP archive with structured data and permitted files.
- Generate a ZIP containing JSON/CSV data and files the user is allowed to export.
- Require identity re-verification before download.
- Download link expires after 24 hours.
- Audit export request and download.
- Apply rate limits.
- Verify completeness and integrity before making the export available.
- Automatically delete the export artifact after expiry.
- Cross-module export scope must include the user’s relevant data while respecting third-party privacy and retained/anonymized records.

### D-17 — Audit log
- **Decision:** A — append-only audit log.
- Application-level users and Admins cannot edit or delete audit records.
- Record at least Actor, Action, Target, Timestamp, Reason, and safe Metadata.
- Cover role changes, moderation, deletion, export, booking lifecycle, and CMS publication.
- Never store passwords, tokens, signing keys, or unnecessary PII in audit metadata.
- Define a retention policy and protect records against tampering. Exact retention duration remains open.

### D-18 — Idempotency
- **Decision:** A — mandatory for state-changing/retryable operations.
- Required for:
  - Booking, rescheduling, and cancellation.
  - Mission submissions and Evidence upload/processing.
  - Action Item completion.
  - Account deletion and data export.
  - Admin role changes.
  - Event consumers and scheduled jobs.
- Persist the idempotency key, request fingerprint, and final response/result atomically with the business effect in the same transaction wherever the operation is database-backed.
- Same key + same request returns the original result.
- Same key + different request returns a conflict/reuse error.
- Add database uniqueness/concurrency protections, a documented retention policy, and retry/concurrency/crash-window tests.
- A middleware record written after the handler transaction is not sufficient for critical workflows.

## 4. Mentoring booking and session lifecycle

### D-19 — Rescheduling
- **Decision:** A — mutual-consent rescheduling request.
- Either participant may request a new time.
- The other participant accepts or rejects.
- The original booking remains confirmed until the request is accepted.
- On acceptance, re-check availability and overlap atomically before moving the booking.
- Preserve the rescheduling history and notify both participants.
- Apply idempotency.

### D-20 — Late cancellation
- **Decision:** A — cancellation is allowed at any time.
- Either participant may cancel at any time, subject to authorization and booking state.
- If cancellation occurs less than 24 hours before the scheduled start, record it as `late_cancellation`.
- No automatic penalty in MVP.
- Do not block cancellation solely because it is late.

### D-21 — Booking confirmation
- **Decision:** A — instant booking.
- A student booking an available slot is confirmed immediately.
- No Mentor approval step is required for each booking.
- Mentors define availability in advance.
- Rescheduling remains subject to the mutual-consent workflow in D-19.
- Prevent double booking with database constraints/locking and concurrency tests.

### D-22 — Number of sessions per Mentor
- **Decision:** A — no global booking-count limit.
- A Mentor may have an unlimited number of future bookings, provided each slot is available and there is no overlap.
- Use abuse/rate limits rather than an arbitrary global booking cap.

### D-23 — Session durations
- **Decision:** A — fixed system-defined durations.
- The system defines the allowed duration choices.
- Mentors select from the supported list; no arbitrary custom duration.
- Examples discussed were 30/45/60 minutes, but the final list is a system configuration/product detail and must not be treated as approved solely from those examples.

### D-24 — Session rating
- **Decision:** A — student rating only.
- Only the student who attended the session may rate it.
- The session must be finalized as completed.
- One rating per booking, 1–5 stars, optional comment.
- No rating edits in MVP.
- Mentor reply follows D-08.

### D-25 — No-show reporting
- **Decision:** A — either present participant may report the other participant as absent.
- Reporting is available after the scheduled session time.
- No automatic penalty.
- Repeated cases are reviewed by Admin.
- A no-show session cannot be rated as a completed session.
- Record reports and administrative decisions in the audit log.

### D-26 — Session completion confirmation and objection
- **Decision:** A — either participant can confirm completion, followed by an objection window.
- Either the student or Mentor can confirm that the session was completed.
- The other participant has 24 hours to object (D-38).
- If no objection is received in that window, completion is finalized automatically.
- If an objection is submitted, route it to an administrative resolution workflow.
- Do not allow a rating until completion is finalized.
- Preserve confirmations, objections, resolution, and timestamps.

### D-38 — Session completion objection period
- **Decision:** A — 24 hours.
- The objection window begins when one participant confirms completion.
- If no objection is received within 24 hours, finalize the session automatically.
- Keep the duration as a central configuration so it can be changed later without changing business code.

## 5. Account/profile and Career Targets

### D-27 — Email uniqueness
- **Decision:** A — one account per verified normalized email.
- Normalize email before enforcing uniqueness.
- Changing email requires verification of the new address.
- Do not auto-merge accounts.
- Enforce the rule with a database unique constraint.

### D-28 — Profile editing
- **Decision:** A — users can edit ordinary profile fields.
- Editable: display name, avatar, bio, skills, and professional links.
- Email change requires verification.
- Users cannot edit User ID, roles, or system-owned fields.
- Validate lengths, formats, and allowed URLs.
- Audit sensitive/admin-controlled changes.

### D-29 — Multiple active Career Targets
- **Decision:** B — multiple active targets are supported.
- A student may pursue more than one active Career Target at a time.

### D-30 — Active Career Target limit
- **Decision:** A — maximum three active targets per user.
- Each active target has its own Gap Report, Roadmap, and progress.
- The student must deactivate an existing target before adding a fourth.
- The limit should be centrally configurable, with the MVP default set to three.

### D-31 — Evidence reused across Career Targets
- **Decision:** A — one Evidence item can link to multiple targets.
- Do not duplicate the Evidence or file.
- Evaluate relevance and requirements independently for each target.
- A result for one target does not automatically transfer to another.
- Deactivating a target does not delete Evidence.

## 6. Evidence review workflow

### D-32 — Evidence resubmission/versioning
- **Decision:** A — each resubmission creates a new version.
- Preserve prior versions, Reviews, and rejection reasons.
- Evaluate the new version independently.
- Never rewrite the previous version or its review history.

### D-33 — Reviewer reassignment
- **Decision:** A — Admin can reassign a review.
- Require a reason.
- Preserve the full assignment history.
- The new Reviewer performs an independent evaluation.
- Do not overwrite or alter the prior Reviewer’s evaluation.
- Audit the reassignment.

### D-34 — Conflict of interest
- **Decision:** B — automatic conflict prevention with documented Admin override.
- Prevent a Reviewer from reviewing their own Evidence or Evidence belonging to a person with whom they have a Mentor relationship.
- Admin may permit an exception only with a mandatory documented reason.
- Record the override and actor in the audit log.

### D-35 — Multiple Reviewers
- **Decision:** A — one Reviewer by default; Admin may request a second independent review.
- The second Reviewer must not see the first Reviewer’s evaluation before submitting their own.
- Preserve both evaluations independently.
- Do not replace the first evaluation with the second.
- A material disagreement is escalated to Admin.

### D-36 — Final decision on review disagreement
- **Decision:** A — Admin has the final decision.
- Admin reviews both evaluations.
- Admin records the final decision and reason.
- If the final decision differs from either recommendation, record the deviation and reason in the audit log.
- The exact definition/threshold of “material disagreement” remains an implementation rule to define conservatively and document.

### D-37 — Student appeal of Evidence review
- **Decision:** B — no formal appeal workflow in MVP.
- Students cannot submit a formal appeal against a Review result.
- They may improve the Evidence and submit a new version under D-32.
- Preserve previous versions and Reviews.
- Do not build an Evidence appeal subsystem in MVP.

## 7. Mission attempts, deadlines, and content lifecycle

### D-39 — Mission attempt limit
- **Decision:** C — configurable per Mission by Admin.
- Admin sets the maximum number of attempts for each Mission.
- Admin may configure unlimited attempts.
- Preserve each attempt and its Submission/review history.
- Enforce the limit server-side and safely under concurrent submissions.

### D-40 — Mission deadline
- **Decision:** A — optional per-Mission deadline.
- Admin may set a deadline.
- Without a deadline, the Mission remains open.
- With a deadline, the backend rejects new submissions after the deadline.
- The policy for a started-but-not-submitted attempt at deadline remains an open detail; do not invent it.

### D-41 — Removing already-reviewed Evidence
- **Decision:** A — archive/withdraw, not hard delete.
- A student may archive or withdraw Evidence from active use.
- Preserve reviews, versions, and audit history.
- Archived/withdrawn Evidence is excluded from active/public use.
- Account deletion and legal retention rules in D-04/D-05 remain applicable.

### D-42 — User reports and moderation
- **Decision:** A — full Reports workflow in MVP.
- Users can report Public Profiles, Evidence, Mentor Replies, and published content (Roadmaps, Rubrics, Missions, Simulations).
- A reason is mandatory.
- Reports have workflow states and history.
- Admin reviews reports and may dismiss them or take an appropriate action, including hiding content.
- Audit administrative actions.
- Protect private resources: report access and evidence must not reveal content to unauthorized reporters/reviewers.
- Add abuse prevention/rate limits for report creation.

### D-43 — Content version pinning
- **Decision:** A — pin a user attempt to the content version it started with.
- Each Mission attempt/Submission is associated with the content version used at start.
- Preserve the Rubric/version and evaluation criteria used for that Submission.
- Publishing a new version does not alter existing attempts.
- New attempts use the latest published version.
- Published versions are immutable.

### D-44 — CMS publishing approval
- **Decision:** A — one authorized Admin can publish.
- No second-Admin approval is required in MVP.
- Validate content before publication.
- Preserve immutable published versions.
- Audit create, update, publish, and archive actions.

## 8. Mentor approval and capacity

### D-45 — Mentor approval
- **Decision:** A — manual Admin approval.
- A user submits a Mentor Application.
- The application enters Pending state.
- Admin approves or rejects with a recorded reason.
- A user cannot receive bookings before approval.
- Mentor approval does not automatically grant Reviewer; see D-03.

### D-46 — Active booking cap per Mentor
- **Decision:** A — no global cap.
- No maximum number of upcoming/active bookings per Mentor.
- Availability and overlap constraints remain authoritative.
- Apply rate limits against abuse.

### D-47 — No-show report deadline
- **Decision:** A — 24 hours after the scheduled session time.
- A participant may report the other participant as a no-show within 24 hours of the scheduled session time.
- After the window, the report action is closed.
- No automatic penalty; repeated cases go to Admin review.
- This reporting deadline is separate from the D-38 completion objection window.

## 9. Open configuration and policy details (not additional product questions)

These are intentionally not decided yet. Do not block implementation of unrelated work:
- Audit-log retention duration and archival mechanism.
- Weekly Digest weekday, send time, timezone handling, and default opt-in/opt-out.
- Exact allowed session duration list.
- Exact retention categories for anonymized review/achievement records after account purge.
- Definition of a material disagreement between Reviewers.
- Mission deadline behavior for attempts started before the deadline.
- Evidence upload/export file-type and size limits.
- Exact report reason taxonomy and Admin moderation action matrix.
- Last-Admin recovery procedure.
- Production provider health-check and deployment runbook details.

## 10. Conflict resolution

When sources disagree:
1. This register governs the 47 approved product/business decisions.
2. `docs/product/MVP-SCOPE.md` must be updated to reflect the approved MVP boundary.
3. FRD v0.2 remains the source of broader product requirements, except where an explicit MVP decision defers or changes a requirement.
4. Backend system design and API contract must be updated to express the selected behavior.
5. Current code and tests establish implementation status, not product intent.
6. Old audits/progress snapshots are historical evidence only; revalidate against current code before acting.
