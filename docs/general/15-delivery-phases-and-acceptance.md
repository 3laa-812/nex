# 15 — Delivery phases and acceptance plan

## Phase 0 — Foundation and security

**Deliverables**
- Protected route-group layouts and server-side session/role/permission checks.
- Real auth provider and BFF cookie lifecycle.
- Generated API client wired through BFF.
- Shared loading/error/empty/forbidden patterns.
- Localization and design-system quality gates.
- Permission matrix and route map.

**Exit criteria**
- Sign-in, refresh, logout and redirect work end-to-end.
- Tokens never enter browser JS.
- Unauthorized roles cannot access protected APIs or pages.
- Arabic/English, RTL/LTR and light/dark smoke tests pass.

## Phase 1 — Student activation

**Deliverables**
- Onboarding and student profile.
- Track/role selection.
- Student dashboard.
- Roadmap list/detail/topic progress.
- Skill state and gap report.

**Exit criteria**
- New student can onboard and see a real next step.
- Progress persists after reload.
- Draft roadmaps are never visible to students.
- Empty states are meaningful.

## Phase 2 — Simulation and career fit

**Deliverables**
- Simulation catalogue, intro, run and result.
- Resume interrupted run.
- Reflection persistence.
- Career-fit explanation and source separation.

**Exit criteria**
- One seeded simulation can be completed end-to-end.
- Duplicate step retries do not corrupt scores.
- Results do not overclaim assessment validity.

## Phase 3 — Mission-to-proof loop

**Deliverables**
- Mission catalogue/detail.
- Individual/team enrollment.
- Team management.
- Upload flow and submission workspace.
- Process log, submit, review status and resubmit.

**Exit criteria**
- Student can submit a complete mission with required artifacts.
- Upload failures recover.
- Team capacity/permissions hold under concurrent requests.
- Previous attempts and feedback remain available.

## Phase 4 — Verification and evidence

**Deliverables**
- Reviewer queue and review workspace.
- Reviewer settings/capacity.
- Evidence profile and visibility.
- Public profile page.

**Exit criteria**
- Reviewer completes rubric review and student sees actionable result.
- Verified status is derived only from server review.
- Public visibility is opt-in and revocation works.
- Private fields cannot leak through public endpoint.

## Phase 5 — Mentoring and rooms

**Deliverables**
- Mentor discovery and profile.
- Availability and time off.
- Booking lifecycle and session workspace.
- Real meeting integration or honest pending state.
- Room directory/detail, REST history and websocket messaging.

**Exit criteria**
- No double-booking; holds expire correctly.
- Student and mentor see appropriate notes/actions.
- Room history recovers after reconnect.
- Moderation and privacy basics exist before broad public release.

## Phase 6 — Admin and operational hardening

**Deliverables**
- Admin overview.
- Mentor application decisions.
- Track/skill/role catalogue.
- Roadmap/rubric/mission operations.
- Quality flags.
- Audit and operational monitoring.

**Exit criteria**
- Content can be created, reviewed and published without direct DB edits.
- Published snapshots are immutable.
- Admin actions are permission-checked and audited.

## Definition of done for every screen

- [ ] User goal and permission are documented.
- [ ] Route and navigation are wired.
- [ ] Real API integration through BFF; no production mock arrays.
- [ ] Loading, empty, error, forbidden, stale and success states.
- [ ] Field validation and mutation feedback.
- [ ] Arabic and English translations complete.
- [ ] RTL/LTR, light/dark and mobile verified.
- [ ] Keyboard and screen-reader behavior verified.
- [ ] Unit/integration/E2E coverage added.
- [ ] Analytics events are privacy-safe.
- [ ] Backend endpoint has auth, validation, persistence, migration and tests.
- [ ] No false trust/verification/career-fit claims.

## Recommended execution order

Work in vertical slices, not horizontal UI-only batches:
1. Auth + protected shell.
2. Student dashboard + onboarding.
3. Roadmap and progress.
4. Simulation run/result.
5. Mission enrollment + submission.
6. Reviewer queue + verdict.
7. Evidence profile + visibility.
8. Mentoring.
9. Rooms.
10. Admin operations.

Keep one canonical task per screen/endpoint and link tasks to this specification pack.
