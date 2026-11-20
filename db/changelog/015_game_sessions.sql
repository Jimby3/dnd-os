--liquibase formatted sql

--changeset dnd-os:015-game-sessions
CREATE TABLE game_sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id uuid NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
    title text NOT NULL CHECK (length(btrim(title)) > 0),
    starts_at timestamptz NOT NULL,
    ends_at timestamptz,
    notes text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled','cancelled')),
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT game_sessions_end_after_start CHECK (ends_at IS NULL OR ends_at > starts_at)
);
CREATE INDEX game_sessions_campaign_start ON game_sessions(campaign_id, starts_at, id);

CREATE TABLE game_session_rsvps (
    game_session_id uuid NOT NULL REFERENCES game_sessions(id) ON DELETE CASCADE,
    account_id uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    response text NOT NULL CHECK (response IN ('yes','no','maybe')),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (game_session_id, account_id)
);
