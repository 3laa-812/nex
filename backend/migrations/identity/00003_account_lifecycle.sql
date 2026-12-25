-- +goose Up
-- Account lifecycle (FR-AUTH-07, docs/BE/05-domain-rules.md §2):
-- status becomes deleted immediately, public profile is removed, sessions are
-- revoked. After the 30-day grace period the purge sweep emits user.purge and
-- records deletion_purged_at so the sweep runs once per account.

ALTER TABLE identity.users
  ADD COLUMN deletion_purged_at timestamptz;

-- Serves the daily purge sweep: deleted accounts past the grace period.
CREATE INDEX users_purge_due_idx
  ON identity.users (deleted_at)
  WHERE status = 'deleted' AND deletion_purged_at IS NULL;

-- +goose Down
SELECT 1;
