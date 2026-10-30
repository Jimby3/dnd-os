--liquibase formatted sql

--changeset jimby:004-dice-rolls
CREATE TABLE dice_rolls (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id uuid NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    roller_account_id uuid REFERENCES accounts (id) ON DELETE SET NULL,
    roller_name text NOT NULL,
    expression text NOT NULL,
    die_faces integer[] NOT NULL,
    modifier integer NOT NULL,
    total integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT dice_rolls_name_not_empty CHECK (btrim(roller_name) <> ''),
    CONSTRAINT dice_rolls_face_count CHECK (cardinality(die_faces) BETWEEN 1 AND 20)
);

CREATE INDEX dice_rolls_campaign_recent ON dice_rolls (campaign_id, created_at DESC, id DESC);
