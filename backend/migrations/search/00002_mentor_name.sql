-- +goose Up
ALTER TABLE search.mentor_docs ADD COLUMN IF NOT EXISTS name text NOT NULL DEFAULT '';
-- +goose Down
ALTER TABLE search.mentor_docs DROP COLUMN IF EXISTS name;