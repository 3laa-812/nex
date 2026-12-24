# Runbook: game day

## Purpose
A scheduled exercise in staging. Break one thing on purpose. Watch alerts, metrics, and runbooks. Fix it. Record gaps.

## Scope
Run in staging only. Never in production. Tell on-call before starting.

## Scenarios

### 1. Kill the primary database
- Action: stop the primary Postgres instance in staging.
- Expected: api and worker errors, outbox relay stalls, `outbox_oldest_unpublished_seconds` rises.
- Checks: `/metrics`, logs, runbook `primary-db-failure.md`.
- Recovery: restart primary, confirm failover or restore, verify outbox drains.

### 2. Kill Redis
- Action: stop Redis in staging.
- Expected: rate limits and WS presence degrade, `ws_connections` may drop.
- Checks: runbook `redis-unavailable.md`.
- Recovery: restart Redis, verify WS reconnects.

### 3. Break the email provider
- Action: set an invalid email provider key in staging.
- Expected: email jobs fail and retry, then discard; `river_job_discarded_total` rises.
- Checks: runbook `discarded-jobs-growing.md`, River queue depth.
- Recovery: restore key, re-run failed jobs if needed.

### 4. Flood the outbox
- Action: insert a large batch of outbox rows.
- Tool: `backend/scripts/flood-outbox.sh`.
- Expected: relay processes backlog, `outbox_oldest_unpublished_seconds` spikes then falls.
- Checks: relay logs, queue depth, outbox age metric.
- Recovery: confirm backlog drains and age returns to baseline.

## Success criteria
- Alerts fire within the expected time.
- Runbooks are followed without extra help.
- Recovery completes and metrics return to baseline.
- Gaps are logged in `docs/OPEN-QUESTIONS.md`.

## After the game day
- Update `docs/BE/PROGRESS.md` M14-T7.
- File follow-up tasks for any gap found.
