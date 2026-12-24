-- +goose Up
CREATE SCHEMA IF NOT EXISTS notify;

-- notify: inbox, per-user sync log and cursor, devices, preferences and delivery log (03-database §12).

CREATE TABLE notify.user_cursor (
  user_id  uuid PRIMARY KEY,
  next_seq bigint NOT NULL DEFAULT 1
);

CREATE TABLE notify.notifications (
  id         uuid        NOT NULL,
  user_id    uuid        NOT NULL,
  seq        bigint      NOT NULL,
  type       text        NOT NULL,
  payload    jsonb       NOT NULL,
  dedupe_key text,
  created_at timestamptz NOT NULL DEFAULT now(),
  read_at    timestamptz,
  PRIMARY KEY (created_at, id)
) PARTITION BY RANGE (created_at);
CREATE TABLE notify.notifications_default PARTITION OF notify.notifications DEFAULT;
CREATE INDEX notifications_user_seq_idx ON notify.notifications (user_id, seq DESC);
CREATE INDEX notifications_dedupe_idx ON notify.notifications (user_id, dedupe_key) WHERE dedupe_key IS NOT NULL;

CREATE TABLE notify.sync_log (
  user_id    uuid        NOT NULL,
  seq        bigint      NOT NULL,
  entity     text        NOT NULL,
  entity_id  uuid        NOT NULL,
  op         text        NOT NULL CHECK (op IN ('upsert','delete')),
  version    int         NOT NULL,
  changed_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (changed_at, user_id, seq)
) PARTITION BY RANGE (changed_at);
CREATE TABLE notify.sync_log_default PARTITION OF notify.sync_log DEFAULT;
CREATE INDEX sync_log_user_seq_idx ON notify.sync_log (user_id, seq);

CREATE TABLE notify.devices (
  id        uuid PRIMARY KEY,
  user_id   uuid NOT NULL,
  platform  text NOT NULL CHECK (platform IN ('web_push')),
  endpoint  text NOT NULL,
  p256dh    text NOT NULL,
  auth      text NOT NULL,
  last_seen timestamptz NOT NULL DEFAULT now(),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (user_id, endpoint)
);

CREATE TABLE notify.preferences (
  user_id     uuid NOT NULL,
  type        text NOT NULL,
  channel     text NOT NULL CHECK (channel IN ('inapp','push','email')),
  enabled     boolean NOT NULL DEFAULT true,
  quiet_start time,
  quiet_end   time,
  PRIMARY KEY (user_id, type, channel)
);

-- Idempotency ledger for offline sync mutations (M11-T4).
CREATE TABLE notify.sync_mutations (
  user_id    uuid NOT NULL,
  mutation_id uuid NOT NULL,
  kind       text NOT NULL,
  applied_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, mutation_id)
);

-- Best-effort delivery attempts; the inbox row stays the source of truth.
CREATE TABLE notify.deliveries (
  id              uuid PRIMARY KEY,
  notification_id uuid NOT NULL,
  user_id         uuid NOT NULL,
  channel         text NOT NULL CHECK (channel IN ('ws','push','email')),
  device_id       uuid,
  state           text NOT NULL DEFAULT 'pending' CHECK (state IN ('pending','sent','failed','cancelled','skipped')),
  attempts        int NOT NULL DEFAULT 0,
  last_error      text,
  scheduled_at    timestamptz NOT NULL DEFAULT now(),
  sent_at         timestamptz,
  created_at      timestamptz NOT NULL DEFAULT now(),
  UNIQUE NULLS NOT DISTINCT (notification_id, channel, device_id)
);
CREATE INDEX deliveries_pending_idx ON notify.deliveries (scheduled_at) WHERE state = 'pending';
