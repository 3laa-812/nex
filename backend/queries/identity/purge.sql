-- name: PurgeEmailCredentials :exec
DELETE FROM identity.email_credentials WHERE user_id = sqlc.arg('user_id');

-- name: PurgeEmailTokens :exec
DELETE FROM identity.email_tokens WHERE user_id = sqlc.arg('user_id');

-- name: PurgeAuthIdentities :exec
DELETE FROM identity.auth_identities WHERE user_id = sqlc.arg('user_id');

-- name: PurgeRefreshTokens :exec
DELETE FROM identity.refresh_tokens WHERE user_id = sqlc.arg('user_id');

-- name: PurgeStudentProfile :exec
DELETE FROM identity.student_profiles WHERE user_id = sqlc.arg('user_id');

-- name: PurgeMentorProfile :exec
DELETE FROM identity.mentor_profiles WHERE user_id = sqlc.arg('user_id');

-- name: ClearApplicationReviewer :exec
UPDATE identity.mentor_applications SET reviewed_by = NULL WHERE reviewed_by = sqlc.arg('user_id');

-- name: PurgeMentorApplications :exec
DELETE FROM identity.mentor_applications WHERE user_id = sqlc.arg('user_id');

-- name: PurgeUserRoles :exec
DELETE FROM identity.user_roles WHERE user_id = sqlc.arg('user_id');

-- name: AnonymizeUserForPurge :execrows
UPDATE identity.users
SET email = ('deleted+' || id::text || '@invalid.local')::citext,
    display_name = 'Deleted user',
    handle = NULL,
    avatar_media_id = NULL,
    locale = 'ar',
    timezone = 'UTC',
    deletion_purged_at = sqlc.arg('purged_at')::timestamptz
WHERE id = sqlc.arg('user_id')
  AND status = 'deleted'
  AND deletion_purged_at IS NULL
  AND deleted_at <= sqlc.arg('purged_at')::timestamptz - interval '30 days';
