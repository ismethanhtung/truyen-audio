CREATE TABLE IF NOT EXISTS stories (
  id INT PRIMARY KEY AUTO_INCREMENT, title VARCHAR(255) NOT NULL, author VARCHAR(200) NOT NULL,
  UNIQUE(title,author)
);
CREATE TABLE IF NOT EXISTS assets (
  hash CHAR(64) PRIMARY KEY, size BIGINT NOT NULL, packed LONGBLOB NOT NULL
);
CREATE TABLE IF NOT EXISTS chapters (
  id INT PRIMARY KEY, story_id INT NOT NULL, title TEXT NOT NULL, audio LONGBLOB NOT NULL,
  FOREIGN KEY(story_id) REFERENCES stories(id)
);
CREATE TABLE IF NOT EXISTS book_metadata (
  story INT PRIMARY KEY, original_title TEXT, original_author TEXT, genre VARCHAR(100),
  description TEXT, language VARCHAR(24), status VARCHAR(40), tags TEXT,
  created_at BIGINT, updated_at BIGINT, FOREIGN KEY(story) REFERENCES stories(id)
);
CREATE TABLE IF NOT EXISTS story_imports (
  story INT PRIMARY KEY, cover LONGBLOB, cover_hash CHAR(64),
  FOREIGN KEY(story) REFERENCES stories(id), FOREIGN KEY(cover_hash) REFERENCES assets(hash)
);
CREATE TABLE IF NOT EXISTS imports (
  id INT PRIMARY KEY AUTO_INCREMENT, story INT NOT NULL, filename TEXT, encoding VARCHAR(64),
  source_hash CHAR(64) NOT NULL, imported_at BIGINT NOT NULL, total INT NOT NULL,
  FOREIGN KEY(story) REFERENCES stories(id), FOREIGN KEY(source_hash) REFERENCES assets(hash)
);
CREATE TABLE IF NOT EXISTS pages (
  id VARCHAR(96) PRIMARY KEY, story INT NOT NULL, seq INT NOT NULL,
  title TEXT, body LONGTEXT, source TEXT, audio INT, kind VARCHAR(128),
  published TINYINT NOT NULL DEFAULT 1, quality VARCHAR(32) NOT NULL DEFAULT 'ok',
  source_hash CHAR(64), source_number VARCHAR(255), chars INT, active_audio INT,
  UNIQUE KEY published_order (story, (IF(published=1,seq,NULL))),
  KEY page_order(story,published,seq),
  FOREIGN KEY(story) REFERENCES stories(id), FOREIGN KEY(audio) REFERENCES chapters(id)
);
CREATE TABLE IF NOT EXISTS chapter_audio (
  id INT PRIMARY KEY AUTO_INCREMENT, page VARCHAR(96) NOT NULL, voice VARCHAR(160) NOT NULL,
  asset CHAR(64) NOT NULL, mime VARCHAR(100) NOT NULL, source_hash CHAR(64) NOT NULL,
  created_at BIGINT NOT NULL, UNIQUE(page,voice,source_hash),
  FOREIGN KEY(page) REFERENCES pages(id), FOREIGN KEY(asset) REFERENCES assets(hash)
);
CREATE TABLE IF NOT EXISTS translations (
  page VARCHAR(96), source_hash CHAR(64), engine VARCHAR(32), version CHAR(64),
  title TEXT NOT NULL, body LONGTEXT NOT NULL, created_at BIGINT NOT NULL,
  PRIMARY KEY(page,source_hash,engine,version), FOREIGN KEY(page) REFERENCES pages(id)
);
CREATE TABLE IF NOT EXISTS users (
  id INT PRIMARY KEY AUTO_INCREMENT, email VARCHAR(254) UNIQUE NOT NULL,
  hash VARCHAR(256), google VARCHAR(255) UNIQUE
);
CREATE TABLE IF NOT EXISTS sessions (
  token CHAR(64) PRIMARY KEY, user INT, expires BIGINT, FOREIGN KEY(user) REFERENCES users(id)
);
CREATE TABLE IF NOT EXISTS shelf (
  user INT, story INT, saved TINYINT DEFAULT 0, page VARCHAR(96), seconds DOUBLE DEFAULT 0,
  updated BIGINT, paragraph INT DEFAULT 0, PRIMARY KEY(user,story),
  FOREIGN KEY(user) REFERENCES users(id), FOREIGN KEY(story) REFERENCES stories(id),
  FOREIGN KEY(page) REFERENCES pages(id)
);
CREATE TABLE IF NOT EXISTS reading_history (
  user INT, page VARCHAR(96), updated BIGINT NOT NULL, paragraph INT DEFAULT 0, seconds DOUBLE DEFAULT 0,
  PRIMARY KEY(user,page), FOREIGN KEY(user) REFERENCES users(id), FOREIGN KEY(page) REFERENCES pages(id)
);
CREATE TABLE IF NOT EXISTS book_stats (
  story INT PRIMARY KEY, read_count INT DEFAULT 0, listens INT DEFAULT 0,
  FOREIGN KEY(story) REFERENCES stories(id)
);

CREATE TABLE IF NOT EXISTS studio_source_catalog (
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
    updated_at BIGINT NOT NULL,
    KEY by_number(source_number, source_id),
    KEY by_section(section, source_number, source_id)
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
CREATE TABLE IF NOT EXISTS studio_source_sync (
    id TINYINT NOT NULL PRIMARY KEY,
    next_page INT NOT NULL DEFAULT 1,
    source_pages INT NOT NULL DEFAULT 0,
    source_total INT NOT NULL DEFAULT 0,
    state VARCHAR(20) NOT NULL DEFAULT 'ready',
    note VARCHAR(300) NOT NULL DEFAULT '',
    updated_at BIGINT NOT NULL DEFAULT 0
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
CREATE TABLE IF NOT EXISTS txt80_sources(
    source_id VARCHAR(64) PRIMARY KEY,url TEXT,story INT,content_hash CHAR(64),
    original_description TEXT,source_date VARCHAR(64),expected BIGINT,received BIGINT,note TEXT);
CREATE TABLE IF NOT EXISTS import_runs(run_id BIGINT PRIMARY KEY, snapshot MEDIUMTEXT);
CREATE TABLE IF NOT EXISTS import_items(
    run_id BIGINT,source_id VARCHAR(64),url TEXT,title TEXT,story INT,outcome VARCHAR(16),
    chapters INT,received BIGINT,note TEXT,updated BIGINT,PRIMARY KEY(run_id,source_id));
CREATE TABLE IF NOT EXISTS studio_source_synopses (
    source_id VARCHAR(16) NOT NULL PRIMARY KEY,
    description TEXT NOT NULL,
    state ENUM('saved','missing','gone') NOT NULL,
    checked_at BIGINT NOT NULL
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;
CREATE TABLE IF NOT EXISTS studio_synopsis_sync (
    id TINYINT NOT NULL PRIMARY KEY,
    state VARCHAR(20) NOT NULL,
    note VARCHAR(300) NOT NULL DEFAULT '',
    updated_at BIGINT NOT NULL
  ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
CREATE TABLE IF NOT EXISTS studio_legacy_catalog_sync (
   section VARCHAR(24) PRIMARY KEY, next_page INT NULL, source_pages INT NOT NULL DEFAULT 0,
   inserted INT NOT NULL DEFAULT 0,state VARCHAR(18) NOT NULL DEFAULT 'ready',
   note VARCHAR(300) NOT NULL DEFAULT '', updated_at BIGINT NOT NULL DEFAULT 0
 ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
