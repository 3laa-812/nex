-- name: ListUserRoles :many
-- Roles are read on every authenticated request that checks a policy, so this
-- is one indexed read of a small table.
SELECT role
FROM identity.user_roles
WHERE user_id = sqlc.arg('user_id')
ORDER BY role;

-- name: GrantRole :exec
-- Idempotent: granting a role twice is not an error.
INSERT INTO identity.user_roles (user_id, role)
VALUES (sqlc.arg('user_id'), sqlc.arg('role'))
ON CONFLICT DO NOTHING;

-- name: RevokeRole :execrows
DELETE FROM identity.user_roles
WHERE user_id = sqlc.arg('user_id') AND role = sqlc.arg('role');
