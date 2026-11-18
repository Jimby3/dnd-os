--liquibase formatted sql

--changeset jimby:014-member-activity
ALTER TABLE campaign_memberships ADD COLUMN last_seen_at timestamptz;
