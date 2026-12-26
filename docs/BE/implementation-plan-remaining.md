# NEX backend and production: remaining work plan

**Source:** `docs/BE/path-to-production.md` (reviewed 26 Dec 2026), `docs/BE/PROGRESS.md`,
`docs/BE/MVP-production-readiness.md`, `docs/BE/OPEN-QUESTIONS.md`.
**Baseline commit:** `4704167` (working tree may be dirty).
**Goal:** Close every launch blocker and production task so a real student can run the full
NEX loop on a deployed system.

## How to use this plan

- Work in the order of the phases. Each phase ends only when its acceptance checks pass.
- One task per PR. Keep `make check` green on a clean checkout.
- Mark tasks done in `docs/BE/PROGRESS.md` when merged.
- When a task needs a decision, stop and ask. Do not guess. See Phase 0.

## Phase 0 — Decisions needed (blockers for later phases)

Ask the product owner before coding. Record each answer in `docs/product/MVP-SCOPE.md`.

| ID | Question | Options |
|---|---|---|
| D-1 | Should erasing a reviewer delete the reviews they wrote? Students lose that feedback if yes. | Keep reviews (anonymise reviewer) |
| D-2 | FR-ADM group (suspend, warn, ban, CMS, job-requirement review) | Build now |
| D-3 | FR-NTF group (weekly summary, few tests) | Build now |
| D-4 | FR-REV group (mentor reply to rating) | Build now |
| D-5 | FR-PRG-03 milestones and badges | Build now |
| D-6 | FR-PRG-04 weekly commitment with mentor | Build now |
| D-7 | FR-PRG-05 rewards and penalties beyond streak freezes | Build now |
| D-8 | FR-RM-04 hide or add roadmap topics | Build now |
| D-9 | FR-MB-04 reschedule (cancel exists) | Build now |
| D-10 | Launch content: how many simulations and missions are enough? | More |
| D-11 | Launch locale default stays Arabic | Confirm |

Acceptance: every item above has a written answer in `MVP-SCOPE.md`.

## Phase 1 — Launch blockers (code)

Fix these before any real user signs up. Order: B1, B2, B3, B4, then B5, B6, B7.

### B1 — Bootstrap the first admin and reviewer

- Problem: the code only grants `student` and `mentor`. Review and admin routes need
  `reviewer` and `admin`. No user management endpoint exists.
- Tasks:
  - B1-1 Add a guarded bootstrap command `go run ./cmd/admin bootstrap --email=...`.
    It must refuse to run when an admin already exists, unless `--force` is passed.
  - B1-2 Add an audited admin endpoint `POST /v1/admin/users/{id}/roles` to grant or
    revoke `reviewer` (and only `reviewer`; admin grant stays bootstrap-only).
  - B1-3 Alternative: grant `reviewer` automatically when an admin approves a mentor
    application. Pick one approach and document it. (Recommended: B1-2, so approval and
    review rights stay separate.)
  - B1-4 Document the SQL fallback from `path-to-production.md` Step 4 until B1 ships.
- Acceptance: a fresh deployment can create one admin, then that admin can grant reviewer
  to a registered user. A second sign-in shows the new role.

### B2 — Forward the visitor IP through the web server

- Problem: all web users share one rate limit because the web server does not forward the
  visitor IP. The parser silently ignores `*` for `NEX_TRUSTED_PROXIES`.
- Tasks:
  - B2-1 In the web server, set `X-Forwarded-For` to the visitor IP on every API call.
  - B2-2 Set `NEX_TRUSTED_PROXIES` to the web server address ranges in staging and
    production. Never use `*`.
  - B2-3 Add a startup check that warns when `NEX_TRUSTED_PROXIES` is empty in production.
  - B2-4 Add a test that two different IPs get separate buckets.
- Acceptance: two browsers on different IPs are rate-limited independently. The staging
  guide no longer suggests `*`.

### B3 — Keep users signed in across page loads

- Problem: protected pages read only the access cookie, which expires after 15 minutes.
  Refresh happens only on `/api` calls, so opening a page redirects to sign-in.
- Tasks:
  - B3-1 Reproduce the issue first (write the steps in the PR).
  - B3-2 Refresh the session in `proxy.ts` or in the server layout session path.
  - B3-3 Add a test that a page load after 16 minutes still works.
- Acceptance: a user who stays on a page for 20 minutes is not redirected to sign-in.

### B4 — Move `/metrics` to the private ops port

- Problem: `/metrics` skips both auth and rate limiting.
- Tasks:
  - B4-1 Serve `/metrics` only on the internal listener (already used for pprof).
  - B4-2 Remove `/metrics` from the public router.
  - B4-3 Update the monitoring scrape config to use the ops port.
  - B4-4 Add a test that the public `/metrics` returns 404.
- Acceptance: `curl` to the public host on `/metrics` returns 404. The Prometheus scrape
  uses the ops port.

### B5 — Delete files when an account is erased

- Problem: database rows are erased, but uploaded files stay in storage. The sweep only
  handles unfinished uploads.
- Tasks:
  - B5-1 Add a `user.purge` consumer in the media platform that deletes every object
    owned by the user (uploads, thumbnails, snapshots).
  - B5-2 Make the consumer idempotent and retried by River.
  - B5-3 Add a test that purging a user removes all their objects.
  - B5-4 Decide and implement the reviewer-erase policy from D-1.
- Acceptance: after `user.purge`, no object remains under `u/{user}/`. Storage usage drops.

### B6 — Fix placeholder content

- Problem: 30 of 103 bilingual text pairs are identical in both languages, including all
  simulation text. Only 3 simulations exist, which is the exact minimum for a Career Fit
  report.
- Tasks:
  - B6-1 Translate the 30 identical pairs (Arabic default, English for `en`).
  - B6-2 Translate all simulation text (situations, steps, reflections).
  - B6-3 Add at least 2 more seeded simulations so the Career Fit report has margin.
  - B6-4 Add a CI check that no seeded pair has identical `ar` and `en` strings.
  - B6-5 Review seed content with a native Arabic speaker.
- Acceptance: `go run ./cmd/migrate/seed` produces fully bilingual content. The CI check
  passes.

### B7 — Prove integration and end-to-end tests

- Problem: 37 integration test files exist but were never run (Docker was down). No
  end-to-end test covers the student journey.
- Tasks:
  - B7-1 Run `go test -tags integration ./...` on a machine with Docker. Fix failures.
  - B7-2 Add one end-to-end test: sign-up to public profile with a reviewed mission.
  - B7-3 Add a CI job that runs integration tests on every PR (with a Postgres service).
  - B7-4 Record the run result in `PROGRESS.md`.
- Acceptance: integration suite green in CI. The end-to-end test passes.

## Phase 2 — Backend completeness

### C1 — Missing event schemas and consumers

- C1-1 Add JSON schema files for `booking.held` and `action_item.completed`.
- C1-2 Call `Registry.Missing()` at worker startup and fail fast if anything is missing.
- C1-3 Implement the `action_item.created` producer or remove the dormant consumer.
- C1-4 Add a `user.purge` consumer for every module (catalog, learning, sim, mission,
  verify, evidence, mentoring, rooms, notify, search, admin). Identity already anonymises.
- C1-5 Make each purge consumer idempotent and retried by River.
- Acceptance: `Registry.Missing()` returns empty at startup. Purging a user leaves no
  personal data outside approved retention.

### C2 — Search module hardening

- C2-1 Move search SQL into a sqlc config and queries (remove raw pgx).
- C2-2 Add an integration test for search.
- C2-3 Add query comments on the 41 `CREATE INDEX` statements that lack them.
- C2-4 Review the 38 foreign-key columns that need indexes.
- Acceptance: `sqlc generate` covers search. The search integration test passes.

### C3 — Rate limiting and abuse prevention

- C3-1 Mount per-action rate limits, not only global IP and `/v1/auth/*`.
- C3-2 Add per-account limits for sensitive actions (booking, submission, review).
- C3-3 Add per-IP limits for unauthenticated actions (register, login, refresh).
- C3-4 Add upload, room-message, booking and verification submission limits.
- C3-5 Add limits for expensive search queries.
- C3-6 Test distributed limits across two API replicas with Redis.
- Acceptance: a load test shows limits hold across replicas.

### C4 — JWT key rotation

- C5-1 Support more than one signing key in JWKS.
- C5-2 Add a documented rotation procedure (new key, overlap window, old key removal).
- C5-3 Add a test that tokens signed by the old key still verify during the overlap.
- Acceptance: a key rotation can be done without signing users out.

### C5 — Email templates in Arabic

- C6-1 Translate identity email templates (verify, reset, booking) into Arabic.
- C6-2 Default to Arabic; use English when the user locale is `en`.
- C6-3 Add tests for both locales.
- Acceptance: a user with Arabic locale receives Arabic email.

### C6 — Idempotency transaction safety

- C7-1 Revisit storing the idempotency key inside the handler transaction (Q5).
- C7-2 Apply it first to booking and payment-class routes.
- Acceptance: a crash between effect and key write no longer replays a create.

### C7 — FRD gap items (only those approved in Phase 0)

For each item approved as "build now", create a sub-plan with migration, domain, app,
adapter, tests. For each deferred item, add a written note to `MVP-SCOPE.md`.

- C8-1 FR-ADM-02 suspend, warn, ban (if approved).
- C8-2 FR-ADM-09 CMS for simulations, missions, skills (if approved; note that
  MVP scope decision 7 already limits CMS to roadmaps and rubrics).
- C8-3 FR-ADM-13 review of job requirements (if approved).
- C8-4 FR-PRG-03 milestones and badges (if approved).
- C8-5 FR-PRG-04 weekly commitment with mentor (if approved).
- C8-6 FR-PRG-05 rewards and penalties (if approved; streak freezes already exist).
- C8-7 FR-RM-04 hide or add roadmap topics (if approved).
- C8-8 FR-MB-04 reschedule (if approved; cancel exists with 24-hour window).
- C8-9 FR-REV-01 mentor reply to a rating (if approved).

## Phase 3 — M14 hardening

### H1 — Load tests

- H1-1 Define expected pilot traffic and request mix.
- H1-2 Write k6 scripts for auth, roadmap reads, simulation submit, mission discovery,
  evidence submit, review submit, mentor search, booking, room messaging.
- H1-3 Run and record p50/p95/p99. Target: read p95 under 200 ms, write p95 under 400 ms.
- H1-4 Fix bottlenecks and re-run.

### H2 — Profiling and PGO

- H2-1 Profile CPU and memory under load.
- H2-2 Enable PGO in the build if it helps.
- H2-3 Record the result.

### H3 — Benchmark gate

- H3-1 Add a benchmark job to CI that fails on regression beyond a threshold.

### H4 — Observability completion

- H4-1 Add error tracking.
- H4-2 Verify alerts with a controlled failure.
- H4-3 Finish the Grafana dashboards.

### H5 — Security review

- H5-1 Run govulncheck and fix findings.
- H5-2 Review security headers and CORS.
- H5-3 Review secret handling.
- H5-4 Run an independent review if budget allows.

### H6 — Backups and restore drill

- H6-1 Enable automated backups and point-in-time recovery.
- H6-2 Restore into an isolated environment and time it.
- H6-3 Document RPO and RTO. Target: RPO 5 minutes, RTO 30 minutes.

### H7 — Game day

- H7-1 Run the game-day playbook (flood outbox, restart services).
- H7-2 Write findings and fixes.

### H8 — Documentation sweep

- H8-1 Update `OPEN-QUESTIONS.md` with final decisions.
- H8-2 Fill the runbooks in `backend/docs/runbooks`.
- H8-3 Update `AGENT_BACKEND_PROMPT.md` if error codes changed.

## Done criteria

NEX is ready for its first production MVP release only when:

1. All launch blockers (B1 to B7) are closed.
2. All approved backend completeness items (C1 to C8) are closed.
3. M14 hardening (H1 to H8) is closed or has a written deferral.
4. Integration and end-to-end tests pass (T1, T2).
5. Staging release passes (R1).
6. Production smoke tests pass (R2).
7. A responsible team member approves the launch.

Do not measure readiness by the number of checked boxes. Measure it by whether a real
student can complete the full NEX career-proof journey and whether the team can operate,
monitor, recover and maintain the platform.