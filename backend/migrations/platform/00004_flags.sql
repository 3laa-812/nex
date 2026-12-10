-- +goose Up
-- Feature flags evaluated in memory (backend design §19, ADR-0013).
-- Every flag has an owner and an expiry; the client only ever receives a
-- resolved boolean, never the rules.
CREATE TABLE platform.flags (
  key         text PRIMARY KEY,
  kind        text NOT NULL CHECK (kind IN ('release','ops','experiment')),
  enabled     boolean NOT NULL DEFAULT false,
  rollout_bps int NOT NULL DEFAULT 0 CHECK (rollout_bps BETWEEN 0 AND 10000),
  rules       jsonb NOT NULL DEFAULT '[]',
  owner       text NOT NULL,
  expires_at  date,
  version     int NOT NULL DEFAULT 1,
  updated_at  timestamptz NOT NULL DEFAULT now()
);

-- Lets the snapshot loader poll cheaply and lets an audit query order changes.
CREATE INDEX flags_updated_idx ON platform.flags (updated_at);

-- +goose Down
-- Forward-only policy: down migrations are not used in any environment.
SELECT 1;
