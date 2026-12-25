# 14 — API contract and backend gap register

The following operations were observed in `backend/api/openapi.yaml` during the repository review. Re-check the live contract before implementation and use generated types.

## 1. Contract endpoint map

| Capability | Operations observed |
|---|---|
| Health/auth | `/healthz`, `/readyz`, `/v1/ping`, JWKS, auth exchange/refresh/logout |
| Identity/profile | `/v1/me`, `/v1/me/bootstrap`, student/mentor profiles, mentor applications |
| Catalog | tracks, skills, job roles, roadmaps; admin roadmaps and rubrics |
| Learning | roadmap progress, activity, advisor recommendations, dashboard, skill state, gap report |
| Simulation | simulations, runs, run detail, run steps, career fit |
| Mission | missions, mission detail, enrollments, teams, team join/leave |
| Upload/submission | upload presign/complete, submissions, resubmit, process log |
| Evidence | `/v1/me/evidence`, profile visibility, public profiles |
| Verification | submission reviews, reviewer queue/assignment detail/settings |
| Mentoring | mentors, availability, bookings, brief, cancel/complete/no-show, notes, action items, feedback |
| Rooms | room list/create/detail/join/messages/leave |
| Realtime ticket | `/v1/ws/ticket` |

## 2. Confirmed gaps/placeholders from source inspection

| Area | Observed status | Required action |
|---|---|---|
| Identity provider | `Noop.Verify` rejects all proofs when no provider configured | Configure real provider; add integration tests and secure env/config |
| Advisor | Learning advisor returns empty list placeholder | Implement deterministic catalog-aware recommendations or show unavailable state |
| Mentor discovery | API wiring uses discovery adapter returning empty list | Implement repository-backed discovery/filtering |
| Meeting link | Meeting provider returns `meet.example.com` placeholder | Integrate approved provider or return no link/pending status |
| Frontend auth | Sign-in page TODO; no working form observed | BFF exchange, cookie lifecycle, error states |
| Route security | Student/mentor/admin page comments explicitly say server-side role checks TODO | Protected layouts + backend authorization audit |
| Dashboards | `/home`, `/mentor`, `/admin` are placeholder text pages | Implement screens against real APIs |
| Admin mission management | No obvious admin mission CRUD in current OpenAPI route inventory | Decide scope and add contract/handlers/permissions if required |
| Notifications | No clear notification API/screen in endpoint inventory | Decide MVP notification scope; avoid dead UI |
| Reflection save | Simulation reflection domain exists; a public write endpoint was not obvious in endpoint inventory | Confirm implementation and expose contract if needed |
| Career-fit semantics | Endpoint exists; scoring provenance needs product explanation | Document formula/source separation and test against evidence rules |
| Rooms realtime | REST + websocket ticket exist; production readiness needs verification | Verify websocket service, auth, persistence, replay and reconnect |

## 3. API design rules

- Treat OpenAPI as source of truth; update schema then regenerate backend/frontend types.
- Use stable error codes and map them to localized UI messages.
- Pagination/filter semantics must be explicit for catalog, missions, queues, bookings and rooms.
- Mutations should be idempotent where retries are possible.
- Include request IDs and structured logs; never log tokens or private submission content.
- Use explicit DTOs and field allowlists for public profile and mentor/student brief.
- Add permission matrix documentation and tests for every role-sensitive operation.
- Add contract tests for generated clients and backend handlers.

## 4. Required backend verification per vertical slice

For each endpoint, inspect:
1. router registration;
2. handler validation and auth;
3. application service;
4. domain invariants;
5. repository query and transaction;
6. migration/index/constraint;
7. OpenAPI request/response/error definitions;
8. unit + integration tests;
9. observability and audit.

Do not close a gap based on a migration or OpenAPI declaration alone.


## 5. Phase 0 revalidation (2026-12-25)

The section 2 table was written before M2–M13 completed. Current backend status from the
Phase 0 audit (`docs/release/MVP-PHASE-0-BACKEND-AUDIT.md`):

| Area | Revalidated backend status | Remaining action |
|---|---|---|
| Identity provider | Resolved: Google RS256 verifier against Google JWKS; Noop only when `NEX_GOOGLE_CLIENT_ID` is empty (local); production requires it. | Set staging/production Google OAuth credentials; verify token audience/issuer/rotation in staging. |
| Advisor | Resolved: rules-based catalog-aware `AdvisorRecommendations` with profile/signal fill and tests. | Verify recommendation acceptance in Phase 4/10. |
| Mentor discovery | Resolved in backend: search module + index consumers; `/v1/mentors` uses search-backed discovery. | Search uses raw pgx SQL, no sqlc block/queries; add search integration tests. |
| Meeting link | Resolved: Jitsi-compatible HTTPS link provider and validated mentor update endpoint (`PUT /v1/bookings/{id}/meeting-link`). | Verify external provider/domain in staging. |
| Frontend auth / route security / dashboards | Not revalidated in this backend-only Phase 0 pass. | Frontend phase remains separate. |
| Admin mission management | Resolved by MVP scope decision 7: missions/simulations are seeded, no admin mission CRUD required for MVP. | Keep seeded data path guarded in production. |
| Notifications | Backend exists: 7 notify endpoints, inbox consumer, sync/preferences/devices, delivery worker and WS/Web Push/SMTP channels. | Require VAPID in production; fix `action_item.created` producer or remove subscription; add notify unit tests. |
| Reflection save | Resolved: `POST /v1/simulation-runs/{id}/reflection` in OpenAPI and handler. | Verify in E2E J-boundary. |
| Career-fit semantics | Backend endpoint and rules implementation exist. | Confirm formula/provenance documentation in Phase 4. |
| Rooms realtime | Backend gateway/tickets/Redis pub/sub exist; gateway integration test is tagged and was not run (Docker unavailable). | Run integration/gateway tests in an environment with Docker/services; production needs Redis. |

Phase 0 also found: missing event schema files for `booking.confirmed`, `booking.cancelled`,
`review.assigned`, `review.unassigned`, `mission.published`; `user.purge` has no module erase
consumers; `search` is outside sqlc drift checks; per-action rate limits are not mounted;
production config does not require S3/VAPID/ClamAV/Redis; JWT key rotation is missing;
identity email templates are English-only; 33 integration test files were not run (Docker
unavailable). See the audit document for the full list.
