-- +goose Up
-- Extensions used across modules (backend design §5).
CREATE EXTENSION IF NOT EXISTS btree_gist; -- EXCLUDE constraints on bookings
CREATE EXTENSION IF NOT EXISTS pg_trgm;    -- fuzzy search
CREATE EXTENSION IF NOT EXISTS citext;     -- case-insensitive emails

-- One schema per module. Modules never read each other's tables directly;
-- they call the owning module's app service or consume its events.
CREATE SCHEMA IF NOT EXISTS platform;
CREATE SCHEMA IF NOT EXISTS identity;
CREATE SCHEMA IF NOT EXISTS catalog;
CREATE SCHEMA IF NOT EXISTS learning;
CREATE SCHEMA IF NOT EXISTS sim;
CREATE SCHEMA IF NOT EXISTS mission;
CREATE SCHEMA IF NOT EXISTS verify;
CREATE SCHEMA IF NOT EXISTS evidence;
CREATE SCHEMA IF NOT EXISTS mentoring;
CREATE SCHEMA IF NOT EXISTS rooms;
CREATE SCHEMA IF NOT EXISTS notify;
CREATE SCHEMA IF NOT EXISTS payment;
CREATE SCHEMA IF NOT EXISTS search;
CREATE SCHEMA IF NOT EXISTS admin;
CREATE SCHEMA IF NOT EXISTS employer;
CREATE SCHEMA IF NOT EXISTS media;     -- shared upload registry (media.objects)

-- Shared trigger: keep updated_at honest.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION platform.touch_updated_at() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  NEW.updated_at := now();
  RETURN NEW;
END $$;
-- +goose StatementEnd

-- +goose Down
-- Forward-only policy: down migrations are not used in any environment.
SELECT 1;
