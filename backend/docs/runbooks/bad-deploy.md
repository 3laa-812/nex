# Runbook: bad-deploy

## Symptoms
- Errors spike after a deploy.
- Health checks fail or latency rises.

## Impact
- User-facing failures on new version.

## Checks
- Compare deploy time with error spike.
- Check migration status.
- Review recent changes.

## Actions
1. Roll back to previous image.
2. Re-run migrations if needed.
3. Investigate root cause before redeploy.

## Verify recovery
- Error rate returns to baseline.
- Health checks pass for 15 minutes.