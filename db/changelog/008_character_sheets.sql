--liquibase formatted sql

--changeset dnd-os:008-character-sheets
CREATE TABLE character_sheets (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_account_id uuid NOT NULL REFERENCES accounts(id),
    campaign_id uuid REFERENCES campaigns(id),
    rules_version integer NOT NULL CHECK (rules_version IN (2014, 2024)),
    data jsonb NOT NULL,
    revision integer NOT NULL DEFAULT 1 CHECK (revision > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    archived_at timestamptz,
    CONSTRAINT archived_sheet_unassigned CHECK (archived_at IS NULL OR campaign_id IS NULL)
);

CREATE UNIQUE INDEX character_sheets_one_active_per_campaign
    ON character_sheets(owner_account_id, campaign_id)
    WHERE campaign_id IS NOT NULL AND archived_at IS NULL;
