--liquibase formatted sql

--changeset jimby:010-chat-messages
CREATE TABLE chat_messages (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    campaign_id uuid NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    sender_account_id uuid NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    sender_name text NOT NULL,
    text text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT chat_messages_name_not_empty CHECK (btrim(sender_name) <> ''),
    CONSTRAINT chat_messages_text_length CHECK (char_length(btrim(text)) BETWEEN 1 AND 1000)
);

CREATE TABLE chat_recipients (
    message_id uuid NOT NULL REFERENCES chat_messages (id) ON DELETE CASCADE,
    account_id uuid NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    PRIMARY KEY (message_id, account_id)
);

CREATE INDEX chat_messages_campaign_recent ON chat_messages (campaign_id, created_at DESC, id DESC);
