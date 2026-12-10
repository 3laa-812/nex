-- +goose Up
-- Transactional outbox (M1-T1, backend design §15).
-- A domain event is inserted in the same transaction as the state change, so
-- the event cannot be lost and cannot exist without the change.

CREATE SEQUENCE platform.outbox_id_seq;

-- Partitioned by range on created_at (one partition per month).
-- platform.partitions.ensure creates future partitions; outbox_default is the
-- safety net and any row landing there raises an alert.
CREATE TABLE platform.outbox (
  id             bigint      NOT NULL DEFAULT nextval('platform.outbox_id_seq'),
  event_id       uuid        NOT NULL,
  aggregate      text        NOT NULL,
  aggregate_id   uuid        NOT NULL,
  agg_version    int         NOT NULL DEFAULT 1,
  type           text        NOT NULL,
  schema_version smallint    NOT NULL DEFAULT 1,
  payload        jsonb       NOT NULL,
  trace_id       text,
  created_at     timestamptz NOT NULL DEFAULT now(),
  published_at   timestamptz,
  PRIMARY KEY (created_at, id)
) PARTITION BY RANGE (created_at);

CREATE TABLE platform.outbox_default PARTITION OF platform.outbox DEFAULT;

-- Serves the relay claim: unpublished rows in id order.
CREATE INDEX outbox_unpublished_idx ON platform.outbox (id) WHERE published_at IS NULL;
-- Serves aggregate history reads (rebuilds, debugging one aggregate).
CREATE INDEX outbox_aggregate_idx ON platform.outbox (aggregate, aggregate_id, id);

-- Consumer idempotency: a consumer inserts (consumer, event_id) in the same
-- transaction as its effect. An existing row means "already handled".
CREATE TABLE platform.processed_events (
  consumer     text        NOT NULL,
  event_id     uuid        NOT NULL,
  processed_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (consumer, event_id)
);

-- Serves the retention sweep (delete rows older than 14 days).
CREATE INDEX processed_events_processed_idx ON platform.processed_events (processed_at);

-- +goose Down
-- Forward-only policy: down migrations are not used in any environment.
SELECT 1;
