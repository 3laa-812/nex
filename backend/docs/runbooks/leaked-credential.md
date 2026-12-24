# Runbook: leaked-credential

## Symptoms
- A secret appears in logs or code.
- Security alert or report.

## Impact
- Unauthorized access possible.

## Checks
- Identify the secret and its scope.
- Check access logs for misuse.

## Actions
1. Revoke the leaked credential immediately.
2. Rotate all related secrets.
3. Redeploy with new values.
4. Audit usage since leak.

## Verify recovery
- Old credential no longer works.
- No suspicious activity in logs.