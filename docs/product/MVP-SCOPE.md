# NEX MVP — Agreed Scope and Decisions

Reference: FRD v0.2 and `docs/product/NEX-BACKEND-DECISIONS-REGISTER.md`.

## Source precedence

When documents disagree, resolve in this order:
1. `docs/product/NEX-BACKEND-DECISIONS-REGISTER.md` (47 approved decisions, D-01…D-47)
2. This file (`docs/product/MVP-SCOPE.md`)
3. `docs/adr/FRD.md` (except requirements explicitly deferred or changed here)
4. System design and API contract (`docs/BE/*`, `backend/api/openapi.yaml`)
5. Current code and tests (implementation status, not product intent)
6. Dated audits and progress snapshots (historical evidence only)

## 1. Launch journey

The MVP supports the full loop: optional career simulation → find gaps → do a mission → get verified → immutable Evidence → confidence → private-by-default Proof Profile with selective Evidence visibility, plus mentoring (instant booking, mutual rescheduling, late cancellation metadata, completion confirmation + 24h objection, no-show report + 24h deadline, student-only immutable rating, one private Mentor reply), text Study Rooms, Weekly Digest, notifications, Reports moderation, and full Admin CMS.

## 2. Approved decisions summary (D-01…D-47)

| Area | Decisions | Approved MVP choice |
|---|---|---|
| Admin bootstrap & roles | D-01, D-02, D-03, D-06 | Guarded CLI first-Admin bootstrap (verified account, refuses when an Admin exists, audited). Admin-managed API for Admin/Reviewer grant & revoke with mandatory reason, no self-escalation, last-Admin protection, session revocation, append-only audit. Manual Reviewer grant separate from Mentor approval. Admin suspension/reactivation with reason, session revocation, audit. |
| Account lifecycle & privacy | D-04, D-05, D-16, D-17, D-27, D-28 | Immediate deactivation + 30-day recovery grace + final purge. Retain only necessary records after irreversible anonymization (category-based matrix) + S3 object-storage deletion. Cross-module ZIP export (JSON/CSV + permitted files), re-verification before download, 24h expiry, integrity check, audit, rate limit. Append-only audit log. One account per verified normalized email. Editable ordinary profile fields; system fields protected. |
| Events, Digest, Roadmaps, Profiles | D-07, D-08, D-09, D-10, D-11, D-12, D-13, D-14 | `action_item.completed` end-to-end. One private participant-only Mentor reply to rating. **Weekly Digest included in MVP** (AR/EN, preferences, unsubscribe, idempotent per user/week). Immutable published Roadmaps + personal overlays (student add/hide topics, Mentor suggestions, history). **Simulations optional** (never gate Missions). **Proof Profile private by default**, opt-in sharing, per-Evidence visibility, immediate hide. Career Target changes preserve history & Evidence. **Comprehensive Admin CMS** for Roadmaps, Rubrics, Missions, and Simulations (Draft/Published/Archived, immutable versions, single-Admin publish, audited). |
| Production providers & platform | D-15, D-18 | Staging/production **require** reachable PostgreSQL, Redis (no silent in-memory fallback), JWT signing key config, and **Brevo HTTPS** transactional API (SMTP is not required in prod; may remain for local dev). S3 is optional (absent disables uploads explicitly). **ClamAV is mandatory whenever uploads are enabled** (fail closed). VAPID is optional (absent disables Web Push explicitly). Critical idempotency keys/results commit **atomically in the same DB transaction** as the business effect. |
| Mentoring lifecycle | D-19…D-26, D-38, D-45, D-46, D-47 | Manual Admin Mentor approval/rejection with reason (separate from Reviewer). Instant booking confirmation with DB overlap constraint; **no global active booking cap** (availability + overlap + rate limits). System-defined fixed session durations. Mutual-consent rescheduling (pending/accepted/rejected/expired; atomic re-check on accept; original remains confirmed until accepted). Cancel any time; mark `<24h` as `late_cancellation` (no auto penalty). Either party confirms completion → **24h objection window** → auto-finalize or Admin resolution. Either party reports no-show within **24h after scheduled time** (no auto penalty; Admin reviews repeats). **Student-only, immutable, once-per-booking rating** (1–5) after final completion. One private Mentor reply (D-08). |
| Career Targets & Evidence reuse | D-29, D-30, D-31 | Multiple active Career Targets per student, **max 3** (centrally configurable). Each target has independent Gap Report, Roadmap, progress, history. One Evidence item can link to multiple targets without duplicating the file; independent evaluation per target. |
| Evidence review & Missions | D-32…D-37, D-39…D-41, D-43, D-44 | Per-Mission Admin-configured attempt limit (unlimited supported), concurrency-safe. Optional per-Mission deadline. Pin Mission and Rubric versions at attempt start. Immutable resubmission versions preserving prior Reviews. Archive/withdraw reviewed Evidence (not hard delete). Admin manual Reviewer reassignment with reason/history. COI prevention (self / Mentor relationship) with audited Admin override. One Reviewer default; optional blind second independent review; Admin final adjudication with deviation audit. **No formal Evidence appeal workflow in MVP.** Single authorized Admin can publish CMS content. |
| Reports & moderation | D-42 | Full Reports workflow targeting Public Profiles, Evidence, Mentor Replies, and published content (Roadmaps, Rubrics, Missions, Simulations). Mandatory reason, workflow states/history, hide/unhide actions, privacy protection, rate limits, audited. |

## 3. Explicitly deferred / out of scope for MVP

- Formal Evidence appeal workflow (D-37)
- Payments and subscriptions (FR-OPP-*, paid sessions)
- Employer / recruiter / opportunity marketplace (FR-OPP-01…08)
- Company Reviewer workflow
- LiveKit / audio / video
- Recurring Study Room schedules and RSVP
- Academic university/faculty/course discovery catalog

## 4. Open operational configuration (not product blockers)

1. Weekly Digest weekday, send time, timezone handling, and default subscription state.
2. Audit-log retention duration and archival mechanism.
3. Exact allowed session duration list (current code supports 30/45/60 minutes as operational default).
4. Exact definition/threshold of material disagreement between Reviewers.
5. Mission deadline behavior for attempts started before the deadline.
6. Evidence upload/export file-type and size limits.
7. Exact report reason taxonomy and Admin moderation action matrix.
8. Last-Admin emergency recovery runbook.
9. Staging/production provider secrets (`NEX_DATABASE_URL`, `NEX_REDIS_URL`, `NEX_AUTH_*`, `NEX_BREVO_API_KEY`, `NEX_SMTP_FROM`, `NEX_GOOGLE_CLIENT_ID`, optional `NEX_S3_*` + mandatory `NEX_CLAMAV_ADDR`, optional `NEX_VAPID_*`).
