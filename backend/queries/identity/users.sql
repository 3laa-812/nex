-- name: GetUserByID :one
SELECT id, email, display_name, handle, handle_changed_at, locale, timezone,
       avatar_media_id, status, created_at, updated_at, deleted_at, deletion_purged_at
FROM identity.users
WHERE id = sqlc.arg('id');

-- name: ListActiveDisplayNames :many
SELECT id, display_name
FROM identity.users
WHERE id = ANY(sqlc.arg('ids')::uuid[]) AND status = 'active';

-- name: GetUserByEmail :one
-- email is citext, so the comparison is case-insensitive.
SELECT id, email, display_name, handle, handle_changed_at, locale, timezone,
       avatar_media_id, status, created_at, updated_at, deleted_at, deletion_purged_at
FROM identity.users
WHERE email = sqlc.arg('email');

-- name: GetUserByHandle :one
SELECT id, email, display_name, handle, handle_changed_at, locale, timezone,
       avatar_media_id, status, created_at, updated_at, deleted_at, deletion_purged_at
FROM identity.users
WHERE handle = sqlc.arg('handle');

-- name: InsertUser :one
INSERT INTO identity.users (id, email, display_name, locale, timezone)
VALUES (
  sqlc.arg('id'),
  sqlc.arg('email'),
  sqlc.arg('display_name'),
  sqlc.arg('locale'),
  sqlc.arg('timezone')
)
RETURNING id, email, display_name, handle, handle_changed_at, locale, timezone,
          avatar_media_id, status, created_at, updated_at, deleted_at, deletion_purged_at;

-- name: UpdateUserProfile :one
-- displayName, locale and timezone are the only self-editable user fields.
-- The handle has its own query because it carries a change window.
UPDATE identity.users
SET display_name = sqlc.arg('display_name'),
    locale       = sqlc.arg('locale'),
    timezone     = sqlc.arg('timezone')
WHERE id = sqlc.arg('id') AND status = 'active'
RETURNING id, email, display_name, handle, handle_changed_at, locale, timezone,
          avatar_media_id, status, created_at, updated_at, deleted_at, deletion_purged_at;

-- name: SetUserHandle :one
-- Guarded in SQL so two racing requests cannot both win the 30-day window:
-- the update only lands when the handle is unset or the window has passed.
UPDATE identity.users
SET handle            = sqlc.arg('handle'),
    handle_changed_at = now()
WHERE id = sqlc.arg('id')
  AND status = 'active'
  AND (handle IS NULL OR handle_changed_at IS NULL OR handle_changed_at <= sqlc.arg('window_start'))
RETURNING id, email, display_name, handle, handle_changed_at, locale, timezone,
          avatar_media_id, status, created_at, updated_at, deleted_at, deletion_purged_at;

-- name: SetUserStatus :exec
UPDATE identity.users
SET status     = sqlc.arg('status'),
    deleted_at = CASE WHEN sqlc.arg('status')::text = 'deleted' THEN now() ELSE NULL END
WHERE id = sqlc.arg('id');

-- name: InsertAuthIdentity :exec
INSERT INTO identity.auth_identities (provider, subject, user_id)
VALUES (sqlc.arg('provider'), sqlc.arg('subject'), sqlc.arg('user_id'))
ON CONFLICT (provider, subject) DO NOTHING;

-- name: DeleteAccount :exec
-- Deletion removes the public handle and marks the account deleted at once;
-- the row survives the 30-day grace period so the user can cancel.
UPDATE identity.users
SET status = 'deleted',
    deleted_at = now(),
    handle = NULL
WHERE id = sqlc.arg('id');

-- name: RestoreDeletedUser :execrows
-- Cancels a deletion inside the grace period and before the purge sweep.
UPDATE identity.users
SET status = 'active',
    deleted_at = NULL
WHERE id = sqlc.arg('id')
  AND status = 'deleted'
  AND deletion_purged_at IS NULL
  AND deleted_at > now() - interval '30 days';

-- name: ListUsersDueForPurge :many
SELECT id FROM identity.users
WHERE status = 'deleted'
  AND deletion_purged_at IS NULL
  AND deleted_at <= sqlc.arg('cutoff')::timestamptz
ORDER BY deleted_at
LIMIT sqlc.arg('lim');

-- name: MarkUserPurged :exec
UPDATE identity.users
SET deletion_purged_at = sqlc.arg('purged_at')::timestamptz
WHERE id = sqlc.arg('id');

-- name: GetUserByAuthIdentity :one
SELECT u.id, u.email, u.display_name, u.handle, u.handle_changed_at, u.locale, u.timezone,
       u.avatar_media_id, u.status, u.created_at, u.updated_at, u.deleted_at, u.deletion_purged_at
FROM identity.auth_identities a
JOIN identity.users u ON u.id = a.user_id
WHERE a.provider = sqlc.arg('provider') AND a.subject = sqlc.arg('subject');
