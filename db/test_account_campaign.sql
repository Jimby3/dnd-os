\set ON_ERROR_STOP on
BEGIN;

DO $$
DECLARE
    v_account_owner uuid := gen_random_uuid();
    v_account_dm uuid := gen_random_uuid();
    v_account_player uuid := gen_random_uuid();
    v_campaign_id uuid := gen_random_uuid();
BEGIN
    INSERT INTO accounts (id, email, display_name) VALUES
        (v_account_owner, 'task300-owner@example.invalid', 'Task 300 owner'),
        (v_account_dm, 'task300-dm@example.invalid', 'Task 300 DM'),
        (v_account_player, 'task300-player@example.invalid', 'Task 300 player');

    INSERT INTO campaigns (id, name, owner_account_id)
    VALUES (v_campaign_id, 'Task 300 check', v_account_owner);

    INSERT INTO campaign_memberships (campaign_id, account_id, role) VALUES
        (v_campaign_id, v_account_dm, 'dm'),
        (v_campaign_id, v_account_player, 'player');

    IF (SELECT count(*) FROM campaign_memberships WHERE campaign_memberships.campaign_id = v_campaign_id) <> 2 THEN
        RAISE EXCEPTION 'Expected two campaign memberships';
    END IF;
    IF NOT EXISTS (SELECT 1 FROM campaigns WHERE campaigns.id = v_campaign_id AND owner_account_id = v_account_owner) THEN
        RAISE EXCEPTION 'Expected campaign owner association';
    END IF;
END
$$;

ROLLBACK;
