-- +goose Up
ALTER TABLE platform.media_objects
  ADD COLUMN scan_state text NOT NULL DEFAULT 'pending'
  CHECK (scan_state IN ('pending','passed','failed','skipped'));

-- +goose Down
-- Forward-only policy: down migrations are not used in any environment.
SELECT 1;
