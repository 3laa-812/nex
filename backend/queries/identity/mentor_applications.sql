-- name: InsertMentorApplication :one
INSERT INTO identity.mentor_applications (id, user_id, payload)
VALUES (sqlc.arg('id'), sqlc.arg('user_id'), sqlc.arg('payload'))
RETURNING id, user_id, payload, state, reviewed_by, reviewed_at, reason, created_at;

-- name: GetMentorApplication :one
SELECT id, user_id, payload, state, reviewed_by, reviewed_at, reason, created_at
FROM identity.mentor_applications
WHERE id = sqlc.arg('id');

-- name: GetLatestMentorApplication :one
-- The applicant's own view: their most recent submission and its state.
SELECT id, user_id, payload, state, reviewed_by, reviewed_at, reason, created_at
FROM identity.mentor_applications
WHERE user_id = sqlc.arg('user_id')
ORDER BY created_at DESC
LIMIT 1;

-- name: ListMentorApplications :many
-- Admin queue: oldest submitted first, keyset on (created_at, id).
SELECT id, user_id, payload, state, reviewed_by, reviewed_at, reason, created_at
FROM identity.mentor_applications
WHERE state = sqlc.arg('state')
  AND (sqlc.narg('after_created_at')::timestamptz IS NULL
       OR (created_at, id) > (sqlc.narg('after_created_at')::timestamptz, sqlc.narg('after_id')::uuid))
ORDER BY created_at, id
LIMIT sqlc.arg('batch');

-- name: DecideMentorApplication :one
-- Guarded decision: only a submitted application can be decided, so two admins
-- clicking at once produce one decision and one 409.
UPDATE identity.mentor_applications
SET state       = sqlc.arg('state'),
    reviewed_by = sqlc.arg('reviewed_by'),
    reviewed_at = now(),
    reason      = sqlc.narg('reason')
WHERE id = sqlc.arg('id') AND state = 'submitted'
RETURNING id, user_id, payload, state, reviewed_by, reviewed_at, reason, created_at;
