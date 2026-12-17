-- name: InsertEvidenceItem :one
-- The ledger is append-only (the deny_mutation trigger enforces it); every
-- row carries a content hash so tampering with storage is detectable.
INSERT INTO evidence.evidence_items (
  id, student_id, skill_id, kind, review_id, submission_id,
  reviewer_id, level, occurred_at, content_hash, supersedes_id
) VALUES (
  sqlc.arg('id'), sqlc.arg('student_id'), sqlc.arg('skill_id'),
  sqlc.arg('kind'), sqlc.narg('review_id'), sqlc.narg('submission_id'),
  sqlc.narg('reviewer_id'), sqlc.arg('level'), sqlc.arg('occurred_at'),
  sqlc.arg('content_hash'), sqlc.narg('supersedes_id')
)
RETURNING id, student_id, skill_id, kind, review_id, submission_id,
          reviewer_id, level, occurred_at, content_hash, supersedes_id, created_at;

-- name: ListEvidenceByStudentSkill :many
-- Newest first per skill; the confidence engine walks this (05-domain-rules §8).
SELECT id, student_id, skill_id, kind, review_id, submission_id,
       reviewer_id, level, occurred_at, content_hash, supersedes_id, created_at
FROM evidence.evidence_items
WHERE student_id = sqlc.arg('student_id')
  AND skill_id = sqlc.arg('skill_id')
ORDER BY occurred_at DESC, id DESC;

-- name: ListEvidenceByStudent :many
-- All of one student's evidence, newest first. Powers the /me/evidence read.
SELECT id, student_id, skill_id, kind, review_id, submission_id,
       reviewer_id, level, occurred_at, content_hash, supersedes_id, created_at
FROM evidence.evidence_items
WHERE student_id = sqlc.arg('student_id')
ORDER BY occurred_at DESC, id DESC;