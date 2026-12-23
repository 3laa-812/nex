# 03 — Architecture and implementation rules

## 1. Frontend structure

Follow the existing feature-sliced architecture:

`src/app/[locale]/(public|auth|student|mentor|admin)`  
→ `src/features`  
→ `src/entities`  
→ `src/shared/{ui,api,realtime,offline,auth,i18n,flags,analytics,motion,config,lib}`

Rules:
- App Router pages compose feature screens; keep domain logic out of page files.
- Feature components own user workflows and coordinate entity hooks.
- Entities own domain types and reusable domain UI.
- Shared code must not import feature-specific code.
- Avoid a giant dashboard component; split by capability and data boundary.

## 2. API and auth boundary

- Browser code calls only the same-origin BFF (`/api/*`).
- Backend access tokens/refresh tokens remain in HttpOnly cookies; never expose them to JS/localStorage.
- BFF owns cookie setting, refresh, logout, CSRF/origin protections, upstream error normalization and request correlation.
- Use generated API types from `backend/api/openapi.yaml`; never hand-edit generated `schema.d.ts`.
- Keep API request/response contracts explicit and versioned.
- Use server components for initial protected data where practical; client components for interactive workflows.
- Do not call backend directly from browser components.

## 3. Route protection

- Implement server-side session validation in protected route-group layouts.
- Validate account status and role/permission server-side.
- Redirect unauthenticated users to localized sign-in with a safe return path.
- Return a real forbidden state for authenticated users without permission.
- Re-check authorization in every backend handler; hiding a button is not security.
- Do not trust role values from query strings, forms, or client state.

## 4. UI/design system contract

Read `frontend/DESIGN.md` before UI work. Key non-negotiables:
- NEX Spark tokens only; no raw hex, arbitrary pixel spacing, or one-off font/motion values.
- Arabic and English are first-class from the first implementation.
- Logical CSS properties only; no physical left/right layout utilities.
- All visible strings use next-intl catalogs; no hard-coded UI text.
- Light and dark themes must both work.
- WCAG 2.2 AA, keyboard support, visible focus, reduced-motion support.
- Use shared `@/shared/ui` components and established tokens.
- Test every new screen in Arabic RTL and English LTR, in both themes.
- One bold visual moment per screen; avoid fake trust indicators.

## 5. Data and state

- Server state: query/cache layer; invalidate after mutations based on affected resources.
- Local UI state: component state; avoid global state unless cross-route persistence is required.
- Forms: schema validation shared with API constraints where appropriate; show field-level errors.
- Long-running workflows: represent server states explicitly (draft, submitted, in review, verified, needs revision, etc.).
- Optimistic updates only where safe and reversible.
- Use idempotency/client IDs where backend contract supports retries (uploads, process log, room messages).
- Never infer a “verified” status from a successful upload or a client-side score.

## 6. Realtime and offline

- Websocket connection should be established only after obtaining the backend websocket ticket.
- Reconnect with bounded backoff; show connection state.
- Persist important messages/actions server-side; client queue must handle retry and deduplication.
- Offline support must never silently mark an un-synced process log as saved.
- Show pending/synced/failed states and allow retry.

## 7. Accessibility and quality gates

Minimum checks:
- keyboard-only completion of all primary workflows;
- labels, descriptions, error associations and focus management;
- status not conveyed by color alone;
- accessible charts and data tables;
- reduced motion;
- screen reader labels for icon-only controls;
- mobile responsive layouts;
- no layout overflow in Arabic;
- `pnpm lint`, `pnpm typecheck`, `pnpm test`, `pnpm build`;
- backend `go test ./...`, migration tests, OpenAPI generation drift checks.
