# Open questions and conflicts

Authoritative product decisions (D-01…D-47) live in
`docs/product/NEX-BACKEND-DECISIONS-REGISTER.md`. Answered product questions
have been removed from this file.

Source precedence:
1. `docs/product/NEX-BACKEND-DECISIONS-REGISTER.md`
2. `docs/product/MVP-SCOPE.md`
3. `docs/adr/FRD.md` (subject to explicit deferrals)
4. `docs/BE/*` and `backend/api/openapi.yaml`
5. Code and tests
6. Dated audit reports

## 1. Optimistic-locking problem code (resolved)

- `backend/api/openapi.yaml` uses `412 version_conflict`. Keep `version_conflict`.

## 2. Expired sync cursor code (open technical detail)

- `04-api-contract.md` uses `410 sync_expired` (not `cursor_expired`).
- Confirm `410 sync_expired` response is explicitly documented on `GET /v1/sync` in `backend/api/openapi.yaml`.

## 3. WebSocket ticket route (resolved)

- `POST /v1/ws/ticket` for general tickets; room join also returns `{wsTicket, lastSeq}`.

## 4. Outbox partition interval (resolved)

- Monthly partitions for `platform.outbox` with a `DEFAULT` partition safety net.

## 5. Idempotency transaction atomicity (P0 technical work — D-18)

- The middleware currently stores the completed key after the handler returns, outside the handler's DB transaction.
- **Approved decision D-18:** critical idempotency keys/results must commit atomically with the business effect in the same transaction.
- Being addressed via a transaction-aware `Store` API (`ReserveTx` / `CompleteTx`) and wiring into critical use cases.

## 6. Operational defaults (not product blockers)

See `docs/product/NEX-BACKEND-DECISIONS-REGISTER.md` §9:
- Audit-log retention duration and archival mechanism.
- Weekly Digest schedule, timezone handling, and default opt-in/opt-out.
- Allowed mentoring session duration list (currently 30/45/60m default).
- Exact retention categories for anonymized records after account purge.
- Material disagreement threshold between Reviewers.
- Mission deadline behavior for attempts started before the deadline.
- Upload/export file-type and size limits.
- Report reason taxonomy and moderation action matrix.
- Last-Admin emergency recovery procedure.

## 7. Revalidation status (2026-12-27, HEAD `a357684f300bbac9159be1c1301a5f3a74300ed3`)

- Brevo HTTPS mailer is implemented in code; production config is being tightened to require Brevo HTTPS (D-15) and reachable Redis (no silent fallback).
- `action_item.created` producer/consumer already exists; `action_item.completed` is being added end-to-end (D-07).
- `user.purge` already has 11 module subscribers; media/object-storage purge and retention matrix are being added (D-05).
- JWT multi-key verification (`auth.ValidateKeyRing`) is implemented; rotation rehearsal/runbook remains.
- Integration tests requiring Docker/Testcontainers are blocked when the local Docker daemon is unavailable.
