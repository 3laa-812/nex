-- +goose Up
-- Image uploads gain a thumbnail key. The media.process job writes a small
-- JPEG next to the original object and records its key here. Null until the
-- job finishes (or for non-image uploads).
ALTER TABLE platform.media_objects
  ADD COLUMN thumbnail_key text;

-- +goose Down
-- Forward-only policy: down migrations are not used in any environment.
SELECT 1;
