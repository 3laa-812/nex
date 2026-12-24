# Runbook: primary-db-failure

## Symptoms
- API and worker return 5xx or timeout.
- Logs show connection errors to Postgres.
- `outbox_oldest_unpublished_seconds` rises.

## Impact
- All user-facing requests fail.
- Outbox relay stops; events backlog.

## Checks
- `pg_isready` on primary.
- Check replication status if standby exists.
- Check recent deploy or migration.

## Actions
1. Confirm primary is down, not a network issue.
2. If standby exists, promote it and update `NEX_DATABASE_URL`.
3. Restart api/worker/ws after promoting.
4. If no standby, restore from backup and replay outbox.

## Verify recovery
- `/healthz` returns 200.
- Outbox age returns to baseline.
- No new errors in logs for 10 minutes.