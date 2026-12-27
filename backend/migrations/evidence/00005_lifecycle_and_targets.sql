-- +goose Up
-- D-41: Keep evidence.evidence_items strictly append-only; store archive/withdraw
-- and selective public visibility state in a companion table.
CREATE TABLE IF NOT EXISTS evidence.item_lifecycle (
  evidence_id     uuid        PRIMARY KEY REFERENCES evidence.evidence_items(id),
  lifecycle_state text        NOT NULL DEFAULT 'active' CHECK (lifecycle_state IN ('active','archived','withdrawn')),
  is_public       boolean     NOT NULL DEFAULT false,
  updated_at      timestamptz NOT NULL DEFAULT now()
);

-- D-31: Reuse one Evidence item across multiple Career Targets without
-- duplicating the underlying file or evidence row.
CREATE TABLE IF NOT EXISTS evidence.target_links (
  evidence_id uuid        NOT NULL REFERENCES evidence.evidence_items(id),
  target_id   uuid        NOT NULL,
  relevance   text        NOT NULL DEFAULT 'primary',
  linked_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (evidence_id, target_id)
);
CREATE INDEX IF NOT EXISTS target_links_target_idx
  ON evidence.target_links (target_id, evidence_id);

-- +goose Down
SELECT 1;
