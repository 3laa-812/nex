-- name: ListPublishedTracks :many
-- Public read: published tracks only, in author order.
SELECT id, slug, name, family, position
FROM catalog.tracks
WHERE status = 'published'
ORDER BY position, id;
