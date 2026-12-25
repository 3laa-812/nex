-- name: AnonymizeAdminReportsReporter :exec
UPDATE admin.reports
SET reporter_id = '00000000-0000-0000-0000-000000000000'::uuid,
    details = NULL
WHERE reporter_id = sqlc.arg('user_id');

-- name: ClearAdminReportsHandler :exec
UPDATE admin.reports
SET handled_by = NULL
WHERE handled_by = sqlc.arg('user_id');
