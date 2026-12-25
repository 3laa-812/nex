# NEX MVP — Agreed Scope and Decisions

Reference: FRD v0.2. This file records the MVP contract used by the release
plan (`docs/BE/MVP-production-readiness.md` §2). All product decisions below
are approved by the product owner (24 December 2026).

## 1. Launch journey

The MVP supports the full loop: simulate → find gaps → do a mission → get
verified → evidence → confidence → public Proof Profile, plus mentoring with
a usable meeting link, text Study Rooms, notifications, and admin operations.

## 2. Decisions

| # | Decision | MVP choice | Status |
|---|---|---|---|
| 1 | Mentor booking confirmation | Instant confirmation. Approved mentors set weekly capacity and availability rules; overlapping slots are rejected by the database exclusion constraint and `409 slot_taken`. Both participants are notified. The mentor can update the booking state (complete, no-show, cancel). | Agreed |
| 2 | Meeting solution | External HTTPS meeting link per booking. A Jitsi-compatible link is generated from `NEX_MEETING_BASE_URL` by default; the mentor can replace it with a Google Meet link through `PUT /v1/bookings/{id}/meeting-link`. Links are validated: HTTPS only, no private or reserved hosts. A booking is cancelled if no valid link can be created. | Agreed |
| 3 | Academic course discovery | Not mandatory for first release. Academic mentor fields exist (kind, topics); the university/faculty/course catalog and course discovery are deferred. | Agreed — deferred |
| 4 | Study Rooms | Text chat, presence, goals, timers, check-ins and sessions are sufficient. | Agreed |
| 5 | LiveKit / audio / video | Deferred to post-MVP. | Deferred |
| 6 | Recurring room schedules and RSVP | Deferred; single scheduled sessions are supported. The frontend must not expose recurrence options. | Assumed — deferred |
| 7 | Minimum admin CMS | Mentor application review, roadmap and rubric CRUD/publish, report queue and resolution, feature flags, audit log. Missions and simulations are seeded through `cmd/migrate/seed` (guarded against production unless explicitly allowed). | Agreed |
| 8 | Launch notification channels | In-app and Web Push for launch. Email is sent when SMTP is configured and is required for email verification messages. | Agreed |
| 9 | Payments and employer features | Deferred to post-MVP (FR-OPP-*, paid sessions, subscriptions). | Deferred |
| 10 | Authentication providers | Google ID-token exchange plus email/password registration with email verification and password reset. Verification tokens are stored hashed, expire and are single use. Unverified accounts cannot sign in. | Agreed |

## 3. FRD requirement classification

| Area | Required for MVP | Partially required | Deferred / out of scope |
|---|---|---|---|
| Career simulation (FR-SIM) | 01, 02, 03, 04, 05, 06, 08, 09 | — | 07, 10 |
| Skill gaps (FR-GAP) | 01, 02, 03, 04, 05, 06, 07 | — | 08 |
| Missions (FR-MIS) | 01, 02, 03 (platform-authored), 04, 05, 06, 07, 08, 09, 12 | 11 | 10 |
| Verification (FR-VER) | 01 (mentor + peer), 02, 03, 04, 05, 06, 11, 12 | — | 07, 08, 09, 10; company reviewer 01 |
| Proof Profile (FR-PRF) | 01, 02, 03 | 04 | 05 |
| Opportunities (FR-OPP) | — | — | 01–08 |
| Auth and onboarding (FR-AUTH) | 01, 02, 03, 04, 05, 06 | — | 07 |
| Academic (FR-ACD) | 02 (mentor kinds), 04 (1:1 sessions), 06 (rooms by subject) | 01, 03 | 05, 07, 08 |
| Career mentoring (FR-CAR) | 01, 02, 03, 06 | — | 04, 05 |
| Roadmaps (FR-RM) | 01, 02, 03, 04, 05, 07, 08, 10, 11 | 09 (admin publish/versioning) | 06, 12, 13, 14 |
| Mentor booking (FR-MB) | 01, 03, 04, 05 | 02 | 06 |
| Sessions (FR-SES) | 01, 02, 03, 04, 05 | — | 06 |
| Rooms (FR-ROOM) | 01, 02 (focus/study), 03 (single sessions), 04, 05 (text chat + shared timer), 07, 10 | — | 02 (mock interview), 06, 08, 09 |
| Progress (FR-PRG) | 01, 02, 03, 04, 05 | — | 06, 07, 08 |

## 4. Open items for product approval

All product decisions above are approved. The remaining items are operational
configuration, not product decisions:

1. Set `NEX_GOOGLE_CLIENT_ID` for the staging and production Google OAuth clients.
2. Set `NEX_MEETING_BASE_URL` to the external meeting domain (or rely on
   mentor-provided Google Meet links).
3. Set SMTP settings (`NEX_SMTP_ADDR`, `NEX_SMTP_FROM`, credentials) for
   verification, password reset and notification email.
4. Set VAPID keys (`NEX_VAPID_PUBLIC_KEY`, `NEX_VAPID_PRIVATE_KEY`) for Web Push.
