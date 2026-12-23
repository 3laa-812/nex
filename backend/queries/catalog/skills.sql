-- name: ListSkills :many
-- Public read, keyset paginated by slug. track_id narrows the page.
SELECT id, track_id, slug, name, description
FROM catalog.skills
WHERE (sqlc.narg('track_id')::uuid IS NULL OR track_id = sqlc.narg('track_id')::uuid)
  AND (sqlc.narg('after_slug')::text IS NULL OR slug > sqlc.narg('after_slug')::text)
ORDER BY slug
LIMIT sqlc.arg('lim');

-- name: GetSkill :one
-- One skill by id, for the proof profile.
SELECT id, track_id, slug, name, description
FROM catalog.skills
WHERE id = sqlc.arg('id');
