--liquibase formatted sql

--changeset dnd-os:011-scenes
ALTER TABLE encounter_presets RENAME TO scenes;
ALTER INDEX encounter_presets_campaign_created RENAME TO scenes_campaign_created;
ALTER INDEX encounter_presets_pkey RENAME TO scenes_pkey;
ALTER TABLE scenes RENAME CONSTRAINT encounter_presets_campaign_id_name_key TO scenes_campaign_id_name_key;
ALTER TABLE scenes RENAME CONSTRAINT encounter_presets_campaign_id_fkey TO scenes_campaign_id_fkey;

ALTER TABLE scenes RENAME CONSTRAINT encounter_presets_name_check TO scenes_name_check;

ALTER TABLE campaigns ADD COLUMN active_scene_id uuid REFERENCES scenes(id) ON DELETE SET NULL;

-- Each campaign with a saved live table gets a scene that holds it.
WITH created AS (
    INSERT INTO scenes (campaign_id, name, state)
    SELECT rs.campaign_id,
           CASE WHEN EXISTS (SELECT 1 FROM scenes s WHERE s.campaign_id = rs.campaign_id AND s.name = 'Current table')
                THEN 'Current table (live)' ELSE 'Current table' END,
           rs.state
    FROM room_state rs
    RETURNING id, campaign_id
)
UPDATE campaigns c SET active_scene_id = created.id FROM created WHERE c.id = created.campaign_id;
