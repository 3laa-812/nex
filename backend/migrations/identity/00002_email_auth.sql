-- +goose Up
-- Email/password authentication (FR-AUTH-01, MVP scope decision 10).
-- Credentials live in a separate table so the users table and its queries stay
-- unchanged for Google-only accounts. Verification and reset tokens are stored
-- as SHA-256 hashes, expire and are single use.

CREATE TABLE identity.email_credentials (
  user_id           uuid        PRIMARY KEY REFERENCES identity.users(id) ON DELETE CASCADE,
  password_hash     text        NOT NULL,
  email_verified_at timestamptz,
  created_at        timestamptz NOT NULL DEFAULT now(),
  updated_at        timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER email_credentials_touch_updated_at
BEFORE UPDATE ON identity.email_credentials
FOR EACH ROW EXECUTE FUNCTION platform.touch_updated_at();

CREATE TABLE identity.email_tokens (
  id         uuid        PRIMARY KEY,
  user_id    uuid        NOT NULL REFERENCES identity.users(id) ON DELETE CASCADE,
  purpose    text        NOT NULL CHECK (purpose IN ('verify_email','reset_password')),
  token_hash bytea       NOT NULL UNIQUE,
  expires_at timestamptz NOT NULL,
  used_at    timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);

-- Serves invalidation of outstanding tokens for one user and purpose.
CREATE INDEX email_tokens_user_purpose_idx
  ON identity.email_tokens (user_id, purpose) WHERE used_at IS NULL;

-- +goose Down
-- Forward-only policy: down migrations are not used in any environment.
SELECT 1;
