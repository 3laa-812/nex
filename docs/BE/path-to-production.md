# NEX backend status and path to production

Reviewed 26 December 2026 at commit `4704167`.

## Verdict

The backend MVP is broadly built, but it is **not ready for production**. The main loop (submit, review, evidence, profile) cannot run on a fresh deployment because nothing grants the reviewer role. The web app covers only sign-in, account settings and a few dashboards, so students cannot yet use most of the backend.

## What was checked

- **Read:** the release, scope, audit and deployment docs, the FRD requirement list, and the code behind each blocker below. Module completeness also relies on the repo’s traceability matrix, which I spot-checked and did not re-verify line by line.
- **Ran:** OpenAPI lint passes (139 operation IDs). On a copy of the frontend, on Node 22 instead of the required 26: API types match, lint, type check, 9 tests and build all pass.
- **Not run:** Go build, Go tests and integration tests, because the Go module proxy and Docker Hub are blocked in my workspace. GitHub Actions results could not be read either. Check that the latest backend run is green.
- **Not read:** the four external design artifacts linked in the README. The design comparison uses the copies and prompts in the repo.

## Module status

| Module | Status | Still open |
| --- | --- | --- |
| Platform (idempotency, outbox, jobs, flags, rate limit, media) | Built | Rate limits break behind the web server; metrics are public |
| Identity | Built | Admin and reviewer roles are never granted; no user management endpoint |
| Catalog | Built | No CMS for tracks, skills, job requirements, simulations or missions |
| Learning | Partial | No badges, weekly commitment or topic customisation |
| Simulation | Built | Only 3 seeded simulations |
| Missions | Built | No similarity check (P1) |
| Verify | Built, unusable as deployed | Reviewer role; no appeals (P1); no calibration (P1) |
| Evidence and Proof Profile | Built | No PDF export (P1) |
| Mentoring | Mostly built | No reschedule; no mentor reply to ratings |
| Rooms and WebSocket | Text MVP built | No recurring schedules, audio or video |
| Notifications and sync | Built | No weekly summary; few tests |
| Search | Built | Hand-written SQL, no integration test |
| Admin | Partial | Suspension only through a report |
| Payments, employer | Empty | Deferred on purpose |

“Built” means the code and endpoints exist, not that they were proven by a test run.

## Launch blockers

Fix these before any real user signs up.

1. **No way to get a reviewer or admin.** The code only ever grants `student` and `mentor`. Review routes require `reviewer`, admin routes require `admin`. So submissions are never reviewed, no evidence is created, and no mentor can be approved. Fix: a guarded bootstrap command for the first admin, plus an audited admin endpoint to grant reviewer (or grant it on mentor approval).
2. **All web users share one rate limit.** The web server calls the API without forwarding the visitor’s IP. With the example settings the whole platform gets 20 auth calls a minute (login, register, refresh) and 600 API calls a minute. Fix: forward `X-Forwarded-For` from the web server and set `NEX_TRUSTED_PROXIES` to its address ranges. A value of `*`, which the Railway guide suggests, is silently ignored by the parser.
3. **Users appear signed out after 15 minutes.** Protected pages read only the access cookie, which expires then. Refresh happens only on calls through `/api`, so opening a page redirects to sign-in. Found by reading the code; reproduce it first. Fix: refresh in `proxy.ts` or in the server layouts’ session path.
4. **`/metrics` is public on the API.** It skips both auth and rate limiting. Move it to the private ops port.
5. **Deleted accounts keep their uploaded files.** Every module now erases database rows, but I found no step that deletes the user’s files from storage. The sweep only handles unfinished uploads. Also check that erasing a reviewer should really delete the reviews they wrote, since students lose that feedback.
6. **Content is placeholder.** 30 of the 103 bilingual text pairs in the seed have the same string in both languages, including all the simulation text, so Arabic users see English. Three simulations is the exact minimum for a Career Fit report.
7. **Integration and end-to-end tests are unproven.** 37 integration test files exist and CI is set up to run them. There are no end-to-end tests for the student journeys, and the only browser test covers the landing page.

## Gaps against the FRD

### P0 items missing or partial that the scope file does not defer

| Requirement | Gap |
| --- | --- |
| FR-ADM-02 suspend, warn, ban users | Only suspension through a report |
| FR-ADM-09 CMS for simulations, missions, skills | Only roadmaps and rubrics; scope decision 7 covers missions and simulations |
| FR-ADM-13 review of job requirements | Table exists, no admin endpoint found |
| FR-PRG-03 milestones and badges | Not found |
| FR-PRG-04 weekly commitment with mentor | Not found |
| FR-PRG-05 rewards and penalties | Streaks with automatic freezes only |
| FR-RM-04 hide or add roadmap topics | Not found |
| FR-MB-04 reschedule | Cancel exists with a 24-hour window; no reschedule |
| FR-REV-01 mentor can reply to a rating | Feedback exists, reply not found |

The scope file does not classify the FR-ADM, FR-NTF or FR-REV groups at all, and the traceability matrix has no rows for them. Decide each item: build it or defer it in writing.

### Deferred on purpose

- Academic course catalogue and course requests (FR-ACD-01, 03), although they are P0 in the FRD.
- Recurring rooms with RSVP (FR-ROOM-03) and audio or video (part of FR-ROOM-05), also P0.
- Payments, employer and opportunity features.

## Frontend against the plan

- **Pages that exist:** landing, design system, sign-in, verify email, reset password, student home, settings, mentor page and admin page. All have Arabic and English messages (113 keys).
- **Missing screens:** onboarding, tracks and roadmaps, simulations, gap report, missions and uploads, review workspace, evidence and public profile, mentor booking, rooms, notifications and most of admin.
- **Missing plumbing:** realtime client, offline sync, security headers such as CSP, and a deployment configuration.

This is the largest remaining piece of work.

## How the docs differ from the code

- The Phase 0 audit is out of date. Since it was written, event schemas, purge handlers, the startup check for unconsumed events, per-route rate limits, JWT key rotation support and stricter production config were added.
- The error codes differ from the agent prompt on purpose (`version_conflict`, `sync_expired`); see `backend/docs/OPEN-QUESTIONS.md`. The frontend prompt still lists the old ones.
- Idempotency keys are saved after the handler’s transaction, not inside it, so a crash in between can replay one create.

## Path to production

### Step 1: fix the code

Blockers 1 to 4, then 5 and 6. Add one end-to-end test that goes from sign-up to a public profile with a reviewed mission. Decide the unclassified FRD items.

### Step 2: decide the launch slice

Either build the frontend screens for the full loop first, or run a closed pilot with fewer features. A public launch today would show users a mostly empty app.

### Step 3: create staging

The repo already has a Railway guide (`deploy/railway/README.md`).

| Piece | What you need |
| --- | --- |
| API, WebSocket, worker | Three services from `backend/Dockerfile` with `BINARY=api`, `ws`, `worker` |
| Migrations | A one-off job with `BINARY=migrate`, command `up`, run before the services |
| Database | PostgreSQL with backups. CI and local use version 19; confirm your host offers it |
| Redis | Needed for realtime and shared rate limits |
| Storage | S3-compatible bucket with CORS for your web origin |
| Virus scan | ClamAV, mandatory once storage is configured |
| Email | Brevo API key, or SMTP where the host allows it |
| Sign-in | A Google OAuth client for each environment |
| Web app | A Node 26 host with `NEX_API_URL`. No config for it exists yet |

Generate a separate signing key per environment:

```
openssl genpkey -algorithm ed25519 -out nex_auth_key.pem
```

Put its contents in `NEX_AUTH_PRIVATE_KEY_PEM`. Start from `backend/.env.staging.example`. Set VAPID keys too, or Web Push stays off without an error.

### Step 4: load content and create the first accounts

The Docker build has no seed image, so run the seed from a trusted machine with the environment’s variables: `go run ./cmd/migrate/seed`. Production also needs `NEX_SEED_ALLOW_PRODUCTION=true`.

Until blocker 1 is fixed, roles can only be added by SQL after the person has registered:

```sql
INSERT INTO identity.user_roles (user_id, role)
SELECT id, 'admin' FROM identity.users WHERE email = 'you@example.com';
```

Repeat with `'reviewer'`, then sign out and in again. Each reviewer must also save their skills and weekly capacity through `PUT /v1/me/reviewer-settings`.

### Step 5: prove it, then release

- `/readyz` is healthy on the API and WebSocket services.
- The full student journey works on a phone, in Arabic.
- A database backup has been restored once.
- Alerts from `deploy/monitoring` reach a person.
- A rollback to the previous image has been tried, using the runbooks in `backend/docs/runbooks`.
- Account deletion and export work across modules.
- A privacy policy and data retention periods have been reviewed for Egypt.

Then open it to a small pilot group before anyone else.
