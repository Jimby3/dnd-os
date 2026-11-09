--liquibase formatted sql

--changeset dnd-os:009-encounter-presets
CREATE TABLE encounter_presets (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id uuid NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
    name text NOT NULL CHECK (length(btrim(name)) BETWEEN 1 AND 100),
    state jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (campaign_id, name)
);

CREATE INDEX encounter_presets_campaign_created ON encounter_presets(campaign_id, created_at, id);
