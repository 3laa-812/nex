-- name: GetRoadmap :one
SELECT id, track_id, slug, title, summary, status, current_version, reviewed_by,
       reviewed_at, review_expires_at, advisor_meta, version, updated_at
FROM catalog.roadmaps
WHERE id = sqlc.arg('id');

-- name: ListAdminRoadmaps :many
-- Admin working copies, newest first, keyset on (updated_at, id).
SELECT id, track_id, slug, title, status, current_version, version, updated_at
FROM catalog.roadmaps
WHERE (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('after_updated_at')::timestamptz IS NULL
       OR (updated_at, id) < (sqlc.narg('after_updated_at')::timestamptz, sqlc.narg('after_id')::uuid))
ORDER BY updated_at DESC, id DESC
LIMIT sqlc.arg('lim');

-- name: ListRoadmapStages :many
SELECT id, roadmap_id, position, title
FROM catalog.roadmap_stages
WHERE roadmap_id = sqlc.arg('roadmap_id')
ORDER BY position;

-- name: ListRoadmapTopics :many
SELECT t.id, t.stage_id, t.position, t.title, t.description, t.resources,
       t.outcome, t.est_minutes, t.skill_ids
FROM catalog.roadmap_topics t
JOIN catalog.roadmap_stages s ON s.id = t.stage_id
WHERE s.roadmap_id = sqlc.arg('roadmap_id')
ORDER BY s.position, t.position;

-- name: InsertRoadmap :one
INSERT INTO catalog.roadmaps (id, track_id, slug, title, summary, advisor_meta)
VALUES (
  sqlc.arg('id'),
  sqlc.arg('track_id'),
  sqlc.arg('slug'),
  sqlc.arg('title'),
  sqlc.arg('summary'),
  sqlc.arg('advisor_meta')
)
RETURNING id, track_id, slug, title, summary, status, current_version, reviewed_by,
          reviewed_at, review_expires_at, advisor_meta, version, updated_at;

-- name: UpdateRoadmap :one
-- Guarded by version (If-Match). Editing a published roadmap starts a new
-- working copy: it returns to draft and the old review no longer applies.
UPDATE catalog.roadmaps
SET track_id          = sqlc.arg('track_id'),
    slug              = sqlc.arg('slug'),
    title             = sqlc.arg('title'),
    summary           = sqlc.arg('summary'),
    advisor_meta      = sqlc.arg('advisor_meta'),
    status            = CASE WHEN status = 'published' THEN 'draft' ELSE status END,
    reviewed_by       = CASE WHEN status = 'published' THEN NULL ELSE reviewed_by END,
    reviewed_at       = CASE WHEN status = 'published' THEN NULL ELSE reviewed_at END,
    review_expires_at = CASE WHEN status = 'published' THEN NULL ELSE review_expires_at END,
    version           = version + 1
WHERE id = sqlc.arg('id') AND version = sqlc.arg('expected_version')
RETURNING id, track_id, slug, title, summary, status, current_version, reviewed_by,
          reviewed_at, review_expires_at, advisor_meta, version, updated_at;

-- name: DeleteRoadmapStages :exec
-- Topics cascade from the stages.
DELETE FROM catalog.roadmap_stages WHERE roadmap_id = sqlc.arg('roadmap_id');

-- name: InsertRoadmapStage :exec
INSERT INTO catalog.roadmap_stages (id, roadmap_id, position, title)
VALUES (sqlc.arg('id'), sqlc.arg('roadmap_id'), sqlc.arg('position'), sqlc.arg('title'));

-- name: InsertRoadmapTopic :exec
INSERT INTO catalog.roadmap_topics (
  id, stage_id, position, title, description, resources, outcome, est_minutes, skill_ids
)
VALUES (
  sqlc.arg('id'),
  sqlc.arg('stage_id'),
  sqlc.arg('position'),
  sqlc.arg('title'),
  sqlc.arg('description'),
  sqlc.arg('resources'),
  sqlc.arg('outcome'),
  sqlc.arg('est_minutes'),
  sqlc.arg('skill_ids')
);

-- name: SubmitRoadmap :one
-- draft -> review. The review state is guarded, so a second submit is 409.
UPDATE catalog.roadmaps
SET status      = 'review',
    reviewed_by = sqlc.arg('reviewed_by'),
    reviewed_at = now(),
    version     = version + 1
WHERE id = sqlc.arg('id') AND version = sqlc.arg('expected_version') AND status = 'draft'
RETURNING id, track_id, slug, title, summary, status, current_version, reviewed_by,
          reviewed_at, review_expires_at, advisor_meta, version, updated_at;

-- name: PublishRoadmap :one
-- review -> published. Bumps current_version; the snapshot is written by the
-- caller in the same transaction. Six months to re-review (domain rules §3).
UPDATE catalog.roadmaps
SET status            = 'published',
    current_version   = current_version + 1,
    reviewed_at       = now(),
    review_expires_at = now() + interval '6 months',
    version           = version + 1
WHERE id = sqlc.arg('id')
  AND version = sqlc.arg('expected_version')
  AND status = 'review'
  AND reviewed_by IS NOT NULL
RETURNING id, track_id, slug, title, summary, status, current_version, reviewed_by,
          reviewed_at, review_expires_at, advisor_meta, version, updated_at;

-- name: InsertRoadmapVersion :exec
INSERT INTO catalog.roadmap_versions (roadmap_id, version, snapshot, published_at, published_by)
VALUES (
  sqlc.arg('roadmap_id'),
  sqlc.arg('version'),
  sqlc.arg('snapshot'),
  sqlc.arg('published_at'),
  sqlc.arg('published_by')
);

-- name: ListPublishedRoadmaps :many
-- Public read: one row per roadmap with a published version, keyset by slug.
-- An edited published roadmap is back in draft but keeps serving its last
-- snapshot, so the guard is current_version, not status. Archived ones go away.
SELECT r.id, r.track_id, r.slug, r.title, r.summary, r.current_version,
       r.review_expires_at, r.updated_at, v.snapshot, v.published_at
FROM catalog.roadmaps r
JOIN catalog.roadmap_versions v ON v.roadmap_id = r.id AND v.version = r.current_version
WHERE r.current_version > 0 AND r.status <> 'archived'
  AND (sqlc.narg('track_id')::uuid IS NULL OR r.track_id = sqlc.narg('track_id')::uuid)
  AND (sqlc.narg('after_slug')::text IS NULL OR r.slug > sqlc.narg('after_slug')::text)
ORDER BY r.slug
LIMIT sqlc.arg('lim');

-- name: GetPublishedRoadmap :one
SELECT r.id, r.track_id, r.slug, r.title, r.summary, r.current_version,
       r.review_expires_at, r.updated_at, v.snapshot, v.published_at
FROM catalog.roadmaps r
JOIN catalog.roadmap_versions v ON v.roadmap_id = r.id AND v.version = r.current_version
WHERE r.id = sqlc.arg('id') AND r.current_version > 0 AND r.status <> 'archived';

-- name: ListAdvisorRoadmaps :many
SELECT id, track_id, slug, title, advisor_meta
FROM catalog.roadmaps
WHERE current_version > 0 AND status <> 'archived'
ORDER BY slug;
