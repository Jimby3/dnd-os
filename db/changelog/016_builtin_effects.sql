--liquibase formatted sql

--changeset jimby:016-builtin-effects
INSERT INTO assets (name,kind,visibility,image_path,mime_type) VALUES
('Fire','effect','builtin','/effects/fire.svg','image/svg+xml'),
('Cold','effect','builtin','/effects/cold.svg','image/svg+xml'),
('Acid','effect','builtin','/effects/acid.svg','image/svg+xml'),
('Lightning','effect','builtin','/effects/lightning.svg','image/svg+xml'),
('Necrotic','effect','builtin','/effects/necrotic.svg','image/svg+xml'),
('Radiant','effect','builtin','/effects/radiant.svg','image/svg+xml'),
('Darkness','effect','builtin','/effects/darkness.svg','image/svg+xml');
