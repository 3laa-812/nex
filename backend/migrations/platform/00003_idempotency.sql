-- +goose Up
-- Idempotency keys for unsafe POSTs (M1-T2, backend design §6).
-- A key stores the outcome of the first attempt, so a client that loses its
-- connection can retry without a second effect. Keys live 48 hours and an
-- hourly job removes old ones.
CREATE TABLE platform.idempotency_keys (
  user_id         uuid        NOT NULL,
  key             text        NOT NULL,
  route           text        NOT NULL,
  request_hash    bytea       NOT NULL,
  state           text        NOT NULL CHECK (state IN ('in_progress','completed')),
  response_status int,
  response_body   jsonb,
  locked_until    timestamptz,
  created_at      timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, key),
  CHECK (state <> 'completed' OR response_status IS NOT NULL)
);

-- Serves the retention sweep (delete rows older than 48 hours).
CREATE INDEX idempotency_keys_created_idx ON platform.idempotency_keys (created_at);

-- +goose Down
-- Forward-only policy: down migrations are not used in any environment.
SELECT 1;
