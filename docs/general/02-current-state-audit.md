# 02 — Current repository implementation audit

**Baseline:** `main` as inspected on 2026-12-23. Re-check before implementation because the branch may move.

## 1. Repository architecture

- `backend/`: Go modular monolith; API, worker, websocket service, migrations and seed data.
- `frontend/`: Next.js 16 App Router, React 19, TypeScript, Tailwind 4, next-intl.
- `deploy/`: local Docker services (Postgres, Redis, SeaweedFS S3, Mailpit; NATS is marked optional in the README).
- `backend/api/openapi.yaml`: central API contract and generated types.
- `frontend/src/shared/api/client.ts`: BFF/client boundary.
- `frontend/src/proxy.ts`: Next 16 proxy entry point.
- Frontend feature layering is documented in `frontend/AGENTS.md`.

## 2. Frontend reality

Observed route pages:
- `src/app/[locale]/(public)/page.tsx`: working localized landing page with CTA and design-system link.
- `src/app/[locale]/(auth)/sign-in/page.tsx`: heading shell only; comment explicitly says auth form/BFF integration is TODO.
- `src/app/[locale]/(student)/home/page.tsx`: placeholder `/home`.
- `src/app/[locale]/(mentor)/mentor/page.tsx`: placeholder `/mentor`.
- `src/app/[locale]/(admin)/admin/page.tsx`: placeholder `/admin`.
- `src/app/[locale]/(public)/design-system/page.tsx`: visual reference route.

The three dashboard routes explicitly note that server-side session and role checks still need to be added. The route shells are not evidence that dashboards are implemented. No complete feature-screen suite was observed in the current route inventory.

## 3. Backend capabilities visible in contract and source

The OpenAPI contract includes operations for:
- auth/session, `/me`, student/mentor profiles, mentor applications;
- tracks, skills, job roles, roadmaps, progress, activity, advisor recommendations;
- dashboard, skill state, gap report;
- simulations, runs, steps, career fit;
- missions, enrollments, teams, uploads, submissions, process logs;
- evidence, profile visibility, public profiles;
- reviews, reviewer queue, reviewer settings;
- mentor discovery, availability, bookings, briefs, notes, action items, feedback;
- rooms, membership, messages.

Database migrations exist for catalog, simulation, mission, verification, mentoring, and rooms, among others. Seed code includes tracks, skills, roles, roadmaps, rubrics, one simulation, and a pilot mission set (six mission seeds are visible in `missions.go`).

## 4. Confirmed implementation cautions

- Identity provider `Noop.Verify` returns an error when no provider is configured. A working sign-in requires a real configured provider; the existence of `/v1/auth/exchange` alone is insufficient.
- Learning advisor recommendations are explicitly a rules-based placeholder returning an empty list until catalog integration is completed.
- Mentor discovery provider in API wiring returns an empty list.
- Meeting provider returns `https://meet.example.com/<booking-id>`; this is a placeholder and must not be presented as a production meeting link.
- Several backend domains and persistence schemas are present, but each workflow still needs handler/service/repository/authorization/test verification.
- The old `.perch/context-brief.md` is not a source of truth for current status; compare it with live code and OpenAPI.

## 5. What this means for planning

Prioritize:
1. Security and authentication foundation.
2. BFF + generated API client.
3. Student core loop screens.
4. Submission/review workflow.
5. Evidence profile.
6. Mentor and rooms.
7. Admin content operations.
8. Production integrations and operational hardening.

Do not build a polished frontend against fake local arrays if a real API contract exists. If an endpoint is a stub, record it as a backend dependency and expose an honest empty/unavailable state.

## 6. Audit checklist for each feature

Before marking a feature “implemented”, trace:
- route and layout;
- frontend feature component/hooks;
- BFF route;
- generated OpenAPI request/response type;
- backend router registration;
- handler authorization and validation;
- app service/domain rules;
- repository and migration;
- tests (unit, integration, E2E);
- analytics/events and localization.
