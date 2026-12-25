-- +goose Up
CREATE TABLE identity.account_exports (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES identity.users(id) ON DELETE CASCADE,
    status text NOT NULL CHECK (status IN ('queued','running','ready','failed','expired')),
    data jsonb,
    download_token_hash text,
    created_at timestamptz NOT NULL DEFAULT now(),
    ready_at timestamptz,
    expires_at timestamptz,
    error text
);

CREATE INDEX account_exports_user_idx
    ON identity.account_exports (user_id, created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS identity.account_exports;
