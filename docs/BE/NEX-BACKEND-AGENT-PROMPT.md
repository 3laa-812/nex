# Agent Task — Reconcile and Complete NEX Backend for the Approved MVP

You are working in `https://github.com/3laa-812/nex`.

## Read these sources first

Read the complete contents of:
1. `docs/product/NEX-BACKEND-DECISIONS-REGISTER.md`
2. `docs/product/MVP-SCOPE.md`
3. `docs/adr/FRD.md`
4. `docs/BE/01-architecture.md`
5. `docs/BE/03-database.md`
6. `docs/BE/04-api-contract.md`
7. `docs/BE/05-domain-rules.md`
8. `docs/BE/06-events-and-jobs.md`
9. `docs/BE/implementation-plan-remaining.md`
10. `docs/BE/MVP-production-readiness.md`
11. `docs/BE/PROGRESS.md`
12. `backend/docs/OPEN-QUESTIONS.md`
13. `docs/release/MVP-PHASE-0-BACKEND-AUDIT.md`
14. `docs/release/MVP-REQUIREMENTS-TRACEABILITY.md`

Also inspect current code, migrations, generated SQLC, OpenAPI, tests, and CI. Do not trust old audit reports without revalidating the current branch.

## Product authority

`docs/product/NEX-BACKEND-DECISIONS-REGISTER.md` contains 47 approved product/backend decisions. Treat them as authoritative. Do not ask the product owner to answer those decisions again.

If an older document conflicts:
- update the document to match the approved decision;
- record the conflict and resolution;
- do not silently choose the old behavior.

The approved MVP includes:
- Weekly Digest;
- CMS CRUD/versioning for Roadmaps, Rubrics, Missions, Simulations;
- optional Simulations (never gate Mission access);
- private-by-default Proof Profiles with selective Evidence visibility;
- up to 3 active Career Targets;
- per-Mission configurable attempt limit and optional deadline;
- immutable Mission/Rubric version pinning;
- Reports for profiles, Evidence, Mentor replies, and published content;
- manual Mentor approval, separate manual Reviewer grant;
- mentoring mutual rescheduling, late cancellation metadata, completion confirmation + 24h objection, no-show report + 24h window, student-only immutable rating, one private Mentor reply;
- multi-reviewer flow with Admin adjudication;
- no formal Evidence appeal workflow.

## Production provider contract

In staging/production, require and verify reachability/configuration for:
- PostgreSQL;
- Redis;
- JWT signing key configuration and valid key ring;
- Brevo HTTPS transactional API.

Optional:
- S3-compatible storage. Without it, uploads must be explicitly disabled.
- VAPID. Without it, Web Push is disabled.

ClamAV is mandatory whenever uploads are enabled. Fail closed: no upload may become available without a successful scan.

Do not require SMTP for production; Brevo HTTPS is the selected provider. Local development may retain SMTP if useful.

## Non-negotiable engineering constraints

1. Preserve the existing Go modular-monolith architecture and module boundaries.
2. Do not rebuild modules already implemented. Verify before coding.
3. PostgreSQL is the source of truth. Use existing SQLC conventions and transactions.
4. Business invariants belong in domain/application code and DB constraints where possible.
5. State changes and their outbox events must be committed in the same transaction.
6. Critical idempotency keys/results must commit atomically with the business effect.
7. Consumers and scheduled jobs must be idempotent and safe under retries/concurrency.
8. Published content, Evidence versions, Reviews, and audit records are immutable.
9. Private data must never leak through public APIs, caches, search indexes, notifications, exports, or logs.
10. All sensitive Admin actions require authorization, reason where specified, and append-only audit records.
11. Do not invent unresolved product policy. Use central configuration for operational defaults and document the proposed values.
12. Do not add Evidence appeals, payments, employer marketplace, company reviewers, audio/video, or recurring rooms to MVP.

## Required workflow

### Step 1 — Revalidate current repository
- Record branch, HEAD SHA, working-tree state, Go/tool versions.
- Inspect all modules and routes relevant to each decision.
- Inspect existing migrations, generated SQLC, OpenAPI, jobs, events, and tests.
- Build a decision-to-code traceability matrix:
  - Implemented;
  - Partial;
  - Missing;
  - Blocked;
  - Deferred;
  - Not applicable.
- Cite exact file paths, symbols, migrations, routes, and test names.
- Do not claim a test passed unless you ran it and captured the result.

### Step 2 — Reconcile documentation before feature code
- Update MVP-SCOPE, backend domain rules, API contract, event/job docs, open questions, progress, and traceability.
- Remove answered product questions.
- Keep only genuine technical/operational open items.
- Make the source precedence explicit: approved decision register > MVP scope > FRD (subject to explicit deferrals) > system design/API contract > code/tests > dated audits.

### Step 3 — Implement in small PR-sized slices
Follow `NEX-MASTER-BACKEND-IMPLEMENTATION-PLAN.md`:
1. Production config: Redis + Brevo required, ClamAV required with uploads, VAPID optional.
2. Admin bootstrap, role governance, suspension/reactivation.
3. Account purge, object-storage deletion, anonymized retention matrix, cross-module verified export.
4. Transactional idempotency and event correctness (`action_item.completed`).
5. Mentoring lifecycle.
6. Mission attempts/deadlines/version pinning and review governance.
7. Multi-target Career Targets/Evidence and personal Roadmap overlays.
8. CMS and Reports expansion.
9. Weekly Digest.
10. Security/operational/release verification.

Do not start every phase at once. Complete one coherent slice, tests, docs, and CI before moving on.

### Step 4 — Tests required
At minimum:
- Unit tests for every domain state transition and validation rule.
- Postgres integration tests for constraints, transactions, uniqueness, and purge.
- Redis integration tests for distributed rate limits, jobs, and realtime.
- Concurrency tests for booking/reschedule, attempt limits, idempotency, role changes, and event consumers.
- Privacy tests for public profile, per-Evidence visibility, export authorization, deletion, anonymization, and S3 object purge.
- OpenAPI lint/codegen drift and SQLC drift.
- End-to-end student journey from registration to verified/public Proof Profile, plus Mentor booking and Admin moderation/deletion flows.

If Docker/Testcontainers or provider credentials are unavailable, state exactly which checks are blocked. Never convert “not run” into “pass”.

## Critical known gaps to revalidate before coding

- Current idempotency middleware persists the completed response after the handler, not in the handler’s transaction. Critical crash window remains.
- Current API config has Redis localhost default and does not strictly require a reachable Redis connection; in-process fallback is possible.
- Current config accepts SMTP OR Brevo. Production must require Brevo HTTPS.
- Worker has module `user.purge` subscribers, but media/object-storage deletion is not included in the inspected subscriber list. Verify and implement S3 object purge.
- Existing account purge may erase records that the product owner wants retained in anonymized form. Implement category-specific delete/anonymize behavior.
- `action_item.created` producer exists. Do not duplicate it. `action_item.completed` must be added end-to-end.
- Existing JWT key-ring support is present. Do not rebuild it; add rotation tests/runbook and verify production configuration.
- Existing instant booking and overlap protection exist. Preserve them.
- Current completion service is Mentor-only and immediately marks complete; it conflicts with either-party confirmation + 24h objection.
- Current no-show service is Mentor-only; it conflicts with either-party reporting and 24h deadline.
- Existing feedback accepts participants when booking is completed; it must become student-only and wait for final completion.
- Reschedule and Mentor rating reply were not found in the inspected OpenAPI booking contract.
- Weekly Digest is marked P1/not MVP in an old events document; it is now approved MVP.
- Old CMS scope only has Roadmaps/Rubrics; add Missions/Simulations.
- Existing mission resubmit route does not by itself prove immutable versioning, attempt limit, deadline, or version pinning. Verify actual semantics.
- Existing onboarding added a single `targetRoleId`; migrate carefully to multiple active targets with a limit of 3.
- Existing report queue does not by itself prove support for every approved report target or hide/unhide action.
- Old audit/progress docs predate recent Brevo and auth/onboarding commits.

## Output expected from the agent

Before implementation:
1. A current audit report with exact HEAD SHA.
2. Updated decision register and MVP scope.
3. Decision-to-code traceability matrix.
4. Prioritized implementation plan with dependencies and acceptance criteria.
5. List of genuinely open operational defaults (not questions already answered).

After each implementation slice:
1. Code + migration + OpenAPI + generated code as applicable.
2. Unit/integration/concurrency tests.
3. Updated docs and traceability.
4. CI results and any blocked checks.
5. A short summary of what changed and what remains.

## Stop conditions

Stop and report instead of guessing if:
- A new decision conflicts with the approved register.
- A destructive migration risks existing user data.
- The retention/anonymization boundary is unclear for a data category.
- A provider cannot meet the required security/privacy behavior.
- A feature requires changing a public API incompatibly.
- An existing implementation appears to differ from the audit assumptions.

Do not declare the backend production-ready until the full release acceptance criteria pass on staging.
