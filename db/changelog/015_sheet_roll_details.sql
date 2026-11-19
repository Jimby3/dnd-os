--liquibase formatted sql

--changeset jimby:015-sheet-roll-details
ALTER TABLE dice_rolls ADD COLUMN sheet_details jsonb;
