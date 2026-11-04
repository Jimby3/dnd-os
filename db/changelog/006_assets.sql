--liquibase formatted sql

--changeset jimby:006-assets
CREATE TABLE assets (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    kind text NOT NULL CHECK (kind IN ('map','token','effect','prop')),
    owner_account_id uuid REFERENCES accounts(id) ON DELETE SET NULL,
    upload_campaign_id uuid REFERENCES campaigns(id) ON DELETE SET NULL,
    visibility text NOT NULL CHECK (visibility IN ('shared','private','builtin')),
    image_path text NOT NULL,
    mime_type text NOT NULL,
    deleted_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX assets_search_idx ON assets (visibility, kind, lower(name));
CREATE TABLE asset_favorites (
    account_id uuid NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    asset_id uuid NOT NULL REFERENCES assets(id) ON DELETE CASCADE,
    PRIMARY KEY (account_id, asset_id)
);
INSERT INTO assets (name,kind,visibility,image_path,mime_type) VALUES
('Ashen Keep','map','builtin','/maps/ashen-keep.svg','image/svg+xml'),
('Frost Cavern','map','builtin','/maps/frost-cavern.svg','image/svg+xml'),
('Goblin','token','builtin','/tokens/goblin.svg','image/svg+xml'),
('Knight','token','builtin','/tokens/knight.svg','image/svg+xml'),
('Mage','token','builtin','/tokens/mage.svg','image/svg+xml'),
('Orc','token','builtin','/tokens/orc.svg','image/svg+xml'),
('Ranger','token','builtin','/tokens/ranger.svg','image/svg+xml'),
('Skeleton','token','builtin','/tokens/skeleton.svg','image/svg+xml');
