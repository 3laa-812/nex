-- +goose Up
ALTER TABLE rooms.sessions ADD COLUMN reminded_at timestamptz;
CREATE INDEX sessions_scheduled_idx ON rooms.sessions (starts_at) WHERE state = 'scheduled';
CREATE INDEX sessions_running_idx ON rooms.sessions (started_at) WHERE state = 'running';

-- +goose Down
DROP INDEX rooms.sessions_running_idx;
DROP INDEX rooms.sessions_scheduled_idx;
ALTER TABLE rooms.sessions DROP COLUMN reminded_at;
