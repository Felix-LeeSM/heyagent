ALTER TABLE users ADD COLUMN passkey_handle bytea UNIQUE;
ALTER TABLE invite_codes ADD COLUMN bootstrap boolean NOT NULL DEFAULT false;
ALTER TABLE passkey_credentials ADD COLUMN credential jsonb;
CREATE TABLE ceremonies (
    token_hash sha256_digest PRIMARY KEY,
    session_data jsonb NOT NULL,
    code_hash sha256_digest,
    expires_at timestamptz NOT NULL
);
CREATE INDEX ceremonies_expiry ON ceremonies(expires_at);
CREATE INDEX sessions_expiry ON sessions(expires_at);
