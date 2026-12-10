-- name: InsertAuditEntry :exec
-- Written inside the actor's transaction, so an action and its audit row
-- commit together or not at all.
INSERT INTO platform.audit_log (id, actor_id, action, target_type, target_id, meta, created_at)
VALUES (
  sqlc.arg('id'),
  sqlc.narg('actor_id'),
  sqlc.arg('action'),
  sqlc.narg('target_type'),
  sqlc.narg('target_id'),
  sqlc.arg('meta'),
  COALESCE(sqlc.narg('created_at')::timestamptz, now())
);
