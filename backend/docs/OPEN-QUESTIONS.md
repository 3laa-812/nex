# Open questions and conflicts

Conflicts found while building, with the choice made. The precedence order is
`11-adrs.md` > `01-architecture.md` > `05-domain-rules.md` > `03-database.md` >
`04-api-contract.md` > `02-code-standards.md` > the rest.

## 1. Optimistic-locking problem code (resolved 2026-12-25)

- `docs/AGENT_BACKEND_PROMPT.md` says a stale version returns
  `412 precondition_failed`.
- `docs/BE/04-api-contract.md` and `backend/api/openapi.yaml` use
  `412 version_conflict`.

**Chosen:** `version_conflict`, because the OpenAPI file is the contract and
the frontend generates types from it. The `If-Match` parameter description in
`api/openapi.yaml` still says `precondition_failed`; it will be corrected when
the first `If-Match` route lands (M4 learning). Confirm with the frontend team.

## 2. Expired sync cursor code (open)

- Prompt: `410 cursor_expired`.
- `04-api-contract.md`: `410 sync_expired`.

**Chosen (for now):** `sync_expired` when `GET /v1/sync` lands in M11. **Still open:** `/v1/sync` is in the contract but has no documented `410 sync_expired` response. Revisit with the frontend before release.

## 3. WebSocket ticket route (resolved by combining)

- Prompt: `POST /v1/rooms/{id}/join`, or a general
  `POST /v1/realtime/tickets`.
- `04-api-contract.md`: `POST /v1/ws/ticket`.

**Chosen:** `POST /v1/ws/ticket` for a general ticket, and the room join
response also returns a ticket (`{wsTicket, lastSeq}`). Both are additive.

## 4. Outbox partition interval

- Prompt §2: partitioned by month.
- `06-events-and-jobs.md`: partitions ensured daily for daily tables.

**Chosen:** monthly partitions for the outbox, created by
`platform.partitions.ensure` (M1-T7), with a `DEFAULT` partition as the safety
net.

## 5. Idempotency and the handler transaction (decision to revisit)

The middleware stores the completed key after the handler returns, in its own
transaction. The design asks for the key and the effect to commit together.
**Impact:** a crash in the small window between the two can replay one create.
**Mitigation now:** create routes also carry a natural unique constraint.
**Revisit:** when the first money-critical or booking route lands (M9).

## Triage (M14-T8)

- Q1 (optimistic-lock code): keep `version_conflict`; update the `If-Match` description in `api/openapi.yaml` when the first `If-Match` route lands.
- Q2 (expired sync cursor): keep `sync_expired`; confirm with frontend before M11 ships.
- Q3 (WebSocket ticket): resolved; no change.
- Q4 (outbox partition interval): resolved; no change.
- Q5 (idempotency transaction): keep mitigation (natural unique constraints); revisit on money-critical routes.
- Security: upgrade Go toolchain to 1.27.5+ to clear stdlib advisories (GO-2026-7037 and others) before release.


## Phase 0 backend revalidation (2026-12-25)

Baseline and full findings: `docs/release/MVP-PHASE-0-BACKEND-AUDIT.md`.

Open items found that are not product conflicts:

- `user.purge` has no module consumers yet; only identity data is anonymized.
- Two emitted event types lack JSON schema files (`booking.held`, `action_item.completed`); `Registry.Missing()` is not called at worker startup.
- `search` uses raw pgx SQL without sqlc config/queries and has no integration test.
- Per-action rate-limit policies are defined but only global IP and `/v1/auth/*` are mounted.
- Production config does not require S3, VAPID, ClamAV, or Redis; uploads/Web Push/realtime can be disabled silently in production.
- JWT signing uses one static key; no rotation/JWKS multi-key procedure exists.
- 41 `CREATE INDEX` statements lack adjacent query comments and 38 FK columns need index review.
- Identity SMTP mail templates are English-only.
