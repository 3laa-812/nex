-- name: GetSessionNotes :one
SELECT booking_id, mentor_summary, student_notes, version, updated_at
FROM mentoring.session_notes
WHERE booking_id = sqlc.arg('booking_id');

-- name: UpsertSessionNotes :execrows
INSERT INTO mentoring.session_notes (booking_id, mentor_summary, student_notes, version, updated_at)
VALUES (sqlc.arg('booking_id'), sqlc.arg('mentor_summary'), sqlc.arg('student_notes'), 1, now())
ON CONFLICT (booking_id) DO UPDATE
SET mentor_summary = COALESCE(sqlc.arg('mentor_summary'), mentoring.session_notes.mentor_summary),
    student_notes = COALESCE(sqlc.arg('student_notes'), mentoring.session_notes.student_notes),
    version = mentoring.session_notes.version + 1,
    updated_at = now()
WHERE mentoring.session_notes.version = sqlc.arg('expected_version');

-- name: ListActionItemsForUser :many
SELECT id, booking_id, student_id, mentor_id, title, due_at, topic_id, state, completed_at, created_at
FROM mentoring.action_items
WHERE (student_id = sqlc.arg('user_id') OR mentor_id = sqlc.arg('user_id'))
  AND (sqlc.arg('state')::text = '' OR state = sqlc.arg('state'))
ORDER BY created_at DESC
LIMIT sqlc.arg('lim');

-- name: ListActionItems :many
SELECT id, booking_id, student_id, mentor_id, title, due_at, topic_id, state, completed_at, created_at
FROM mentoring.action_items
WHERE booking_id = sqlc.arg('booking_id')
ORDER BY created_at;

-- name: GetActionItem :one
SELECT id, booking_id, student_id, mentor_id, title, due_at, topic_id, state, completed_at, created_at
FROM mentoring.action_items
WHERE id = sqlc.arg('id');

-- name: InsertActionItem :one
INSERT INTO mentoring.action_items (id, booking_id, student_id, mentor_id, title, due_at, topic_id, state)
VALUES (sqlc.arg('id'), sqlc.arg('booking_id'), sqlc.arg('student_id'), sqlc.arg('mentor_id'),
        sqlc.arg('title'), sqlc.narg('due_at')::timestamptz, sqlc.narg('topic_id')::uuid, 'open')
RETURNING id;

-- name: UpdateActionItem :execrows
UPDATE mentoring.action_items
SET state = sqlc.arg('state'),
    completed_at = sqlc.narg('completed_at')::timestamptz
WHERE id = sqlc.arg('id') AND (student_id = sqlc.arg('caller_id') OR mentor_id = sqlc.arg('caller_id'));

-- name: ListFeedback :many
SELECT booking_id, author_id, rating, would_rebook, comment, created_at
FROM mentoring.session_feedback
WHERE booking_id = sqlc.arg('booking_id')
ORDER BY created_at;

-- name: InsertFeedback :one
INSERT INTO mentoring.session_feedback (booking_id, author_id, rating, would_rebook, comment)
VALUES (sqlc.arg('booking_id'), sqlc.arg('author_id'), sqlc.arg('rating'), sqlc.arg('would_rebook'), sqlc.arg('comment'))
RETURNING booking_id;
