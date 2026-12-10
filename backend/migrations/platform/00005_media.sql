-- +goose Up
-- Uploaded files are private by default and written by the API before the bytes
-- exist in object storage. A worker job moves a row from pending to available
-- after it checks the object (backend design §14).
CREATE TABLE platform.media_objects (
  id           uuid PRIMARY KEY,
  owner_id     uuid        NOT NULL,
  kind         text        NOT NULL CHECK (kind IN ('avatar','mission_artifact','attachment')),
  object_key   text        NOT NULL UNIQUE,
  content_type text        NOT NULL,
  size_bytes   bigint      NOT NULL CHECK (size_bytes > 0),
  sha256       bytea,
  state        text        NOT NULL DEFAULT 'pending' CHECK (state IN ('pending','available','rejected','deleted')),
  created_at   timestamptz NOT NULL DEFAULT now(),
  available_at timestamptz
);

-- Lists one owner's uploads newest first.
CREATE INDEX media_objects_owner_idx ON platform.media_objects (owner_id, created_at DESC);

-- Finds stale pending uploads for platform.media.sweep.
CREATE INDEX media_objects_pending_idx ON platform.media_objects (created_at) WHERE state = 'pending';

-- +goose Down
-- Forward-only policy: down migrations are not used in any environment.
SELECT 1;
