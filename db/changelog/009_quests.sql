--liquibase formatted sql

--changeset dnd-os:009-quests
CREATE TABLE quests (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id uuid NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
    title text NOT NULL CHECK (length(btrim(title)) > 0),
    description text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active','completed','failed')),
    hidden boolean NOT NULL DEFAULT false,
    sort_order integer NOT NULL DEFAULT 0
);

CREATE TABLE quest_objectives (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    quest_id uuid NOT NULL REFERENCES quests(id) ON DELETE CASCADE,
    text text NOT NULL CHECK (length(btrim(text)) > 0),
    done boolean NOT NULL DEFAULT false,
    hidden boolean NOT NULL DEFAULT false,
    sort_order integer NOT NULL DEFAULT 0
);
CREATE INDEX quests_campaign_order ON quests(campaign_id, sort_order, id);
CREATE INDEX quest_objectives_order ON quest_objectives(quest_id, sort_order, id);
