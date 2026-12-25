-- name: CountActiveUsersByRole :one
SELECT count(*)::int
FROM identity.users u
JOIN identity.user_roles r ON r.user_id = u.id
WHERE u.status = 'active' AND r.role = sqlc.arg('role')::text;

-- name: CountApplicationsByState :one
SELECT count(*)::int
FROM identity.mentor_applications
WHERE state = sqlc.arg('state')::text;
