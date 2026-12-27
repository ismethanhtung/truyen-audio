-- Reset all legacy story/chapter/translation/audio/cover/catalog data on production MySQL
-- Preserves: users, sessions, dict_overrides, rights_blacklist, takedown_requests
SET FOREIGN_KEY_CHECKS = 0;

TRUNCATE TABLE reading_history;
TRUNCATE TABLE shelf;
TRUNCATE TABLE source_chapters;
TRUNCATE TABLE novel_sources;
TRUNCATE TABLE novels;
TRUNCATE TABLE chapter_audio;
TRUNCATE TABLE translations;
TRUNCATE TABLE chapters;
TRUNCATE TABLE stories;
TRUNCATE TABLE assets;
TRUNCATE TABLE source_catalog;
TRUNCATE TABLE import_items;
TRUNCATE TABLE import_runs;
TRUNCATE TABLE sync_jobs;

SET FOREIGN_KEY_CHECKS = 1;
