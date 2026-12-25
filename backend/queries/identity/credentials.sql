-- name: GetEmailCredential :one
SELECT user_id, password_hash, email_verified_at
FROM identity.email_credentials
WHERE user_id = sqlc.arg('user_id');

-- name: UpsertEmailCredential :exec
INSERT INTO identity.email_credentials (user_id, password_hash, email_verified_at)
VALUES (
  sqlc.arg('user_id'),
  sqlc.arg('password_hash'),
  sqlc.narg('email_verified_at')::timestamptz
)
ON CONFLICT (user_id) DO UPDATE
SET password_hash = EXCLUDED.password_hash,
    email_verified_at = COALESCE(identity.email_credentials.email_verified_at, EXCLUDED.email_verified_at);

-- name: MarkEmailVerified :exec
UPDATE identity.email_credentials
SET email_verified_at = COALESCE(email_verified_at, sqlc.arg('verified_at')::timestamptz)
WHERE user_id = sqlc.arg('user_id');

-- name: InsertEmailToken :exec
INSERT INTO identity.email_tokens (id, user_id, purpose, token_hash, expires_at)
VALUES (
  sqlc.arg('id'),
  sqlc.arg('user_id'),
  sqlc.arg('purpose'),
  sqlc.arg('token_hash'),
  sqlc.arg('expires_at')
);

-- name: ConsumeEmailToken :one
-- Single use: the UPDATE only matches an unused, unexpired token, so two
-- racing verifications cannot both win.
UPDATE identity.email_tokens
SET used_at = now()
WHERE token_hash = sqlc.arg('token_hash')
  AND purpose = sqlc.arg('purpose')
  AND used_at IS NULL
  AND expires_at > now()
RETURNING user_id;

-- name: DeleteEmailTokens :exec
DELETE FROM identity.email_tokens
WHERE user_id = sqlc.arg('user_id')
  AND purpose = sqlc.arg('purpose')
  AND used_at IS NULL;
