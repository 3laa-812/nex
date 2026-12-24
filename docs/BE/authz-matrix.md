# Authorization matrix (M14-T5)

## Roles
- `student`: default learner.
- `mentor`: verified mentor.
- `admin`: platform admin.

## Rules
- Default: all endpoints require `bearerAuth` (JWT).
- Public endpoints are marked `security: []` in `backend/api/openapi.yaml`.
- Admin-only routes are under `/v1/admin/*` and require the admin role.
- Room and mission endpoints check membership/ownership in the handler or service layer.

## Checks
- Review `openapi.yaml` security blocks when adding routes.
- Run integration tests for each module (`-p 1`).
- Keep module adapters from querying other modules' schemas.