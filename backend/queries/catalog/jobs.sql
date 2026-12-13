-- Queries for the catalog batch jobs (M3-T5).

-- name: ListReviewExpiredRoadmaps :many
-- Published roadmaps past review_expires_at, keyset by id for chunked scans.
SELECT id, slug, title, review_expires_at
FROM catalog.roadmaps
WHERE status = 'published'
  AND review_expires_at IS NOT NULL
  AND review_expires_at < now()
  AND (sqlc.narg('after_id')::uuid IS NULL OR id > sqlc.narg('after_id')::uuid)
ORDER BY id
LIMIT sqlc.arg('lim');

-- name: ListPublishedRoadmapSnapshots :many
-- The immutable snapshot of every visible roadmap, keyset by roadmap id.
SELECT r.id AS roadmap_id, r.slug AS roadmap_slug, v.snapshot
FROM catalog.roadmaps r
JOIN catalog.roadmap_versions v ON v.roadmap_id = r.id AND v.version = r.current_version
WHERE r.current_version > 0
  AND r.status <> 'archived'
  AND (sqlc.narg('after_id')::uuid IS NULL OR r.id > sqlc.narg('after_id')::uuid)
ORDER BY r.id
LIMIT sqlc.arg('lim');
