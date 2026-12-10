-- name: ListFlags :many
-- The whole table is small, so every snapshot reads it in one query.
SELECT key, kind, enabled, rollout_bps, rules, owner, expires_at, version, updated_at
FROM platform.flags
ORDER BY key;

-- name: UpsertFlag :exec
-- Admin writes bump the version, which lets a running process notice the change.
INSERT INTO platform.flags (key, kind, enabled, rollout_bps, rules, owner, expires_at)
VALUES (
  sqlc.arg('key'),
  sqlc.arg('kind'),
  sqlc.arg('enabled'),
  sqlc.arg('rollout_bps'),
  COALESCE(sqlc.arg('rules'), '[]'::jsonb),
  sqlc.arg('owner'),
  sqlc.arg('expires_at')
)
ON CONFLICT (key) DO UPDATE SET
  kind        = EXCLUDED.kind,
  enabled     = EXCLUDED.enabled,
  rollout_bps = EXCLUDED.rollout_bps,
  rules       = EXCLUDED.rules,
  owner       = EXCLUDED.owner,
  expires_at  = EXCLUDED.expires_at,
  version     = platform.flags.version + 1,
  updated_at  = now();
