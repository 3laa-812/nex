-- name: InsertReport :one
INSERT INTO admin.reports (id, reporter_id, target_type, target_id, reason, details, state, created_at)
VALUES (sqlc.arg('id'), sqlc.arg('reporter_id'), sqlc.arg('target_type'), sqlc.arg('target_id'), sqlc.arg('reason'), sqlc.arg('details'), 'open', COALESCE(sqlc.arg('created_at'), now()))
RETURNING id, reporter_id, target_type, target_id, reason, details, state, handled_by, created_at, handled_at;

-- name: GetReport :one
SELECT id, reporter_id, target_type, target_id, reason, details, state, handled_by, created_at, handled_at
FROM admin.reports
WHERE id = sqlc.arg('id');

-- name: ListReports :many
SELECT id, reporter_id, target_type, target_id, reason, details, state, handled_by, created_at, handled_at
FROM admin.reports
WHERE (sqlc.narg('state')::text IS NULL OR state = sqlc.narg('state'))
  AND (sqlc.narg('cursor_created')::timestamptz IS NULL OR (created_at, id) < (sqlc.narg('cursor_created')::timestamptz, sqlc.narg('cursor_id')::uuid))
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('limit');

-- name: UpdateReportState :exec
UPDATE admin.reports
SET state = sqlc.arg('state'),
    handled_by = sqlc.arg('handled_by'),
    handled_at = sqlc.arg('handled_at')
WHERE id = sqlc.arg('id');


-- name: CountReportsByState :one
SELECT count(*)::int
FROM admin.reports
WHERE state = sqlc.arg('state')::text;
