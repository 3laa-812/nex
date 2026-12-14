-- +goose Up
-- A media row joins a submission when the student submits. Media that a
-- submission already uses no longer counts as staged work, so the 100 MB
-- staging cap frees up once the file is in a submission.
ALTER TABLE platform.media_objects ADD COLUMN submission_id uuid;

CREATE INDEX media_objects_staged_idx ON platform.media_objects (owner_id)
  WHERE state IN ('pending', 'available') AND submission_id IS NULL;

-- +goose Down
DROP INDEX IF EXISTS platform.media_objects_staged_idx;
ALTER TABLE platform.media_objects DROP COLUMN submission_id;
