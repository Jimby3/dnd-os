--liquibase formatted sql

--changeset jimby:012-sample-art
ALTER TABLE assets ADD COLUMN grid_size int, ADD COLUMN grid_offset_x int NOT NULL DEFAULT 0, ADD COLUMN grid_offset_y int NOT NULL DEFAULT 0, ADD COLUMN category text;
-- The old placeholder rows leave the pickers. Rooms that placed them keep their images (see assetImage).
UPDATE assets SET deleted_at = now() WHERE visibility = 'builtin' AND deleted_at IS NULL;
INSERT INTO assets (name,kind,visibility,image_path,mime_type,grid_size,grid_offset_x,grid_offset_y,category) VALUES
('Roadside Inn','map','builtin','/maps/tavern-roadside-inn-48x27.webp','image/webp',80,0,0,NULL),
('Lich''s Tomb','map','builtin','/maps/dungeon-lich-tomb-48x27.webp','image/webp',80,0,0,NULL),
('Forest Road Ambush','map','builtin','/maps/forest-road-ambush-48x27.webp','image/webp',80,0,0,NULL),
('Dwarven Forge Cavern','map','builtin','/maps/cavern-dwarven-forge-24x36.webp','image/webp',96,0,0,NULL),
('Fighter','token','builtin','/tokens/fighter.webp','image/webp',NULL,0,0,'hero'),
('Wizard','token','builtin','/tokens/wizard.webp','image/webp',NULL,0,0,'hero'),
('Rogue','token','builtin','/tokens/rogue.webp','image/webp',NULL,0,0,'hero'),
('Cleric','token','builtin','/tokens/cleric.webp','image/webp',NULL,0,0,'hero'),
('Ranger','token','builtin','/tokens/ranger.webp','image/webp',NULL,0,0,'hero'),
('Barbarian','token','builtin','/tokens/barbarian.webp','image/webp',NULL,0,0,'hero'),
('Bard','token','builtin','/tokens/bard.webp','image/webp',NULL,0,0,'hero'),
('Paladin','token','builtin','/tokens/paladin.webp','image/webp',NULL,0,0,'hero'),
('Goblin','token','builtin','/tokens/goblin.webp','image/webp',NULL,0,0,'monster'),
('Orc','token','builtin','/tokens/orc.webp','image/webp',NULL,0,0,'monster'),
('Skeleton','token','builtin','/tokens/skeleton.webp','image/webp',NULL,0,0,'monster'),
('Zombie','token','builtin','/tokens/zombie.webp','image/webp',NULL,0,0,'monster'),
('Wolf','token','builtin','/tokens/wolf.webp','image/webp',NULL,0,0,'monster'),
('Giant Spider','token','builtin','/tokens/giant-spider.webp','image/webp',NULL,0,0,'monster'),
('Ogre','token','builtin','/tokens/ogre.webp','image/webp',NULL,0,0,'monster'),
('Dragon','token','builtin','/tokens/dragon.webp','image/webp',NULL,0,0,'monster'),
('Bandit','token','builtin','/tokens/bandit.webp','image/webp',NULL,0,0,'monster'),
('Cultist','token','builtin','/tokens/cultist.webp','image/webp',NULL,0,0,'monster'),
('Minotaur','token','builtin','/tokens/minotaur.webp','image/webp',NULL,0,0,'monster'),
('Ghost','token','builtin','/tokens/ghost.webp','image/webp',NULL,0,0,'monster');
