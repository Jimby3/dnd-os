--liquibase formatted sql

--changeset jimby:001-accounts-campaigns
CREATE TABLE accounts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text NOT NULL UNIQUE,
    display_name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT accounts_email_normalized CHECK (email = lower(btrim(email))),
    CONSTRAINT accounts_email_not_empty CHECK (email <> ''),
    CONSTRAINT accounts_display_name_not_empty CHECK (btrim(display_name) <> '')
);

CREATE TABLE campaigns (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    owner_account_id uuid NOT NULL REFERENCES accounts (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT campaigns_name_not_empty CHECK (btrim(name) <> '')
);

CREATE TABLE campaign_memberships (
    campaign_id uuid NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    account_id uuid NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    role text NOT NULL CHECK (role IN ('dm', 'player')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (campaign_id, account_id)
);
