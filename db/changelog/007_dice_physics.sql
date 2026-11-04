--liquibase formatted sql

--changeset jimby:006-dice-physics
ALTER TABLE dice_rolls
    ADD COLUMN hidden boolean NOT NULL DEFAULT false,
    ADD COLUMN mode text NOT NULL DEFAULT '',
    ADD COLUMN kept_index integer NOT NULL DEFAULT 0,
    ADD COLUMN throws jsonb,
    ADD CONSTRAINT dice_rolls_mode_valid CHECK (mode IN ('', 'adv', 'dis'));
