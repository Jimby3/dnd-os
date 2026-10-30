--liquibase formatted sql

--changeset jimby:002-auth-invites
ALTER TABLE accounts ADD COLUMN password_hash text NULL;

CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY,
    account_id uuid NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE campaign_invites (
    token_hash bytea PRIMARY KEY,
    campaign_id uuid NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    role text NOT NULL CHECK (role IN ('dm', 'player')),
    created_by uuid NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    used_at timestamptz NULL,
    used_by uuid NULL REFERENCES accounts (id) ON DELETE SET NULL
);
