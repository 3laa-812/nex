-- name: GetRubric :one
SELECT id, slug, version, title, criteria, status, updated_at
FROM catalog.rubrics
WHERE id = sqlc.arg('id');

-- name: ListRubrics :many
-- Admin list, newest first, keyset on (updated_at, id).
SELECT id, slug, version, title, criteria, status, updated_at
FROM catalog.rubrics
WHERE (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('after_updated_at')::timestamptz IS NULL
       OR (updated_at, id) < (sqlc.narg('after_updated_at')::timestamptz, sqlc.narg('after_id')::uuid))
ORDER BY updated_at DESC, id DESC
LIMIT sqlc.arg('lim');

-- name: NextRubricVersion :one
SELECT COALESCE(MAX(version), 0) + 1 AS next_version
FROM catalog.rubrics
WHERE slug = sqlc.arg('slug');

-- name: InsertRubric :one
INSERT INTO catalog.rubrics (id, slug, version, title, criteria)
VALUES (
  sqlc.arg('id'),
  sqlc.arg('slug'),
  sqlc.arg('version'),
  sqlc.arg('title'),
  sqlc.arg('criteria')
)
RETURNING id, slug, version, title, criteria, status, updated_at;

-- name: UpdateRubric :one
-- Only a draft can be replaced; a published rubric is immutable. The
-- expected_updated_at guard makes two racing editors produce one 412.
UPDATE catalog.rubrics
SET title    = sqlc.arg('title'),
    criteria = sqlc.arg('criteria')
WHERE id = sqlc.arg('id')
  AND status = 'draft'
  AND updated_at = sqlc.arg('expected_updated_at')
RETURNING id, slug, version, title, criteria, status, updated_at;

-- name: PublishRubric :one
UPDATE catalog.rubrics
SET status = 'published'
WHERE id = sqlc.arg('id') AND status = 'draft'
RETURNING id, slug, version, title, criteria, status, updated_at;
