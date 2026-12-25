-- name: CountEnrollmentsByState :one
SELECT count(*)::int
FROM mission.enrollments
WHERE state = sqlc.arg('state')::text;

-- name: CountEnrollments :one
SELECT count(*)::int FROM mission.enrollments;

-- name: CountSubmissions :one
SELECT count(*)::int FROM mission.submissions;

-- name: CountSubmissionsByState :one
SELECT count(*)::int
FROM mission.submissions
WHERE state = sqlc.arg('state')::text;
