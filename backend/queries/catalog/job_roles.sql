-- name: ListJobRoles :many
-- Public read, keyset paginated by slug. track_id narrows the page.
SELECT id, track_id, slug, name, level
FROM catalog.job_roles
WHERE (sqlc.narg('track_id')::uuid IS NULL OR track_id = sqlc.narg('track_id')::uuid)
  AND (sqlc.narg('after_slug')::text IS NULL OR slug > sqlc.narg('after_slug')::text)
ORDER BY slug
LIMIT sqlc.arg('lim');

-- name: ListRoleSkills :many
-- The skills of a page of roles, in one query.
SELECT role_id, skill_id, required_level, weight
FROM catalog.role_skills
WHERE role_id = ANY(sqlc.arg('role_ids')::uuid[])
ORDER BY role_id, skill_id;

-- name: GetJobRole :one
SELECT id, track_id, slug, name, level
FROM catalog.job_roles
WHERE id = $1;
