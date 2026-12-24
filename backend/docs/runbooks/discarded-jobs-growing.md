# Runbook: discarded-jobs-growing

## Symptoms
- `river_job_discarded_total` increases.
- Jobs fail repeatedly.

## Impact
- Background work (email, etc.) not done.

## Checks
- Inspect discarded job errors.
- Check provider status (email, etc.).

## Actions
1. Fix the failing dependency.
2. Re-run or re-insert failed jobs.
3. Monitor discarded count.

## Verify recovery
- No new discarded jobs.
- Queue depth drains.