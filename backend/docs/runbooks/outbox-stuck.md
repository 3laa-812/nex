# Runbook: outbox-stuck

## Symptoms
- `outbox_oldest_unpublished_seconds` keeps rising.
- Consumers do not receive events.

## Impact
- Cross-module events delayed or lost.

## Checks
- Relay logs for errors.
- Count unpublished rows.
- Check dispatcher and worker health.

## Actions
1. Restart the worker.
2. Check for poison messages blocking the relay.
3. If needed, replay unpublished rows.

## Verify recovery
- Outbox age falls to near zero.
- Consumers process events.