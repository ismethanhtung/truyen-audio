package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"
)

// runMigrateMySQLToSQLite streams all live metadata, accounts, and compliance tables
// from MySQL into a brand-new WAL + FTS5 SQLite database with normalized Vietnamese
// search columns (`title_norm`, `author_norm`), then atomically moves it into place.
func runMigrateMySQLToSQLite(targetPath string) error {
	start := time.Now()
	log.Printf("migrate: connecting to MySQL source...")
	src, err := openMySQLDB()
	if err != nil {
		return fmt.Errorf("open mysql: %w", err)
	}
	defer src.Close()

	tmpPath := targetPath + ".migrating"
	_ = os.Remove(tmpPath)
	_ = os.Remove(tmpPath + "-wal")
	_ = os.Remove(tmpPath + "-shm")

	log.Printf("migrate: creating SQLite target at %s...", tmpPath)
	dst, err := openSQLiteDB(tmpPath)
	if err != nil {
		return fmt.Errorf("open sqlite: %w", err)
	}
	// Reset global flag during migration until done
	defer dst.Close()

	ctx := context.Background()
	// Speed up initial bulk load (safe because we are building a brand-new temp file)
	for _, p := range []string{
		"PRAGMA foreign_keys = OFF",
		"PRAGMA synchronous = OFF",
		"PRAGMA journal_mode = MEMORY",
		"PRAGMA cache_size = -131072",
		"DROP TRIGGER IF EXISTS novels_ai",
		"DROP TRIGGER IF EXISTS novels_ad",
		"DROP TRIGGER IF EXISTS novels_au",
	} {
		if _, err := dst.ExecContext(ctx, p); err != nil {
			return fmt.Errorf("sqlite pragma %s: %w", p, err)
		}
	}

	// 1. Migrate novels (with title_norm & author_norm computed on the fly)
	var novelsCount int64
	{
		rows, err := src.QueryContext(ctx, `
			SELECT id, original_title, COALESCE(original_author,''), title, COALESCE(author,''),
			       COALESCE(genre,'Khác'), COALESCE(status,'Đang ra'),
			       best_chapter_count, COALESCE(word_count,0), COALESCE(source_views,0),
			       COALESCE(source_likes,0), COALESCE(rating,0), COALESCE(hot_score,0),
			       source_count, read_count, audio_count, legacy_story_id, created_at, updated_at
			FROM novels ORDER BY id ASC`)
		if err != nil {
			return fmt.Errorf("select novels: %w", err)
		}
		tx, err := dst.BeginTx(ctx, nil)
		if err != nil {
			rows.Close()
			return err
		}
		stmt, err := tx.PrepareContext(ctx, `
			INSERT INTO novels(
				id, original_title, original_author, title, author, title_norm, hanviet_norm, author_norm, search_extra,
				genre, status, original_description, description, cover_url, cover_source,
				best_chapter_count, word_count, source_views, source_likes, rating, hot_score,
				source_count, read_count, audio_count, legacy_story_id, created_at, updated_at
			) VALUES (?,?,?,?,?,?,?,?,?,?,?,'','','','',?,?,?,?,?,?,?,?,?,?,?,?)`)
		if err != nil {
			tx.Rollback()
			rows.Close()
			return err
		}
		for rows.Next() {
			var id, wordCount, views, likes, hot, createdAt, updatedAt int64
			var origTitle, origAuthor, title, author, genre, status string
			var bestCh, srcCnt, reads, audios int
			var rating float64
			var legacyID sql.NullInt64
			if err := rows.Scan(&id, &origTitle, &origAuthor, &title, &author,
				&genre, &status, &bestCh, &wordCount, &views, &likes, &rating, &hot,
				&srcCnt, &reads, &audios, &legacyID, &createdAt, &updatedAt); err != nil {
				stmt.Close()
				tx.Rollback()
				rows.Close()
				return fmt.Errorf("scan novel: %w", err)
			}
			var legArg any
			if legacyID.Valid {
				legArg = legacyID.Int64
			}
			hvNorm, searchExtra := buildNovelSearchFields(origTitle, origAuthor, title, author)
			if _, err := stmt.ExecContext(ctx,
				id, origTitle, origAuthor, title, author, normalizeVI(title), hvNorm, normalizeVI(author), searchExtra,
				genre, status, bestCh, wordCount, views, likes, rating, hot,
				srcCnt, reads, audios, legArg, createdAt, updatedAt,
			); err != nil {
				stmt.Close()
				tx.Rollback()
				rows.Close()
				return fmt.Errorf("insert novel %d: %w", id, err)
			}
			novelsCount++
			if novelsCount%25000 == 0 {
				log.Printf("migrate: novels %d...", novelsCount)
			}
		}
		rows.Close()
		stmt.Close()
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit novels: %w", err)
		}
		log.Printf("migrate: novels done (%d rows in %s)", novelsCount, time.Since(start).Round(time.Millisecond))
	}

	// 2. Migrate novel_sources
	var sourcesCount int64
	{
		t0 := time.Now()
		rows, err := src.QueryContext(ctx, `
			SELECT id, novel_id, provider, external_id, source_url, chapter_count,
			       COALESCE(latest_chapter_title,''), COALESCE(health,'active'), COALESCE(health_note,''),
			       legacy_story_id, toc_fetched_at, last_checked_at, updated_at
			FROM novel_sources ORDER BY id ASC`)
		if err != nil {
			return fmt.Errorf("select novel_sources: %w", err)
		}
		tx, err := dst.BeginTx(ctx, nil)
		if err != nil {
			rows.Close()
			return err
		}
		stmt, err := tx.PrepareContext(ctx, `
			INSERT OR IGNORE INTO novel_sources(
				id, novel_id, provider, external_id, source_url, cover_url, chapter_count,
				latest_chapter_title, health, health_note, legacy_story_id,
				toc_fetched_at, last_checked_at, updated_at
			) VALUES (?,?,?,?,?,'',?,?,?,?,?,?,?,?)`)
		if err != nil {
			tx.Rollback()
			rows.Close()
			return err
		}
		for rows.Next() {
			var id, novelID, tocAt, checkedAt, updatedAt int64
			var provider, extID, sourceURL, latestCh, health, healthNote string
			var chCnt int
			var legacyID sql.NullInt64
			if err := rows.Scan(&id, &novelID, &provider, &extID, &sourceURL, &chCnt,
				&latestCh, &health, &healthNote, &legacyID, &tocAt, &checkedAt, &updatedAt); err != nil {
				stmt.Close()
				tx.Rollback()
				rows.Close()
				return fmt.Errorf("scan novel_source: %w", err)
			}
			var legArg any
			if legacyID.Valid {
				legArg = legacyID.Int64
			}
			if _, err := stmt.ExecContext(ctx,
				id, novelID, provider, extID, sourceURL, chCnt,
				latestCh, health, healthNote, legArg, tocAt, checkedAt, updatedAt,
			); err != nil {
				stmt.Close()
				tx.Rollback()
				rows.Close()
				return fmt.Errorf("insert novel_source %d: %w", id, err)
			}
			sourcesCount++
			if sourcesCount%50000 == 0 {
				log.Printf("migrate: novel_sources %d...", sourcesCount)
			}
		}
		rows.Close()
		stmt.Close()
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit novel_sources: %w", err)
		}
		log.Printf("migrate: novel_sources done (%d rows in %s)", sourcesCount, time.Since(t0).Round(time.Millisecond))
	}

	// 3. Migrate source_chapters (TOC index only — 0 bodies)
	var tocCount int64
	{
		rows, err := src.QueryContext(ctx, `SELECT id, source_id, seq, external_chapter_id, original_title, r2_cached, chars FROM source_chapters`)
		if err == nil {
			tx, _ := dst.BeginTx(ctx, nil)
			stmt, _ := tx.PrepareContext(ctx, `INSERT OR IGNORE INTO source_chapters(id, source_id, seq, external_chapter_id, original_title, r2_cached, chars) VALUES(?,?,?,?,?,?,?)`)
			for rows.Next() {
				var id, sourceID int64
				var seq, r2c, chars int
				var extID, origTitle string
				if rows.Scan(&id, &sourceID, &seq, &extID, &origTitle, &r2c, &chars) == nil {
					_, _ = stmt.ExecContext(ctx, id, sourceID, seq, extID, origTitle, r2c, chars)
					tocCount++
				}
			}
			rows.Close()
			stmt.Close()
			_ = tx.Commit()
			log.Printf("migrate: source_chapters done (%d rows)", tocCount)
		}
	}

	// 4. Migrate smaller operational & compliance tables
	copyTable := func(name, selectSQL, insertSQL string, cols int) {
		rows, err := src.QueryContext(ctx, selectSQL)
		if err != nil {
			return
		}
		defer rows.Close()
		tx, err := dst.BeginTx(ctx, nil)
		if err != nil {
			return
		}
		stmt, err := tx.PrepareContext(ctx, insertSQL)
		if err != nil {
			tx.Rollback()
			return
		}
		defer stmt.Close()
		var cnt int64
		vals := make([]any, cols)
		ptrs := make([]any, cols)
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		for rows.Next() {
			if rows.Scan(ptrs...) == nil {
				// Convert []byte from MySQL driver into string for clean SQLite TEXT storage
				args := make([]any, cols)
				for i, v := range vals {
					if b, ok := v.([]byte); ok {
						args[i] = string(b)
					} else {
						args[i] = v
					}
				}
				if _, err := stmt.ExecContext(ctx, args...); err == nil {
					cnt++
				}
			}
		}
		_ = tx.Commit()
		log.Printf("migrate: %s done (%d rows)", name, cnt)
	}

	copyTable("users", "SELECT id, email, hash, google FROM users", "INSERT OR IGNORE INTO users(id, email, hash, google) VALUES(?,?,?,?)", 4)
	copyTable("sessions", "SELECT token, user_id, expires FROM sessions", "INSERT OR IGNORE INTO sessions(token, user_id, expires) VALUES(?,?,?)", 3)
	copyTable("shelf", "SELECT user_id, story_id, saved, chapter_id, seconds, paragraph, updated FROM shelf", "INSERT OR IGNORE INTO shelf(user_id, story_id, saved, chapter_id, seconds, paragraph, updated) VALUES(?,?,?,?,?,?,?)", 7)
	copyTable("reading_history", "SELECT user_id, chapter_id, updated, paragraph, seconds FROM reading_history", "INSERT OR IGNORE INTO reading_history(user_id, chapter_id, updated, paragraph, seconds) VALUES(?,?,?,?,?)", 5)
	copyTable("rights_blacklist", "SELECT id, novel_id, original_title, title, rights_holder, reason, official_url, status, created_at FROM rights_blacklist", "INSERT OR IGNORE INTO rights_blacklist(id, novel_id, original_title, title, rights_holder, reason, official_url, status, created_at) VALUES(?,?,?,?,?,?,?,?,?)", 9)
	copyTable("takedown_requests", "SELECT id, novel_id, target_url, claimant_name, claimant_email, organization, proof_note, status, created_at FROM takedown_requests", "INSERT OR IGNORE INTO takedown_requests(id, novel_id, target_url, claimant_name, claimant_email, organization, proof_note, status, created_at) VALUES(?,?,?,?,?,?,?,?,?)", 9)
	copyTable("compliance_metrics", "SELECT metric_key, metric_value, updated_at FROM compliance_metrics", "INSERT OR IGNORE INTO compliance_metrics(metric_key, metric_value, updated_at) VALUES(?,?,?)", 3)
	copyTable("safety_keywords", "SELECT id, category, keyword, created_at FROM safety_keywords", "INSERT OR IGNORE INTO safety_keywords(id, category, keyword, created_at) VALUES(?,?,?,?)", 4)
	copyTable("sync_jobs", "SELECT job_key, state, next_page, source_pages, inserted, note, updated_at FROM sync_jobs", "INSERT OR IGNORE INTO sync_jobs(job_key, state, next_page, source_pages, inserted, note, updated_at) VALUES(?,?,?,?,?,?,?)", 7)

	// 5. Build FTS5 index in one shot (10x faster than per-row trigger!)
	tFTS := time.Now()
	log.Printf("migrate: building FTS5 search index for %d novels...", novelsCount)
	if _, err := dst.ExecContext(ctx, `INSERT INTO novels_fts(novels_fts) VALUES('rebuild')`); err != nil {
		return fmt.Errorf("rebuild fts5: %w", err)
	}
	log.Printf("migrate: FTS5 index ready in %s!", time.Since(tFTS).Round(time.Millisecond))

	// 6. Restore triggers & production WAL pragmas
	if err := ensureSQLiteSchema(ctx, dst); err != nil {
		return fmt.Errorf("restore triggers: %w", err)
	}
	for _, p := range []string{
		"PRAGMA journal_mode = WAL",
		"PRAGMA synchronous = NORMAL",
		"PRAGMA foreign_keys = ON",
		"PRAGMA wal_checkpoint(TRUNCATE)",
		"PRAGMA optimize",
	} {
		if _, err := dst.ExecContext(ctx, p); err != nil {
			return fmt.Errorf("finalize pragma %s: %w", p, err)
		}
	}
	if err := dst.Close(); err != nil {
		return err
	}

	// Atomic swap into final targetPath
	if err := os.Rename(tmpPath, targetPath); err != nil {
		return fmt.Errorf("rename %s -> %s: %w", tmpPath, targetPath, err)
	}
	_ = os.Remove(tmpPath + "-wal")
	_ = os.Remove(tmpPath + "-shm")

	fi, _ := os.Stat(targetPath)
	sizeMB := float64(0)
	if fi != nil {
		sizeMB = float64(fi.Size()) / (1024 * 1024)
	}
	log.Printf("migrate: SUCCESS! %d novels, %d sources, %d TOC rows -> %s (%.1f MB) in %s",
		novelsCount, sourcesCount, tocCount, targetPath, sizeMB, time.Since(start).Round(time.Millisecond))
	return nil
}
