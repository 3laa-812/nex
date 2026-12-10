-- +goose Up
-- Append-only audit log for admin and privileged actions (backend design §5,
-- domain rules §13). Written in the same transaction as the action it records.
-- Partitioned by range on created_at (one partition per month); the default
-- partition is the safety net, and platform.partitions.ensure reports rows that
-- land there.
CREATE TABLE platform.audit_log (
  id          uuid        NOT NULL,
  actor_id    uuid,
  action      text        NOT NULL,
  target_type text,
  target_id   uuid,
  meta        jsonb       NOT NULL DEFAULT '{}',
  created_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (created_at, id)
) PARTITION BY RANGE (created_at);

CREATE TABLE platform.audit_log_default PARTITION OF platform.audit_log DEFAULT;

-- Serves an actor's audit history, newest first (admin screens, incident review).
CREATE INDEX audit_log_actor_idx ON platform.audit_log (actor_id, created_at DESC);

-- Serves the history of one target (application, user, room), newest first.
CREATE INDEX audit_log_target_idx ON platform.audit_log (target_type, target_id, created_at DESC);

-- +goose Down
-- Forward-only policy: down migrations are not used in any environment.
SELECT 1;
