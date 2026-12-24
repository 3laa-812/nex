# Runbook: accidental-data-deletion

## Symptoms
- Data missing or counts drop suddenly.
- User reports missing records.

## Impact
- Data loss for affected rows.

## Checks
- Check audit logs and recent deletes.
- Identify scope and time window.

## Actions
1. Stop writes if needed.
2. Restore from backup or PITR.
3. Replay outbox if required.

## Verify recovery
- Data restored and counts match.
- Users confirm recovery.