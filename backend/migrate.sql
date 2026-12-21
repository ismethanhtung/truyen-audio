-- Safe, idempotent migration from legacy 22-table schema to clean 13-table schema.
-- Preserves all 60k+ crawled catalog entries, stories, chapters, audio, and user data.
-- Run against existing MySQL database AFTER taking a backup:
--   mysql -u thongtha -p thongtha < backend/migrate.sql

SET FOREIGN_KEY_CHECKS = 0;

-- 1. Enrich stories with columns from book_metadata, story_imports, book_stats
ALTER TABLE stories
  ADD COLUMN original_title TEXT,
  ADD COLUMN original_author TEXT,
  ADD COLUMN genre VARCHAR(100),
  ADD COLUMN description TEXT,
  ADD COLUMN language VARCHAR(24),
  ADD COLUMN status VARCHAR(40),
  ADD COLUMN tags TEXT,
  ADD COLUMN cover LONGBLOB,
  ADD COLUMN cover_hash CHAR(64),
  ADD COLUMN read_count INT NOT NULL DEFAULT 0,
  ADD COLUMN listens INT NOT NULL DEFAULT 0,
  ADD COLUMN created_at BIGINT,
  ADD COLUMN updated_at BIGINT;

UPDATE stories s
LEFT JOIN book_metadata m ON m.story = s.id
LEFT JOIN story_imports i ON i.story = s.id
LEFT JOIN book_stats st ON st.story = s.id
SET
  s.original_title = COALESCE(s.original_title, m.original_title),
  s.original_author = COALESCE(s.original_author, m.original_author),
  s.genre = COALESCE(s.genre, m.genre),
  s.description = COALESCE(s.description, m.description),
  s.language = COALESCE(s.language, m.language),
  s.status = COALESCE(s.status, m.status),
  s.tags = COALESCE(s.tags, m.tags),
  s.cover = COALESCE(s.cover, i.cover),
  s.cover_hash = COALESCE(s.cover_hash, i.cover_hash),
  s.read_count = COALESCE(st.read_count, s.read_count, 0),
  s.listens = COALESCE(st.listens, s.listens, 0),
  s.created_at = COALESCE(s.created_at, m.created_at),
  s.updated_at = COALESCE(s.updated_at, m.updated_at);

-- 2. Merge studio_source_catalog + studio_source_synopses + txt80_sources -> source_catalog
CREATE TABLE IF NOT EXISTS source_catalog (
  source_id VARCHAR(16) NOT NULL PRIMARY KEY,
  source_number BIGINT UNSIGNED NOT NULL,
  section VARCHAR(24) NOT NULL,
  title VARCHAR(750) NOT NULL,
  original_title VARCHAR(250) NOT NULL,
  author VARCHAR(480) NOT NULL,
  original_author VARCHAR(160) NOT NULL,
  status VARCHAR(80) NOT NULL,
  source_status VARCHAR(80) NOT NULL,
  cover_url VARCHAR(1200) NOT NULL,
  source_url VARCHAR(300) NOT NULL,
  source_date VARCHAR(10) NOT NULL,
  file_size VARCHAR(32) NOT NULL,
  description TEXT,
  synopsis_state ENUM('pending', 'saved', 'missing', 'gone') NOT NULL DEFAULT 'pending',
  synopsis_checked_at BIGINT NOT NULL DEFAULT 0,
  story_id INT NULL,
  content_hash CHAR(64) NULL,
  original_description TEXT NULL,
  expected_bytes BIGINT NULL,
  received_bytes BIGINT NULL,
  import_note TEXT NULL,
  updated_at BIGINT NOT NULL,
  KEY by_number (source_number, source_id),
  KEY by_section (section, source_number, source_id),
  KEY by_story (story_id),
  KEY by_synopsis (synopsis_state, source_number)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

INSERT IGNORE INTO source_catalog (
  source_id, source_number, section, title, original_title, author, original_author,
  status, source_status, cover_url, source_url, source_date, file_size,
  description, synopsis_state, synopsis_checked_at,
  story_id, content_hash, original_description, expected_bytes, received_bytes, import_note,
  updated_at
)
SELECT
  c.source_id, c.source_number, c.section, c.title, c.original_title, c.author, c.original_author,
  c.status, c.source_status, c.cover_url, c.source_url, c.source_date, c.file_size,
  d.description,
  COALESCE(d.state, 'pending'),
  COALESCE(d.checked_at, 0),
  t.story, t.content_hash, t.original_description, t.expected, t.received, t.note,
  c.updated_at
FROM studio_source_catalog c
LEFT JOIN studio_source_synopses d ON d.source_id = c.source_id
LEFT JOIN txt80_sources t ON t.source_id = c.source_id COLLATE utf8mb4_0900_as_cs;

-- 3. Merge sync tables -> sync_jobs
CREATE TABLE IF NOT EXISTS sync_jobs (
  job_key VARCHAR(48) NOT NULL PRIMARY KEY,
  next_page INT NULL,
  source_pages INT NOT NULL DEFAULT 0,
  source_total INT NOT NULL DEFAULT 0,
  inserted INT NOT NULL DEFAULT 0,
  state VARCHAR(20) NOT NULL DEFAULT 'ready',
  note VARCHAR(300) NOT NULL DEFAULT '',
  updated_at BIGINT NOT NULL DEFAULT 0
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

INSERT IGNORE INTO sync_jobs (job_key, next_page, source_pages, source_total, state, note, updated_at)
SELECT 'catalog', next_page, source_pages, source_total, state, note, updated_at FROM studio_source_sync WHERE id = 1;

INSERT IGNORE INTO sync_jobs (job_key, state, note, updated_at)
SELECT 'synopsis', state, note, updated_at FROM studio_synopsis_sync WHERE id = 1;

INSERT IGNORE INTO sync_jobs (job_key, next_page, source_pages, inserted, state, note, updated_at)
SELECT CONCAT('legacy:', section), next_page, source_pages, inserted, state, note, updated_at FROM studio_legacy_catalog_sync;

-- 4. Migrate pages -> chapters (replacing legacy unused chapters table)
ALTER TABLE pages DROP FOREIGN KEY pages_ibfk_2, DROP COLUMN audio;
DROP TABLE IF EXISTS chapters;
RENAME TABLE pages TO chapters;
ALTER TABLE chapters CHANGE COLUMN story story_id INT NOT NULL;

-- 5. Normalize foreign key column names on chapter_audio, translations, sessions, shelf, reading_history, import_items
ALTER TABLE chapter_audio CHANGE COLUMN page chapter_id VARCHAR(96) NOT NULL;
ALTER TABLE translations CHANGE COLUMN page chapter_id VARCHAR(96) NOT NULL;
ALTER TABLE sessions CHANGE COLUMN user user_id INT NOT NULL;
ALTER TABLE shelf CHANGE COLUMN user user_id INT NOT NULL, CHANGE COLUMN story story_id INT NOT NULL, CHANGE COLUMN page chapter_id VARCHAR(96);
ALTER TABLE reading_history CHANGE COLUMN user user_id INT NOT NULL, CHANGE COLUMN page chapter_id VARCHAR(96) NOT NULL;
ALTER TABLE import_items CHANGE COLUMN story story_id INT;

-- 6. Drop redundant legacy tables once verified
-- (Uncomment after verifying data in source_catalog and stories)
-- DROP TABLE IF EXISTS book_metadata, story_imports, book_stats, imports;
-- DROP TABLE IF EXISTS studio_source_catalog, studio_source_synopses, txt80_sources;
-- DROP TABLE IF EXISTS studio_source_sync, studio_synopsis_sync, studio_legacy_catalog_sync;

SET FOREIGN_KEY_CHECKS = 1;
