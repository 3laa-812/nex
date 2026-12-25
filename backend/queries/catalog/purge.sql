-- name: PurgeRoadmapFlags :exec
DELETE FROM catalog.roadmap_flags WHERE student_id = sqlc.arg('user_id');
