-- +goose Up
-- D-09: Weekly Digest idempotency ledger ensuring at most one digest per user per ISO week.
CREATE TABLE IF NOT EXISTS notify.digest_deliveries (
  user_id    uuid        NOT NULL,
  period_key text        NOT NULL,
  locale     text        NOT NULL DEFAULT 'ar',
  sent_at    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, period_key)
);

-- +goose Down
SELECT 1;
