# NEX — Screen-by-screen implementation specification

**Target:** `3laa-812/nex`  
**Baseline inspected:** GitHub `main`, 23 December 2026  
**Product reference:** Career Proof Network — Mentoring, Proof & Opportunities v0.2 (Notion FRD)  
**Purpose:** Convert the current repository and FRD into an actionable, incremental implementation plan.

## How to use this pack

Read in this order:

1. `01-product-scope-and-decisions.md`
2. `02-current-state-audit.md`
3. `03-architecture-and-implementation-rules.md`
4. `04-route-and-screen-inventory.md`
5. `05-auth-onboarding-and-account.md`
6. `06-student-dashboard-and-learning.md`
7. `07-simulation-and-career-fit.md`
8. `08-missions-teams-and-submissions.md`
9. `09-verification-and-reviewer-workspace.md`
10. `10-evidence-profile-and-public-profile.md`
11. `11-mentoring-workspace.md`
12. `12-study-rooms-and-realtime.md`
13. `13-admin-and-content-operations.md`
14. `14-api-contract-and-backend-gaps.md`
15. `15-delivery-phases-and-acceptance.md`

The documents are intentionally small enough to assign individually. The route inventory is the source of truth for page coverage; feature specs define behavior and acceptance criteria.

## Evidence labels

- **Implemented:** observed in the current repository as code/contract.
- **Partial:** some backend/domain/API support exists, but the frontend or integration is incomplete.
- **Stub:** route, adapter, or endpoint exists but returns placeholder behavior or is not connected to a real provider.
- **Planned:** required by the FRD/product direction but not observed as a usable screen.

Do not interpret an OpenAPI operation as proof that the user-facing workflow is complete. Verify the handler, service, repository, persistence, authorization, and UI before marking a task done.

## Repository facts used

- Go modular monolith under `backend/`; Next.js App Router frontend under `frontend/`.
- `backend/api/openapi.yaml` is the API contract.
- Frontend route groups are `public`, `auth`, `student`, `mentor`, and `admin`.
- Frontend rules: `frontend/AGENTS.md`; visual rules: `frontend/DESIGN.md`.
- The root `docs/` directory currently contains `AGENT_BACKEND_PROMPT.md`, `VERSIONS.md`, and `adr/0001-monorepo.md`; it does not contain a complete screen specification.
- Current user-facing frontend route implementations are minimal: landing page, sign-in shell, and placeholder `/home`, `/mentor`, `/admin`; a design-system reference route also exists.
- Backend has substantial domain, migration, and API-contract coverage for catalog/roadmaps, learning, simulations, missions/submissions, verification, evidence, mentoring, and rooms. Several integrations remain stubs.

## Completion definition

A feature is not complete until:
- the route is protected correctly and role-aware;
- loading, empty, error, success, and permission-denied states exist;
- all text is localized in Arabic and English;
- RTL/LTR and light/dark are checked;
- the frontend uses the BFF only;
- API behavior is contract-tested and backed by persistence;
- critical flows have integration/E2E tests;
- no trust badge, score, verification, or career-fit claim is fabricated.
