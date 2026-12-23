-- +goose Up
CREATE SCHEMA IF NOT EXISTS admin;

CREATE TABLE admin.reports (
  id          uuid PRIMARY KEY,
  reporter_id uuid NOT NULL,
  target_type text NOT NULL CHECK (target_type IN ('user','room','message','review','submission')),
  target_id   uuid NOT NULL,
  reason      text NOT NULL,
  details     text,
  state       text NOT NULL DEFAULT 'open' CHECK (state IN ('open','reviewing','actioned','dismissed')),
  handled_by  uuid,
  created_at  timestamptz NOT NULL DEFAULT now(),
  handled_at  timestamptz
);
CREATE INDEX reports_state_idx ON admin.reports (state, created_at);
