CREATE TABLE IF NOT EXISTS assets (
  hash CHAR(64) PRIMARY KEY,
  size BIGINT NOT NULL,
  packed LONGBLOB NOT NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS stories (
  id INT PRIMARY KEY AUTO_INCREMENT,
  title VARCHAR(255) NOT NULL,
  author VARCHAR(200) NOT NULL,
  original_title TEXT,
  original_author TEXT,
  genre VARCHAR(100),
  description TEXT,
  language VARCHAR(24),
  status VARCHAR(40),
  tags TEXT,
  cover LONGBLOB,
  cover_hash CHAR(64),
  read_count INT NOT NULL DEFAULT 0,
  listens INT NOT NULL DEFAULT 0,
  created_at BIGINT,
  updated_at BIGINT,
  UNIQUE KEY uq_story_title_author (title, author),
  FOREIGN KEY (cover_hash) REFERENCES assets(hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS chapters (
  id VARCHAR(96) PRIMARY KEY,
  story_id INT NOT NULL,
  seq INT NOT NULL,
  title TEXT,
  body LONGTEXT,
  source TEXT,
  kind VARCHAR(128),
  published TINYINT NOT NULL DEFAULT 1,
  quality VARCHAR(32) NOT NULL DEFAULT 'ok',
  source_hash CHAR(64),
  source_number VARCHAR(255),
  chars INT,
  active_audio INT,
  UNIQUE KEY uq_published_order (story_id, (IF(published = 1, seq, NULL))),
  KEY idx_chapter_order (story_id, published, seq),
  FOREIGN KEY (story_id) REFERENCES stories(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS chapter_audio (
  id INT PRIMARY KEY AUTO_INCREMENT,
  chapter_id VARCHAR(96) NOT NULL,
  voice VARCHAR(160) NOT NULL,
  asset CHAR(64) NOT NULL,
  mime VARCHAR(100) NOT NULL,
  source_hash CHAR(64) NOT NULL,
  created_at BIGINT NOT NULL,
  UNIQUE KEY uq_chapter_voice_source (chapter_id, voice, source_hash),
  FOREIGN KEY (chapter_id) REFERENCES chapters(id),
  FOREIGN KEY (asset) REFERENCES assets(hash)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS translations (
  chapter_id VARCHAR(96) NOT NULL,
  source_hash CHAR(64) NOT NULL,
  engine VARCHAR(32) NOT NULL,
  version CHAR(64) NOT NULL,
  title TEXT NOT NULL,
  body LONGTEXT NOT NULL,
  created_at BIGINT NOT NULL,
  PRIMARY KEY (chapter_id, source_hash, engine, version),
  FOREIGN KEY (chapter_id) REFERENCES chapters(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS users (
  id INT PRIMARY KEY AUTO_INCREMENT,
  email VARCHAR(254) UNIQUE NOT NULL,
  hash VARCHAR(256),
  google VARCHAR(255) UNIQUE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS sessions (
  token CHAR(64) PRIMARY KEY,
  user_id INT NOT NULL,
  expires BIGINT NOT NULL,
  FOREIGN KEY (user_id) REFERENCES users(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS shelf (
  user_id INT NOT NULL,
  story_id INT NOT NULL,
  saved TINYINT NOT NULL DEFAULT 0,
  chapter_id VARCHAR(96),
  seconds DOUBLE NOT NULL DEFAULT 0,
  paragraph INT NOT NULL DEFAULT 0,
  updated BIGINT,
  PRIMARY KEY (user_id, story_id),
  FOREIGN KEY (user_id) REFERENCES users(id),
  FOREIGN KEY (story_id) REFERENCES stories(id),
  FOREIGN KEY (chapter_id) REFERENCES chapters(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS reading_history (
  user_id INT NOT NULL,
  chapter_id VARCHAR(96) NOT NULL,
  updated BIGINT NOT NULL,
  paragraph INT NOT NULL DEFAULT 0,
  seconds DOUBLE NOT NULL DEFAULT 0,
  PRIMARY KEY (user_id, chapter_id),
  FOREIGN KEY (user_id) REFERENCES users(id),
  FOREIGN KEY (chapter_id) REFERENCES chapters(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS source_catalog (
  source_id VARCHAR(64) NOT NULL PRIMARY KEY,
  source_provider VARCHAR(24) NOT NULL DEFAULT 'txt80',
  source_number BIGINT UNSIGNED NOT NULL,
  section VARCHAR(24) NOT NULL,
  title VARCHAR(750) NOT NULL,
  original_title VARCHAR(250) NOT NULL,
  author VARCHAR(480) NOT NULL,
  original_author VARCHAR(160) NOT NULL,
  status VARCHAR(80) NOT NULL,
  source_status VARCHAR(80) NOT NULL,
  cover_url VARCHAR(1200) NOT NULL,
  cover_state ENUM('legacy', 'clean', 'checked') NOT NULL DEFAULT 'legacy',
  source_url VARCHAR(512) NOT NULL,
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
  KEY by_synopsis (synopsis_state, source_number),
  KEY idx_catalog_pending_num (story_id, source_number DESC, source_id DESC),
  KEY idx_catalog_pending_sec (story_id, section, source_number DESC, source_id DESC),
  KEY idx_catalog_pending_title (story_id, title(100)),
  FOREIGN KEY (story_id) REFERENCES stories(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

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

CREATE TABLE IF NOT EXISTS import_runs (
  run_id BIGINT PRIMARY KEY,
  snapshot MEDIUMTEXT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS import_items (
  run_id BIGINT NOT NULL,
  source_id VARCHAR(64) NOT NULL,
  url TEXT,
  title TEXT,
  story_id INT,
  outcome VARCHAR(16),
  chapters INT,
  received BIGINT,
  note TEXT,
  updated BIGINT,
  PRIMARY KEY (run_id, source_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS dict_overrides (
  id INT AUTO_INCREMENT PRIMARY KEY,
  story_id INT NOT NULL DEFAULT 0,
  source_text VARCHAR(160) NOT NULL,
  target_text VARCHAR(240) NOT NULL,
  kind VARCHAR(16) NOT NULL DEFAULT 'name',
  updated_at BIGINT NOT NULL,
  UNIQUE KEY idx_dict_story_src (story_id, source_text),
  KEY idx_dict_story (story_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- 3-Tier Multi-Source Architecture (Metadata -> Lazy TOC -> Pull-on-Read R2 Cache)
CREATE TABLE IF NOT EXISTS novels (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  original_title VARCHAR(255) NOT NULL,
  original_author VARCHAR(160) NOT NULL DEFAULT '',
  title VARCHAR(300) NOT NULL,
  author VARCHAR(200) NOT NULL DEFAULT '',
  genre VARCHAR(64) NOT NULL DEFAULT 'Khác',
  status VARCHAR(32) NOT NULL DEFAULT 'Đang ra',
  original_description TEXT,
  description TEXT,
  cover_url VARCHAR(1024) NOT NULL DEFAULT '',
  cover_source VARCHAR(24) NOT NULL DEFAULT '',
  best_chapter_count INT NOT NULL DEFAULT 0,
  word_count BIGINT NOT NULL DEFAULT 0,
  source_views BIGINT NOT NULL DEFAULT 0,
  source_likes BIGINT NOT NULL DEFAULT 0,
  rating DECIMAL(3,1) NOT NULL DEFAULT 0.0,
  hot_score BIGINT NOT NULL DEFAULT 0,
  source_count SMALLINT NOT NULL DEFAULT 0,
  read_count INT NOT NULL DEFAULT 0,
  audio_count INT NOT NULL DEFAULT 0,
  legacy_story_id INT NULL,
  created_at BIGINT NOT NULL,
  updated_at BIGINT NOT NULL,
  UNIQUE KEY uq_novel_orig_title (original_title(190)),
  UNIQUE KEY uq_novel_legacy_story (legacy_story_id),
  KEY idx_novel_title (title(100)),
  KEY idx_novel_author (author(100)),
  KEY idx_novel_orig_author (original_author(80)),
  KEY idx_novel_hot (hot_score DESC, id DESC),
  KEY idx_novel_genre_hot (genre, hot_score DESC, id DESC),
  KEY idx_novel_views (source_views DESC, hot_score DESC, id DESC),
  KEY idx_novel_updated (updated_at DESC, id DESC),
  KEY idx_novel_chapters (best_chapter_count DESC, id DESC)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS novel_sources (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  novel_id BIGINT UNSIGNED NOT NULL,
  provider VARCHAR(24) NOT NULL,
  external_id VARCHAR(64) NOT NULL,
  source_url VARCHAR(512) NOT NULL,
  cover_url VARCHAR(1024) NOT NULL DEFAULT '',
  chapter_count INT NOT NULL DEFAULT 0,
  latest_chapter_title VARCHAR(255) NOT NULL DEFAULT '',
  health ENUM('active','vip_only','blocked','dead','mismatch') NOT NULL DEFAULT 'active',
  health_note VARCHAR(255) NOT NULL DEFAULT '',
  legacy_story_id INT NULL,
  toc_fetched_at BIGINT NOT NULL DEFAULT 0,
  last_checked_at BIGINT NOT NULL DEFAULT 0,
  updated_at BIGINT NOT NULL,
  UNIQUE KEY uq_provider_ext (provider, external_id),
  KEY idx_ns_novel_order (novel_id, health, chapter_count DESC),
  KEY idx_ns_provider (provider, updated_at DESC),
  FOREIGN KEY (novel_id) REFERENCES novels(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS source_chapters (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  source_id BIGINT UNSIGNED NOT NULL,
  seq INT NOT NULL,
  external_chapter_id VARCHAR(128) NOT NULL,
  original_title VARCHAR(255) NOT NULL,
  r2_cached TINYINT NOT NULL DEFAULT 0,
  chars INT NOT NULL DEFAULT 0,
  UNIQUE KEY uq_sc_source_seq (source_id, seq),
  KEY idx_sc_ext (source_id, external_chapter_id),
  FOREIGN KEY (source_id) REFERENCES novel_sources(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

-- 7-Layer Compliance: Rights Blacklist & Instant Takedown Audit Log
CREATE TABLE IF NOT EXISTS rights_blacklist (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  novel_id BIGINT UNSIGNED NULL,
  original_title VARCHAR(255) NOT NULL DEFAULT '',
  title VARCHAR(300) NOT NULL DEFAULT '',
  rights_holder VARCHAR(255) NOT NULL DEFAULT '',
  reason VARCHAR(255) NOT NULL DEFAULT 'copyright_claim',
  official_url VARCHAR(512) NOT NULL DEFAULT '',
  status ENUM('quarantined','blocked') NOT NULL DEFAULT 'quarantined',
  created_at BIGINT NOT NULL,
  KEY idx_rb_novel (novel_id),
  KEY idx_rb_orig_title (original_title(190)),
  KEY idx_rb_title (title(190))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE IF NOT EXISTS takedown_requests (
  id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
  novel_id BIGINT UNSIGNED NULL,
  target_url VARCHAR(512) NOT NULL DEFAULT '',
  claimant_name VARCHAR(200) NOT NULL,
  claimant_email VARCHAR(254) NOT NULL,
  organization VARCHAR(255) NOT NULL DEFAULT '',
  proof_note TEXT NOT NULL,
  status ENUM('quarantined','resolved','rejected') NOT NULL DEFAULT 'quarantined',
  created_at BIGINT NOT NULL,
  KEY idx_td_novel (novel_id),
  KEY idx_td_status (status, created_at DESC)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
