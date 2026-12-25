-- name: SetEvidencePurgeUser :exec
SELECT set_config('nex.purge_user', sqlc.arg('user_id')::text, true);

-- name: PurgeEvidenceItems :exec
DELETE FROM evidence.evidence_items WHERE student_id = sqlc.arg('user_id');

-- name: EraseEvidenceReviewer :exec
UPDATE evidence.evidence_items SET reviewer_id = NULL WHERE reviewer_id = sqlc.arg('user_id');

-- name: PurgeSkillConfidence :exec
DELETE FROM evidence.skill_confidence WHERE student_id = sqlc.arg('user_id');

-- name: PurgeProfileSettings :exec
DELETE FROM evidence.profile_settings WHERE student_id = sqlc.arg('user_id');
