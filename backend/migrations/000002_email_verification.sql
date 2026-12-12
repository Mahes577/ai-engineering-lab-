-- +goose Up
ALTER TABLE users ADD COLUMN email_verified_at TIMESTAMPTZ;
CREATE TABLE email_verification_tokens (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash BYTEA NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    consumed_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT email_verification_expiry CHECK (expires_at > created_at)
);
CREATE INDEX email_verification_user_idx ON email_verification_tokens(user_id, created_at DESC);
CREATE INDEX email_verification_expiry_idx ON email_verification_tokens(expires_at)
    WHERE consumed_at IS NULL AND revoked_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS email_verification_tokens;
ALTER TABLE users DROP COLUMN IF EXISTS email_verified_at;
