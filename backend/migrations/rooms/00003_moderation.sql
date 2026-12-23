-- +goose Up
ALTER TABLE rooms.members ADD COLUMN muted boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE rooms.members DROP COLUMN muted;
