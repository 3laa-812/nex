-- name: InsertRefreshToken :one
INSERT INTO identity.refresh_tokens (id, user_id, family_id, token_hash, expires_at, user_agent)
VALUES (
  sqlc.arg('id'),
  sqlc.arg('user_id'),
  sqlc.arg('family_id'),
  sqlc.arg('token_hash'),
  sqlc.arg('expires_at'),
  sqlc.narg('user_agent')
)
RETURNING id, user_id, family_id, token_hash, expires_at, used_at, revoked_at, created_at, user_agent;

-- name: GetRefreshTokenByHash :one
SELECT id, user_id, family_id, token_hash, expires_at, used_at, revoked_at, created_at, user_agent
FROM identity.refresh_tokens
WHERE token_hash = sqlc.arg('token_hash');

-- name: MarkRefreshTokenUsed :execrows
-- Guarded: only an unused, unrevoked token can be marked used. Two parallel
-- refreshes with the same token therefore produce exactly one winner.
UPDATE identity.refresh_tokens
SET used_at = now()
WHERE id = sqlc.arg('id') AND used_at IS NULL AND revoked_at IS NULL;

-- name: RevokeRefreshTokenFamily :execrows
-- Reuse detection: presenting a used token revokes every token in its family.
UPDATE identity.refresh_tokens
SET revoked_at = now()
WHERE family_id = sqlc.arg('family_id') AND revoked_at IS NULL;

-- name: RevokeUserRefreshTokens :execrows
-- Logout-all, suspension and account deletion.
UPDATE identity.refresh_tokens
SET revoked_at = now()
WHERE user_id = sqlc.arg('user_id') AND revoked_at IS NULL;

-- name: DeleteExpiredRefreshTokens :execrows
-- Retention sweep: expired tokens are useless and keep growing.
DELETE FROM identity.refresh_tokens
WHERE expires_at < sqlc.arg('before');
