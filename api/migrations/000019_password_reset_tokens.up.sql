-- Tokens for password reset and invitation "set your password" flows. Global
-- (no RLS): the forgot-password flow runs pre-authentication, so lookups happen
-- without a tenant context, exactly like refresh_tokens. Tokens are 32 bytes of
-- CSPRNG output, stored only as a SHA-256 hash, single-use, and time-limited.
CREATE TABLE password_reset_tokens (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT        UNIQUE NOT NULL,
    purpose    TEXT        NOT NULL DEFAULT 'reset', -- 'reset' | 'invite'
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_password_reset_tokens_hash ON password_reset_tokens(token_hash);
CREATE INDEX idx_password_reset_tokens_user ON password_reset_tokens(user_id);
