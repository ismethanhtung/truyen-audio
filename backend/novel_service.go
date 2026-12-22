package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const lazyTOCTTL = 2 * time.Hour

// ensureMultiSourceSchema creates the 3 normalized multi-source tables if missing.
func ensureMultiSourceSchema(ctx context.Context, db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS novels (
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
			KEY idx_novel_genre_reads (genre, read_count DESC, id DESC),
			KEY idx_novel_chapters (best_chapter_count DESC, id DESC)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
		`CREATE TABLE IF NOT EXISTS novel_sources (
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
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
		`CREATE TABLE IF NOT EXISTS source_chapters (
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
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
	}
	for _, s := range stmts {
		if _, err := db.ExecContext(ctx, s); err != nil {
			return err
		}
	}
	return nil
}

func normalizeOrigTitle(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, "《》【】[]「」")
	return cut(strings.TrimSpace(s), 190)
}

// migrateToMultiSource idempotently migrates existing stories + source_catalog into
// the clean normalized novels + novel_sources tables and seeds Kiếm Lai's full multi-source mirrors.
func migrateToMultiSource(ctx context.Context, db *sql.DB) (object, error) {
	if err := ensureMultiSourceSchema(ctx, db); err != nil {
		return nil, err
	}
	ts := now()

	// 1. Migrate imported stories preserving exact IDs (so /truyen/47 stays Kiếm Lai!)
	_, err := db.ExecContext(ctx, `
		INSERT IGNORE INTO novels (
			id, original_title, original_author, title, author, genre, status,
			original_description, description, cover_url, cover_source,
			best_chapter_count, source_count, read_count, audio_count, legacy_story_id,
			created_at, updated_at
		)
		SELECT
			s.id,
			LEFT(TRIM(COALESCE(NULLIF(TRIM(s.original_title),''), s.title)), 190),
			LEFT(TRIM(COALESCE(s.original_author,'')), 155),
			LEFT(s.title, 295),
			LEFT(s.author, 195),
			COALESCE(NULLIF(s.genre,''), 'Huyền huyễn'),
			COALESCE(NULLIF(s.status,''), 'Hoàn thành'),
			COALESCE((SELECT sc.original_description FROM source_catalog sc WHERE sc.story_id=s.id AND sc.original_description IS NOT NULL AND sc.original_description!='' LIMIT 1), ''),
			COALESCE(s.description, ''),
			COALESCE((SELECT sc.cover_url FROM source_catalog sc WHERE sc.story_id=s.id AND sc.cover_url!='' ORDER BY (sc.cover_state='clean') DESC LIMIT 1), ''),
			COALESCE((SELECT sc.source_provider FROM source_catalog sc WHERE sc.story_id=s.id LIMIT 1), 'local'),
			(SELECT COUNT(*) FROM chapters c WHERE c.story_id=s.id AND c.published=1),
			1,
			COALESCE(s.read_count, 0),
			(SELECT COUNT(*) FROM chapters c WHERE c.story_id=s.id AND c.published=1 AND c.active_audio IS NOT NULL),
			s.id,
			COALESCE(s.created_at, ?),
			COALESCE(s.updated_at, ?)
		FROM stories s`, ts, ts)
	if err != nil {
		return nil, fmt.Errorf("migrate stories -> novels: %w", err)
	}

	// 2. Link legacy imported stories as active novel_sources (preserving legacy_story_id for R2 bundles)
	_, err = db.ExecContext(ctx, `
		INSERT IGNORE INTO novel_sources (
			novel_id, provider, external_id, source_url, cover_url,
			chapter_count, health, health_note, legacy_story_id, updated_at
		)
		SELECT
			n.id,
			COALESCE(NULLIF(sc.source_provider,''), 'txt80'),
			sc.source_id,
			sc.source_url,
			COALESCE(sc.cover_url, ''),
			(SELECT COUNT(*) FROM chapters c WHERE c.story_id=sc.story_id AND c.published=1),
			'active',
			'Bản đã nhập & lưu nén trên Cloudflare R2',
			sc.story_id,
			?
		FROM source_catalog sc
		JOIN novels n ON n.legacy_story_id = sc.story_id
		WHERE sc.story_id IS NOT NULL`, ts)
	if err != nil {
		return nil, fmt.Errorf("migrate linked sources: %w", err)
	}

	// 2b. For stories without a source_catalog row (e.g., native Vietnamese short stories), add a 'local' source
	_, err = db.ExecContext(ctx, `
		INSERT IGNORE INTO novel_sources (
			novel_id, provider, external_id, source_url, cover_url,
			chapter_count, health, health_note, legacy_story_id, updated_at
		)
		SELECT
			n.id, 'local', CONCAT('local_', n.legacy_story_id), '', '',
			n.best_chapter_count, 'active', 'Bản gốc trên Thong Thả', n.legacy_story_id, ?
		FROM novels n
		WHERE n.legacy_story_id IS NOT NULL
		  AND NOT EXISTS (SELECT 1 FROM novel_sources ns WHERE ns.novel_id = n.id)`, ts)
	if err != nil {
		return nil, fmt.Errorf("migrate local sources: %w", err)
	}

	// 3. Bulk-migrate unique original_titles from source_catalog into novels
	_, err = db.ExecContext(ctx, `
		INSERT IGNORE INTO novels (
			original_title, original_author, title, author, genre, status,
			original_description, description, cover_url, cover_source,
			best_chapter_count, source_count, read_count, audio_count,
			created_at, updated_at
		)
		SELECT
			LEFT(TRIM(sc.original_title), 190),
			LEFT(TRIM(sc.original_author), 155),
			LEFT(sc.title, 295),
			LEFT(sc.author, 195),
			CASE sc.section
				WHEN 'xuanhuan' THEN 'Huyền huyễn'
				WHEN 'wuxia' THEN 'Võ hiệp, tiên hiệp'
				WHEN 'dushi' THEN 'Đô thị'
				WHEN 'junshi' THEN 'Quân sự, lịch sử'
				WHEN 'kehuan' THEN 'Khoa học viễn tưởng'
				WHEN 'wangyou' THEN 'Võng du'
				WHEN 'yanqing' THEN 'Ngôn tình'
				WHEN 'danmei' THEN 'Đam mỹ, đồng nhân'
				WHEN 'wenxue' THEN 'Văn học'
				ELSE 'Khác'
			END,
			LEFT(COALESCE(NULLIF(sc.status,''), 'Hoàn thành'), 30),
			COALESCE(sc.original_description, ''),
			COALESCE(sc.description, ''),
			COALESCE(sc.cover_url, ''),
			sc.source_provider,
			0, 0, 0, 0,
			sc.updated_at, sc.updated_at
		FROM source_catalog sc
		WHERE sc.story_id IS NULL AND TRIM(sc.original_title) != ''`)
	if err != nil {
		return nil, fmt.Errorf("migrate catalog -> novels: %w", err)
	}

	// 4. Bulk-attach all source_catalog rows as novel_sources grouped by original_title!
	_, err = db.ExecContext(ctx, `
		INSERT IGNORE INTO novel_sources (
			novel_id, provider, external_id, source_url, cover_url,
			chapter_count, health, health_note, legacy_story_id, updated_at
		)
		SELECT
			n.id,
			sc.source_provider,
			CASE
				WHEN sc.source_provider='tadu' THEN REPLACE(sc.source_id, 'tadu_', '')
				WHEN sc.source_provider='txt520' THEN REPLACE(sc.source_id, 't520_', '')
				WHEN sc.source_provider='ptwxz' THEN REPLACE(REPLACE(sc.source_id, 'ptw_', ''), 'ptwxz_', '')
				WHEN sc.source_provider='zxcs' THEN REPLACE(sc.source_id, 'zxcs_', '')
				ELSE sc.source_id
			END,
			sc.source_url,
			COALESCE(sc.cover_url, ''),
			0,
			'active',
			'',
			sc.story_id,
			sc.updated_at
		FROM source_catalog sc
		JOIN novels n ON n.original_title = LEFT(TRIM(sc.original_title), 190)
		WHERE TRIM(sc.original_title) != ''`)
	if err != nil {
		return nil, fmt.Errorf("migrate catalog -> novel_sources: %w", err)
	}

	// 5. Update aggregate source_count & best_chapter_count
	_, _ = db.ExecContext(ctx, `
		UPDATE novels n
		JOIN (
			SELECT novel_id, COUNT(*) AS cnt, MAX(chapter_count) AS max_ch
			FROM novel_sources GROUP BY novel_id
		) agg ON agg.novel_id = n.id
		SET n.source_count = agg.cnt,
		    n.best_chapter_count = GREATEST(n.best_chapter_count, agg.max_ch)`)

	// 6. Seed flagship multi-source Kiếm Lai (剑来)
	klID, seedErr := SeedKiemLai(ctx, db)
	if seedErr != nil {
		log.Printf("SeedKiemLai warning: %v", seedErr)
	}

	var novelCount, sourceCount int
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM novels").Scan(&novelCount)
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM novel_sources").Scan(&sourceCount)
	return object{
		"novels":      novelCount,
		"sources":     sourceCount,
		"kiemLaiId":   klID,
		"message":     fmt.Sprintf("Đã chuẩn hóa %d đầu truyện & %d nguồn mirror (Kiếm Lai ID=%d).", novelCount, sourceCount, klID),
	}, nil
}

// SeedKiemLai ensures flagship novel 剑来 (Kiếm Lai) has all verified live open sources
// plus preserved archived/dead/blocked/VIP mirrors with honest health badges.
func SeedKiemLai(ctx context.Context, db *sql.DB) (int64, error) {
	ts := now()
	var novelID int64
	err := db.QueryRowContext(ctx, "SELECT id FROM novels WHERE original_title='剑来' LIMIT 1").Scan(&novelID)
	if err == sql.ErrNoRows {
		// Check if story 47 exists or insert fresh
		res, ierr := db.ExecContext(ctx, `
			INSERT INTO novels (
				original_title, original_author, title, author, genre, status,
				original_description, description, cover_url, cover_source,
				best_chapter_count, source_count, read_count, audio_count,
				created_at, updated_at
			) VALUES (
				'剑来', '烽火戏诸侯', 'Kiếm Lai', 'Phong Hỏa Hí Chư Hầu', 'Võ hiệp, tiên hiệp', 'Đang ra',
				'大千世界，无奇不有。我陈平安，唯有一剑，可搬山，倒海，降妖，镇魔，敕神，摘星，断江，摧城，开天！',
				'Thế giới rộng lớn, không gì không có. Ta Trần Bình An, duy có một kiếm, có thể dời núi, lấp biển, hàng yêu, trấn ma, sắc thần, hái sao, chặt sông, phá thành, khai thiên!',
				'https://static.zongheng.com/upload/cover/dc/c7/dcc7cef70c18957708e45218ed6df2df1793358650934.jpeg',
				'zongheng', 1298, 20, 0, 0, ?, ?
			)`, ts, ts)
		if ierr != nil {
			return 0, ierr
		}
		novelID, _ = res.LastInsertId()
	} else if err != nil {
		return 0, err
	} else {
		// Upgrade Kiếm Lai's canonical metadata & HD official cover
		_, _ = db.ExecContext(ctx, `
			UPDATE novels SET
				title='Kiếm Lai',
				original_author='烽火戏诸侯',
				author='Phong Hỏa Hí Chư Hầu',
				genre='Võ hiệp, tiên hiệp',
				status='Đang ra',
				cover_url='https://static.zongheng.com/upload/cover/dc/c7/dcc7cef70c18957708e45218ed6df2df1793358650934.jpeg',
				cover_source='zongheng',
				original_description=IF(COALESCE(original_description,'')='','大千世界，无奇不有。我陈平安，唯有一剑，可搬山，倒海，降妖，镇魔，敕神，摘星，断江，摧城，开天！',original_description),
				updated_at=?
			WHERE id=?`, ts, novelID)
	}

	var legacyID sql.NullInt64
	_ = db.QueryRowContext(ctx, "SELECT legacy_story_id FROM novels WHERE id=?", novelID).Scan(&legacyID)

	type seedMirror struct {
		provider   string
		extID      string
		url        string
		cover      string
		chapters   int
		health     string
		note       string
		useLegacy  bool
	}
	mirrors := []seedMirror{
		// Live open & readable Pull-on-Read sources
		{"ptwxz", "8717", "https://www.ptwxz.com/bookinfo/8/8717.html", "https://www.piaotia.com/files/article/image/8/8717/8717s.jpg", 1298, "active", "Nguồn đọc trực tiếp Pull-on-Read (GB18030, đầy đủ dấu câu !?…)", false},
		{"qimao", "143170", "https://www.qimao.com/shuku/143170/", "https://cdn.qimao.com/bookimg/zww/upload/readerCover/306/916049_360x480.jpg", 1279, "active", "Nền tảng chính chủ miễn phí Qimao, văn bản Unicode chuẩn & bìa HD", false},
		{"zongheng", "672340", "https://book.zongheng.com/book/672340.html", "https://static.zongheng.com/upload/cover/dc/c7/dcc7cef70c18957708e45218ed6df2df1793358650934.jpeg", 1317, "vip_only", "Nhà xuất bản chính chủ (miễn phí chương đầu, các chương sau khóa VIP)", false},
		{"txt80", "txt9205", "https://www.txt80.cc/xuanhuan/2018/09/txt9205.html", "", 1093, "active", "Bản TXT đã lưu nén sẵn trên Cloudflare R2", true},
		// Preserved archived / blocked / dead / mismatched mirrors (kept with honest badges per user request)
		{"qidian", "1012261200", "https://www.qidian.com/book/1012261200/", "https://bookcover.yuewen.com/qdbimg/349573/1012261200/180", 1396, "blocked", "Khởi Điểm bật WAF chặn bot / khóa chương VIP", false},
		{"idejian", "13256174", "https://www.idejian.com/book/13256174", "", 1279, "blocked", "Chưởng Duyệt chặn bot HTTP 202", false},
		{"69shu", "51837", "https://www.69shuba.com/book/51837.htm", "", 1276, "blocked", "Đang bật Cloudflare JS Challenge", false},
		{"uukanshu", "61647", "https://www.uukanshu.com/b/61647/", "", 1172, "dead", "Tên miền uukanshu.com đã ngừng hoạt động (DNS chết)", false},
		{"69shuorg", "67001", "https://www.69shu.org/book_67001/", "", 1156, "mismatch", "ID truyện cũ đã đổi sang bộ khác", false},
		{"fanqie", "6555680503620439044", "https://fanqienovel.com/page/6555680503620439044", "", 1135, "blocked", "Cà Chua mã hóa font chống cào", false},
		{"youyoukanshu", "37171", "https://www.youyoukanshu.com/book/37171/", "", 1133, "dead", "Trang nguồn không phản hồi", false},
		{"38kanshu", "2820", "https://www.mijiashe.com/2820/", "", 1106, "dead", "Tên miền mijiashe.com đã ngừng hoạt động", false},
		{"uuxs", "14718", "https://www.uuxs.tw/ls/14_14718/", "", 1092, "dead", "Hết thời gian kết nối (Timeout)", false},
		{"yushubo", "34523", "https://www.yushubo.com/book_34523.html", "", 1025, "dead", "Lỗi chứng chỉ SSL trên máy chủ nguồn", false},
		{"biqubu", "202", "https://www.biqubu.com/book_202/", "", 1023, "dead", "Lỗi chứng chỉ SSL / ngừng hoạt động", false},
		{"xbiquge", "13810", "https://www.xbiquge.cc/book/13810/", "", 943, "mismatch", "ID truyện cũ đã gán sang bộ khác", false},
		{"dibaqu123", "42948", "https://www.dibaqu123.com/42/42948/", "", 903, "blocked", "Nguồn trả HTTP 403 Forbidden", false},
		{"xinshuhaige", "39035", "https://www.xinshuhaige.com/39035/", "", 900, "dead", "Trang nguồn trả nội dung rỗng", false},
		{"shubao45", "16002", "https://www.shubao45.com/16002/", "", 863, "mismatch", "ID truyện cũ đã gán sang bộ khác", false},
		{"yikanxiaoshuo", "4", "https://www.yikanxiaoshuo.com/0_4/", "", 852, "dead", "Máy chủ nguồn lỗi HTTP 502 Bad Gateway", false},
	}

	for _, m := range mirrors {
		var leg any
		if m.useLegacy && legacyID.Valid {
			leg = legacyID.Int64
		}
		_, _ = db.ExecContext(ctx, `
			INSERT INTO novel_sources (
				novel_id, provider, external_id, source_url, cover_url,
				chapter_count, health, health_note, legacy_story_id, last_checked_at, updated_at
			) VALUES (?,?,?,?,?,?,?,?,?,?,?)
			ON DUPLICATE KEY UPDATE
				novel_id=VALUES(novel_id),
				source_url=VALUES(source_url),
				cover_url=IF(VALUES(cover_url)!='', VALUES(cover_url), cover_url),
				chapter_count=GREATEST(chapter_count, VALUES(chapter_count)),
				health=VALUES(health),
				health_note=VALUES(health_note),
				legacy_story_id=COALESCE(legacy_story_id, VALUES(legacy_story_id)),
				last_checked_at=VALUES(last_checked_at),
				updated_at=VALUES(updated_at)`,
			novelID, m.provider, m.extID, m.url, m.cover,
			m.chapters, m.health, m.note, leg, ts, ts)
	}

	_, _ = db.ExecContext(ctx, `
		UPDATE novels SET
			source_count=(SELECT COUNT(*) FROM novel_sources WHERE novel_id=?),
			best_chapter_count=(SELECT COALESCE(MAX(chapter_count),0) FROM novel_sources WHERE novel_id=? AND health IN ('active','vip_only'))
		WHERE id=?`, novelID, novelID, novelID)

	return novelID, nil
}

// UpsertNovelAndSource groups by normalized original_title, picks the cleanest HD cover,
// and attaches/updates the mirror inside novel_sources.
func UpsertNovelAndSource(ctx context.Context, db *sql.DB, meta *SourceMeta) (int64, int64, error) {
	origTitle := normalizeOrigTitle(meta.OriginalTitle)
	if origTitle == "" {
		return 0, 0, validation("Thiếu tên gốc truyện.")
	}
	ts := now()
	titleVI := capitalize(convert(origTitle))
	if titleVI == "" {
		titleVI = origTitle
	}
	authorVI := convertAuthor(meta.OriginalAuthor, 0)
	if authorVI == "" {
		authorVI = "Đang cập nhật"
	}
	genre := meta.Genre
	if genre == "" {
		genre = "Huyền huyễn"
	}
	status := meta.Status
	if status == "" {
		status = "Đang ra"
	}
	descVI := ""
	if strings.TrimSpace(meta.Description) != "" {
		descVI = convert(cut(strings.TrimSpace(meta.Description), 3000))
	}
	health := meta.Health
	if health == "" {
		health = "active"
	}

	var novelID int64
	var curCoverSource, curCoverURL string
	err := db.QueryRowContext(ctx,
		"SELECT id, cover_source, cover_url FROM novels WHERE original_title=? LIMIT 1",
		origTitle,
	).Scan(&novelID, &curCoverSource, &curCoverURL)
	if err == sql.ErrNoRows {
		res, ierr := db.ExecContext(ctx, `
			INSERT INTO novels (
				original_title, original_author, title, author, genre, status,
				original_description, description, cover_url, cover_source,
				best_chapter_count, source_count, read_count, audio_count,
				created_at, updated_at
			) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,0,0,?,?)`,
			origTitle, cut(meta.OriginalAuthor, 155), cut(titleVI, 295), cut(authorVI, 195),
			cut(genre, 60), cut(status, 30),
			cut(meta.Description, 4000), cut(descVI, 4000),
			cut(meta.CoverURL, 1000), meta.Provider,
			meta.ChapterCount, 1, ts, ts)
		if ierr != nil {
			// Handle race on UNIQUE uq_novel_orig_title
			if err2 := db.QueryRowContext(ctx, "SELECT id FROM novels WHERE original_title=? LIMIT 1", origTitle).Scan(&novelID); err2 != nil {
				return 0, 0, ierr
			}
		} else {
			novelID, _ = res.LastInsertId()
		}
	} else if err != nil {
		return 0, 0, err
	} else {
		// Upgrade HD cover if new provider has higher CoverRank (e.g. zongheng > qimao > tadu > ptwxz > txt80)
		if meta.CoverURL != "" && (curCoverURL == "" || coverRank(meta.Provider) > coverRank(curCoverSource)) {
			_, _ = db.ExecContext(ctx, "UPDATE novels SET cover_url=?, cover_source=?, updated_at=? WHERE id=?",
				cut(meta.CoverURL, 1000), meta.Provider, ts, novelID)
		}
		if meta.Description != "" {
			_, _ = db.ExecContext(ctx,
				"UPDATE novels SET original_description=IF(COALESCE(original_description,'')='',?,original_description), description=IF(COALESCE(description,'')='',?,description), updated_at=? WHERE id=?",
				cut(meta.Description, 4000), cut(descVI, 4000), ts, novelID)
		}
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO novel_sources (
			novel_id, provider, external_id, source_url, cover_url,
			chapter_count, latest_chapter_title, health, health_note,
			last_checked_at, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?)
		ON DUPLICATE KEY UPDATE
			novel_id=VALUES(novel_id),
			source_url=VALUES(source_url),
			cover_url=IF(VALUES(cover_url)!='', VALUES(cover_url), cover_url),
			chapter_count=GREATEST(chapter_count, VALUES(chapter_count)),
			latest_chapter_title=IF(VALUES(latest_chapter_title)!='', VALUES(latest_chapter_title), latest_chapter_title),
			health=VALUES(health),
			health_note=VALUES(health_note),
			last_checked_at=VALUES(last_checked_at),
			updated_at=VALUES(updated_at)`,
		novelID, meta.Provider, meta.ExternalID, cut(meta.SourceURL, 500), cut(meta.CoverURL, 1000),
		meta.ChapterCount, cut(meta.LatestChapter, 250), health, cut(meta.HealthNote, 250), ts, ts)
	if err != nil {
		return novelID, 0, err
	}

	var sourceID int64
	_ = db.QueryRowContext(ctx, "SELECT id FROM novel_sources WHERE provider=? AND external_id=?", meta.Provider, meta.ExternalID).Scan(&sourceID)

	_, _ = db.ExecContext(ctx, `
		UPDATE novels SET
			source_count=(SELECT COUNT(*) FROM novel_sources WHERE novel_id=?),
			best_chapter_count=GREATEST(best_chapter_count, (SELECT COALESCE(MAX(chapter_count),0) FROM novel_sources WHERE novel_id=? AND health IN ('active','vip_only'))),
			updated_at=?
		WHERE id=?`, novelID, novelID, ts, novelID)

	return novelID, sourceID, nil
}

// EmbedURL implements crowdsourced URL embedding (POST /api/embed).
// Paste any supported Chinese novel URL -> extracts metadata, groups by original_title, returns novelId + sourceId.
func EmbedURL(ctx context.Context, db *sql.DB, rawURL string) (object, error) {
	parsed, ok := ParseNovelURL(rawURL)
	if !ok {
		return nil, validation("Liên kết chưa được hỗ trợ. Hỗ trợ link từ PTWXZ, Qimao, Tadu, Zongheng, TXT80, TXT520, ZXCS, SangTacViet và >25 trang truyện Trung.")
	}

	// Fast path: already in novel_sources?
	var existingNovelID, existingSourceID int64
	var existingTitle, existingHealth, existingNote string
	var existingChapters int
	err := db.QueryRowContext(ctx, `
		SELECT ns.novel_id, ns.id, n.title, ns.health, ns.health_note, ns.chapter_count
		FROM novel_sources ns JOIN novels n ON n.id = ns.novel_id
		WHERE ns.provider=? AND ns.external_id=? LIMIT 1`,
		parsed.Provider, parsed.ExternalID,
	).Scan(&existingNovelID, &existingSourceID, &existingTitle, &existingHealth, &existingNote, &existingChapters)
	if err == nil {
		return object{
			"novelId":  existingNovelID,
			"sourceId": existingSourceID,
			"provider": parsed.Provider,
			"title":    existingTitle,
			"chapters": existingChapters,
			"health":   existingHealth,
			"note":     existingNote,
			"existed":  true,
			"url":      fmt.Sprintf("/truyen/%d?source=%d", existingNovelID, existingSourceID),
		}, nil
	}

	prov, live := getLiveProvider(parsed.Provider)
	if !live {
		def, _ := getProviderDef(parsed.Provider)
		return nil, validation(fmt.Sprintf("Nguồn %s (%s) hiện ở trạng thái %s (%s). Anh hãy thử dán link của truyện này từ ptwxz.com, qimao.com, tadu.com hoặc zongheng.com nhé!",
			def.Name, parsed.Provider, def.Kind, def.Note))
	}

	meta, err := prov.FetchMetadata(ctx, parsed.ExternalID, parsed.CanonicalURL)
	if err != nil {
		return nil, fmt.Errorf("không đọc được metadata từ %s: %w", parsed.Provider, err)
	}

	// Quick TOC peek (8s budget) for live Pull-on-Read sources so chapter count is immediately accurate
	if def, ok := getProviderDef(parsed.Provider); ok && def.PullSupported {
		tocCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		toc, terr := prov.FetchTOC(tocCtx, parsed.ExternalID, parsed.CanonicalURL)
		cancel()
		if terr == nil && len(toc) > 0 {
			meta.ChapterCount = len(toc)
			meta.LatestChapter = toc[len(toc)-1].OriginalTitle
			novelID, sourceID, uerr := UpsertNovelAndSource(ctx, db, meta)
			if uerr != nil {
				return nil, uerr
			}
			_ = saveSourceTOC(ctx, db, sourceID, toc)
			titleVI := capitalize(convert(meta.OriginalTitle))
			return object{
				"novelId":  novelID,
				"sourceId": sourceID,
				"provider": parsed.Provider,
				"title":    titleVI,
				"chapters": len(toc),
				"health":   meta.Health,
				"existed":  false,
				"url":      fmt.Sprintf("/truyen/%d?source=%d", novelID, sourceID),
			}, nil
		}
	}

	novelID, sourceID, err := UpsertNovelAndSource(ctx, db, meta)
	if err != nil {
		return nil, err
	}
	titleVI := capitalize(convert(meta.OriginalTitle))
	return object{
		"novelId":  novelID,
		"sourceId": sourceID,
		"provider": parsed.Provider,
		"title":    titleVI,
		"chapters": meta.ChapterCount,
		"health":   meta.Health,
		"existed":  false,
		"url":      fmt.Sprintf("/truyen/%d?source=%d", novelID, sourceID),
	}, nil
}

// saveSourceTOC batch-upserts Tier-1 Lazy TOC rows for a single novel_source.
func saveSourceTOC(ctx context.Context, db *sql.DB, sourceID int64, entries []TOCEntry) error {
	if len(entries) == 0 {
		return nil
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	const batchSize = 250
	for start := 0; start < len(entries); start += batchSize {
		end := min(start+batchSize, len(entries))
		chunk := entries[start:end]
		placeholders := make([]string, 0, len(chunk))
		args := make([]any, 0, len(chunk)*4)
		for _, e := range chunk {
			placeholders = append(placeholders, "(?,?,?,?)")
			args = append(args, sourceID, e.Seq, cut(e.ExternalID, 120), cut(e.OriginalTitle, 250))
		}
		_, err = tx.ExecContext(ctx,
			`INSERT INTO source_chapters(source_id, seq, external_chapter_id, original_title) VALUES`+
				strings.Join(placeholders, ",")+
				` ON DUPLICATE KEY UPDATE external_chapter_id=VALUES(external_chapter_id), original_title=VALUES(original_title)`,
			args...)
		if err != nil {
			return err
		}
	}
	// Prune stale trailing chapters if upstream shortened
	_, _ = tx.ExecContext(ctx, "DELETE FROM source_chapters WHERE source_id=? AND seq>?", sourceID, len(entries))

	ts := now()
	latest := entries[len(entries)-1].OriginalTitle
	_, err = tx.ExecContext(ctx,
		"UPDATE novel_sources SET chapter_count=?, latest_chapter_title=?, toc_fetched_at=?, last_checked_at=?, updated_at=? WHERE id=?",
		len(entries), cut(latest, 250), ts, ts, ts, sourceID)
	if err != nil {
		return err
	}
	_, _ = tx.ExecContext(ctx, `
		UPDATE novels n
		JOIN novel_sources ns ON ns.novel_id = n.id
		SET n.best_chapter_count = GREATEST(n.best_chapter_count, ?), n.updated_at = ?
		WHERE ns.id = ?`, len(entries), ts, sourceID)

	return tx.Commit()
}

// tocFetchLocks prevents thundering herd when multiple readers open the same uncached book simultaneously.
var tocFetchLocks sync.Map

func ensureSourceTOC(ctx context.Context, db *sql.DB, src novelSourceRow, forceRefresh bool) error {
	prov, ok := getLiveProvider(src.Provider)
	if !ok {
		return nil
	}
	def, _ := getProviderDef(src.Provider)
	if !def.PullSupported {
		return nil
	}
	if src.Health != "active" && src.Health != "vip_only" {
		return nil
	}

	var existing int
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM source_chapters WHERE source_id=?", src.ID).Scan(&existing)
	stale := src.TOCFetchedAt == 0 || (now()-src.TOCFetchedAt) > lazyTOCTTL.Milliseconds()
	if existing > 0 && !stale && !forceRefresh {
		return nil
	}

	// Single-flight per sourceID
	muVal, _ := tocFetchLocks.LoadOrStore(src.ID, &sync.Mutex{})
	mu := muVal.(*sync.Mutex)
	mu.Lock()
	defer mu.Unlock()

	// Double-check after acquiring lock
	if !forceRefresh {
		var fetchedAt int64
		_ = db.QueryRowContext(ctx, "SELECT toc_fetched_at FROM novel_sources WHERE id=?", src.ID).Scan(&fetchedAt)
		if fetchedAt > 0 && (now()-fetchedAt) <= lazyTOCTTL.Milliseconds() {
			var cnt int
			_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM source_chapters WHERE source_id=?", src.ID).Scan(&cnt)
			if cnt > 0 {
				return nil
			}
		}
	}

	fetchCtx, cancel := context.WithTimeout(ctx, 18*time.Second)
	defer cancel()
	entries, err := prov.FetchTOC(fetchCtx, src.ExternalID, src.SourceURL)
	if err != nil {
		// If we already had cached chapters, keep serving them gracefully!
		if existing > 0 {
			return nil
		}
		return err
	}
	return saveSourceTOC(ctx, db, src.ID, entries)
}

type novelSourceRow struct {
	ID                 int64
	NovelID            int64
	Provider           string
	ExternalID         string
	SourceURL          string
	CoverURL           string
	ChapterCount       int
	LatestChapterTitle string
	Health             string
	HealthNote         string
	LegacyStoryID      sql.NullInt64
	TOCFetchedAt       int64
}

func loadNovelSources(ctx context.Context, db *sql.DB, novelID int64) ([]novelSourceRow, error) {
	rs, err := db.QueryContext(ctx, `
		SELECT id, novel_id, provider, external_id, source_url, cover_url,
		       chapter_count, latest_chapter_title, health, health_note,
		       legacy_story_id, toc_fetched_at
		FROM novel_sources
		WHERE novel_id=?
		ORDER BY FIELD(health,'active','vip_only','blocked','mismatch','dead'),
		         (provider IN ('ptwxz','qimao','tadu')) DESC,
		         chapter_count DESC, id ASC`, novelID)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	var list []novelSourceRow
	for rs.Next() {
		var s novelSourceRow
		if err := rs.Scan(&s.ID, &s.NovelID, &s.Provider, &s.ExternalID, &s.SourceURL, &s.CoverURL,
			&s.ChapterCount, &s.LatestChapterTitle, &s.Health, &s.HealthNote,
			&s.LegacyStoryID, &s.TOCFetchedAt); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rs.Err()
}

func pickNovelSource(sources []novelSourceRow, preferredID int64) (novelSourceRow, bool) {
	if len(sources) == 0 {
		return novelSourceRow{}, false
	}
	if preferredID > 0 {
		for _, s := range sources {
			if s.ID == preferredID {
				return s, true
			}
		}
	}
	// Prefer active source with either Pull-on-Read support or legacy R2 chapters, highest chapter_count
	for _, s := range sources {
		if s.Health == "active" {
			def, _ := getProviderDef(s.Provider)
			if def.PullSupported || s.LegacyStoryID.Valid {
				return s, true
			}
		}
	}
	return sources[0], true
}

func providerDisplayName(id string) string {
	switch id {
	case "ptwxz":
		return "PTWXZ"
	case "qimao":
		return "Qimao"
	case "zongheng":
		return "Zongheng"
	case "tadu":
		return "Tadu"
	case "txt80":
		return "TXT80"
	case "txt520":
		return "TXT520"
	case "zxcs":
		return "ZXCS"
	case "local":
		return "Thong Thả"
	default:
		return id
	}
}

// GetNovelDetail serves GET /api/books/{id}?source={sid}&refresh=1 using the 3-tier schema.
func GetNovelDetail(ctx context.Context, db *sql.DB, novelID, preferredSourceID int64, forceRefresh bool) (object, error) {
	var (
		id, createdAt, updatedAt                             int64
		origTitle, origAuthor, title, author, genre, status  string
		origDesc, desc, coverURL, coverSource                string
		bestChapters, sourceCount, readCount, audioCount     int
		legacyStoryID                                        sql.NullInt64
	)
	err := db.QueryRowContext(ctx, `
		SELECT id, original_title, original_author, title, author, genre, status,
		       COALESCE(original_description,''), COALESCE(description,''),
		       cover_url, cover_source, best_chapter_count, source_count,
		       read_count, audio_count, legacy_story_id, created_at, updated_at
		FROM novels WHERE id=?`, novelID).Scan(
		&id, &origTitle, &origAuthor, &title, &author, &genre, &status,
		&origDesc, &desc, &coverURL, &coverSource, &bestChapters, &sourceCount,
		&readCount, &audioCount, &legacyStoryID, &createdAt, &updatedAt)
	if err != nil {
		return nil, err
	}

	storyDictID := int(id)
	if legacyStoryID.Valid {
		storyDictID = int(legacyStoryID.Int64)
	}

	// Live translate description from original_description if available
	if origDesc != "" && hasHan(origDesc) {
		desc = convertWithStory(cut(origDesc, 10000), storyDictID)
	} else if hasHan(desc) {
		desc = convertWithStory(desc, storyDictID)
	} else if strings.Contains(desc, "{") {
		desc = reBraceChoice.ReplaceAllString(desc, "$1")
	}

	// Check if legacy local cover blob exists
	hasLocalCover := 0
	if legacyStoryID.Valid {
		_ = db.QueryRowContext(ctx, "SELECT (cover_hash IS NOT NULL OR cover IS NOT NULL) FROM stories WHERE id=?", legacyStoryID.Int64).Scan(&hasLocalCover)
	}

	sources, err := loadNovelSources(ctx, db, id)
	if err != nil {
		return nil, err
	}
	activeSrc, hasSrc := pickNovelSource(sources, preferredSourceID)

	chapters := []map[string]any{}
	var tocErrMsg string
	if hasSrc {
		def, _ := getProviderDef(activeSrc.Provider)
		if def.PullSupported && (activeSrc.Health == "active" || activeSrc.Health == "vip_only") {
			if terr := ensureSourceTOC(ctx, db, activeSrc, forceRefresh); terr != nil {
				tocErrMsg = terr.Error()
			} else {
				// Reload updated chapter count / toc_fetched_at
				_ = db.QueryRowContext(ctx, "SELECT chapter_count, toc_fetched_at FROM novel_sources WHERE id=?", activeSrc.ID).Scan(&activeSrc.ChapterCount, &activeSrc.TOCFetchedAt)
			}
			chRows, cerr := rows(ctx, db, `
				SELECT seq AS id, original_title AS title, r2_cached AS cached, 'ok' AS quality
				FROM source_chapters WHERE source_id=? ORDER BY seq`, activeSrc.ID)
			if cerr == nil {
				for _, ch := range chRows {
					t := str(ch["title"])
					if hasHan(t) {
						ch["title"] = titleVIWithStory(t, storyDictID)
					}
				}
				chapters = chRows
			}
		} else if activeSrc.LegacyStoryID.Valid {
			chRows, cerr := rows(ctx, db, `
				SELECT seq AS id, title, active_audio AS audio, quality, source_number
				FROM chapters WHERE story_id=? AND published=1 ORDER BY seq`, activeSrc.LegacyStoryID.Int64)
			if cerr == nil {
				for _, ch := range chRows {
					t := str(ch["title"])
					if hasHan(t) {
						ch["title"] = titleVIWithStory(t, storyDictID)
					} else if strings.Contains(t, "{") {
						ch["title"] = reBraceChoice.ReplaceAllString(t, "$1")
					}
				}
				chapters = chRows
			}
		}
	}

	// Build public sources array
	srcJSON := make([]object, 0, len(sources))
	for _, s := range sources {
		def, _ := getProviderDef(s.Provider)
		cnt := s.ChapterCount
		if hasSrc && s.ID == activeSrc.ID && len(chapters) > 0 {
			cnt = len(chapters)
		}
		srcJSON = append(srcJSON, object{
			"id":           s.ID,
			"provider":     s.Provider,
			"name":         providerDisplayName(s.Provider),
			"externalId":   s.ExternalID,
			"sourceUrl":    s.SourceURL,
			"chapterCount": cnt,
			"health":       s.Health,
			"healthNote":   s.HealthNote,
			"pullable":     def.PullSupported || s.LegacyStoryID.Valid,
			"tocFetchedAt": s.TOCFetchedAt,
		})
	}

	out := object{
		"id":            id,
		"title":         title,
		"author":        author,
		"originalTitle": origTitle,
		"genre":         genre,
		"status":        status,
		"description":   desc,
		"cover":         coverURL,
		"hasCover":      hasLocalCover,
		"total":         len(chapters),
		"bestTotal":     max(bestChapters, len(chapters)),
		"audioCount":    audioCount,
		"reads":         readCount,
		"sourceCount":   len(sources),
		"sources":       srcJSON,
		"chapters":      chapters,
		"created_at":    createdAt,
		"updated_at":    updatedAt,
	}
	if hasSrc {
		out["activeSourceId"] = activeSrc.ID
		out["activeSource"] = object{
			"id":           activeSrc.ID,
			"provider":     activeSrc.Provider,
			"name":         providerDisplayName(activeSrc.Provider),
			"health":       activeSrc.Health,
			"healthNote":   activeSrc.HealthNote,
			"tocFetchedAt": activeSrc.TOCFetchedAt,
			"tocError":     tocErrMsg,
		}
	}
	return out, nil
}

// GetNovelChapter serves GET /api/books/{id}/{seq}?source={sid}&lang=vi(&tokens=1)
// using Tier-2 Pull-on-Read + Cloudflare R2 gzip cache + live 1ms translation.
func GetNovelChapter(ctx context.Context, db *sql.DB, novelID int64, seq int, preferredSourceID int64, vi, withTokens bool) (any, error) {
	sources, err := loadNovelSources(ctx, db, novelID)
	if err != nil {
		return nil, err
	}
	if len(sources) == 0 {
		return nil, sql.ErrNoRows
	}
	activeSrc, _ := pickNovelSource(sources, preferredSourceID)

	var legacyStoryID sql.NullInt64
	_ = db.QueryRowContext(ctx, "SELECT legacy_story_id FROM novels WHERE id=?", novelID).Scan(&legacyStoryID)
	storyDictID := int(novelID)
	if legacyStoryID.Valid {
		storyDictID = int(legacyStoryID.Int64)
	}

	if !withTokens && novelID > 0 {
		go func(nid int64, lid sql.NullInt64) {
			qCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_, _ = db.ExecContext(qCtx, "UPDATE novels SET read_count=read_count+1 WHERE id=?", nid)
			if lid.Valid {
				_, _ = db.ExecContext(qCtx, "UPDATE stories SET read_count=COALESCE(read_count,0)+1 WHERE id=?", lid.Int64)
			}
		}(novelID, legacyStoryID)
	}

	def, _ := getProviderDef(activeSrc.Provider)

	// Path A: Legacy R2 bundle / MySQL chapters (txt80 / local)
	if !def.PullSupported && activeSrc.LegacyStoryID.Valid {
		legacyPath := fmt.Sprintf("/api/books/%d/%d", activeSrc.LegacyStoryID.Int64, seq)
		res, err := book(ctx, db, legacyPath, vi, withTokens)
		if err == nil {
			if obj, ok := res.(object); ok {
				obj["sourceId"] = activeSrc.ID
				obj["provider"] = activeSrc.Provider
			}
		}
		return res, err
	}

	// Path B: Non-readable dead/blocked source
	if activeSrc.Health != "active" && activeSrc.Health != "vip_only" {
		return object{
			"id":       seq,
			"page":     fmt.Sprintf("ns%dc%d", activeSrc.ID, seq),
			"title":    fmt.Sprintf("Chương %d", seq),
			"body":     "",
			"quality":  activeSrc.Health,
			"sourceId": activeSrc.ID,
			"provider": activeSrc.Provider,
			"note":     activeSrc.HealthNote,
		}, nil
	}

	// Path C: Tier-2 Pull-on-Read!
	prov, ok := getLiveProvider(activeSrc.Provider)
	if !ok {
		return nil, sql.ErrNoRows
	}

	var chExtID, origTitle string
	var r2Cached int
	err = db.QueryRowContext(ctx,
		"SELECT external_chapter_id, original_title, r2_cached FROM source_chapters WHERE source_id=? AND seq=?",
		activeSrc.ID, seq,
	).Scan(&chExtID, &origTitle, &r2Cached)
	if err == sql.ErrNoRows {
		// User jumped straight to chapter URL before TOC was fetched -> lazy fetch TOC now
		if terr := ensureSourceTOC(ctx, db, activeSrc, false); terr != nil {
			return nil, terr
		}
		err = db.QueryRowContext(ctx,
			"SELECT external_chapter_id, original_title, r2_cached FROM source_chapters WHERE source_id=? AND seq=?",
			activeSrc.ID, seq,
		).Scan(&chExtID, &origTitle, &r2Cached)
	}
	if err != nil {
		return nil, err
	}

	// 1. Check RAM LRU + Cloudflare R2 cache
	var rawBody string
	fromCache := false
	if r2 != nil {
		if body, rerr := r2.GetLazyChapter(ctx, activeSrc.Provider, activeSrc.ExternalID, seq); rerr == nil && body != "" {
			rawBody = body
			fromCache = true
		}
	}

	// 2. Cache MISS -> Pull single chapter (~8 KB HTML, ~0.25s) from upstream!
	if rawBody == "" {
		fetchCtx, cancel := context.WithTimeout(ctx, 18*time.Second)
		body, ferr := prov.FetchChapter(fetchCtx, activeSrc.ExternalID, activeSrc.SourceURL, chExtID)
		cancel()
		if errors.Is(ferr, errVIPChapter) {
			return object{
				"id":       seq,
				"page":     fmt.Sprintf("ns%dc%d", activeSrc.ID, seq),
				"title":    titleVIWithStory(origTitle, storyDictID),
				"body":     "",
				"quality":  "vip",
				"sourceId": activeSrc.ID,
				"provider": activeSrc.Provider,
				"note":     fmt.Sprintf("Chương này bị khóa VIP trên nguồn %s. Vui lòng quay lại trang truyện và chọn nguồn miễn phí khác (như PTWXZ hoặc TXT80).", providerDisplayName(activeSrc.Provider)),
			}, nil
		}
		if ferr != nil {
			return object{
				"id":       seq,
				"page":     fmt.Sprintf("ns%dc%d", activeSrc.ID, seq),
				"title":    titleVIWithStory(origTitle, storyDictID),
				"body":     "",
				"quality":  "error",
				"sourceId": activeSrc.ID,
				"provider": activeSrc.Provider,
				"note":     fmt.Sprintf("Nguồn %s tạm thời không trả được chương này (%v). Hãy thử lại sau hoặc chọn nguồn khác ở trang truyện.", providerDisplayName(activeSrc.Provider), ferr),
			}, nil
		}
		rawBody = body

		// 3. Async gzip & cache to Cloudflare R2 (~3 KB) for future readers!
		if r2 != nil {
			go func(provID, extID string, sID int64, sq int, text string) {
				pCtx, pCancel := context.WithTimeout(context.Background(), 15*time.Second)
				defer pCancel()
				if perr := r2.PutLazyChapter(pCtx, provID, extID, sq, text); perr == nil {
					_, _ = db.ExecContext(pCtx, "UPDATE source_chapters SET r2_cached=1, chars=? WHERE source_id=? AND seq=?",
						utf8.RuneCountInString(text), sID, sq)
				}
			}(activeSrc.Provider, activeSrc.ExternalID, activeSrc.ID, seq, rawBody)
		}
	}

	// 4. Live 1ms translation with 1.38M flatDict + story glossary
	outTitle := origTitle
	outBody := rawBody
	engine := "raw"
	if vi {
		outTitle = titleVIWithStory(origTitle, storyDictID)
		outBody = convertWithStory(rawBody, storyDictID)
		engine = "vietphrase"
	}
	res := object{
		"id":       seq,
		"page":     fmt.Sprintf("ns%dc%d", activeSrc.ID, seq),
		"title":    outTitle,
		"body":     outBody,
		"quality":  "ok",
		"engine":   engine,
		"sourceId": activeSrc.ID,
		"provider": activeSrc.Provider,
		"cached":   fromCache,
	}
	if vi && withTokens && hasHan(rawBody) {
		res["tokens"] = tokenizeWithStory(rawBody, storyDictID)
	}
	return res, nil
}

// ListUnifiedLibrary serves GET /api/library directly from the normalized `novels` table.
func ListUnifiedLibrary(ctx context.Context, db *sql.DB, p url.Values) (object, error) {
	q := clean(p.Get("q"), 150)
	genreFilter := clean(p.Get("genre"), 100)
	if genreFilter == "all" {
		genreFilter = ""
	}
	formatFilter := p.Get("format")
	sizeFilter := p.Get("size")
	sortBy := p.Get("sort")

	// Collect genres
	genreSet := map[string]struct{}{}
	for code, label := range sections {
		if code != "all" {
			genreSet[label] = struct{}{}
		}
	}
	if grs, gerr := db.QueryContext(ctx, "SELECT DISTINCT genre FROM novels WHERE genre != ''"); gerr == nil {
		for grs.Next() {
			var g string
			if grs.Scan(&g) == nil && g != "" {
				genreSet[g] = struct{}{}
			}
		}
		grs.Close()
	}
	genres := make([]string, 0, len(genreSet))
	for g := range genreSet {
		genres = append(genres, g)
	}
	sort.Strings(genres)

	var terms []string
	var args []any
	if q != "" {
		v := like(q)
		terms = append(terms, "(n.title LIKE ? ESCAPE '!' OR n.author LIKE ? ESCAPE '!' OR n.original_title LIKE ? ESCAPE '!' OR n.original_author LIKE ? ESCAPE '!')")
		args = append(args, v, v, v, v)
	}
	if genreFilter != "" {
		terms = append(terms, "n.genre=?")
		args = append(args, genreFilter)
	}
	switch formatFilter {
	case "audio":
		terms = append(terms, "n.audio_count > 0")
	case "ready":
		terms = append(terms, "n.best_chapter_count > 0")
	case "text":
		terms = append(terms, "n.best_chapter_count > 0 AND n.audio_count = 0")
	}
	switch sizeFilter {
	case "short":
		terms = append(terms, "n.best_chapter_count BETWEEN 1 AND 9")
	case "mid":
		terms = append(terms, "n.best_chapter_count BETWEEN 10 AND 100")
	case "long":
		terms = append(terms, "n.best_chapter_count > 100")
	}

	clause := where(terms)
	var total int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM novels n"+clause, args...).Scan(&total); err != nil {
		return nil, err
	}

	pg, _ := strconv.Atoi(p.Get("page"))
	page, pages := paginate(total, pg, 18)
	offset := (page - 1) * 18

	orderBy := "(n.best_chapter_count > 0) DESC, n.source_count DESC, n.read_count DESC, n.id DESC"
	switch sortBy {
	case "chapters":
		orderBy = "n.best_chapter_count DESC, n.source_count DESC, n.id DESC"
	case "az":
		orderBy = "n.title ASC, n.id DESC"
	}

	items, err := rows(ctx, db, `
		SELECT n.id, n.title, n.author, n.original_title AS originalTitle,
		       n.genre, n.status, COALESCE(n.description,'') AS description,
		       n.cover_url AS cover,
		       (n.legacy_story_id IS NOT NULL AND EXISTS(SELECT 1 FROM stories s WHERE s.id=n.legacy_story_id AND (s.cover_hash IS NOT NULL OR s.cover IS NOT NULL))) AS hasCover,
		       n.best_chapter_count AS total,
		       n.audio_count AS audioCount,
		       n.read_count AS `+"`reads`"+`,
		       n.source_count AS sourceCount
		FROM novels n`+clause+` ORDER BY `+orderBy+` LIMIT 18 OFFSET ?`,
		append(args, offset)...)
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		tot, _ := strconv.Atoi(fmt.Sprint(it["total"]))
		sc, _ := strconv.Atoi(fmt.Sprint(it["sourceCount"]))
		it["pending"] = tot == 0 && sc == 0
	}

	return object{"total": total, "page": page, "pages": pages, "genres": genres, "items": items}, nil
}

// ListFeaturedBooks serves GET /api/books (featured/readable books for Home & Leaderboard).
func ListFeaturedBooks(ctx context.Context, db *sql.DB) ([]map[string]any, error) {
	return rows(ctx, db, `
		SELECT n.id, n.title, n.author, n.genre, COALESCE(n.description,'') AS description,
		       'vi' AS language, n.status, '' AS tags,
		       n.original_title, n.original_author, n.created_at, n.updated_at,
		       n.cover_url AS cover,
		       (n.legacy_story_id IS NOT NULL AND EXISTS(SELECT 1 FROM stories s WHERE s.id=n.legacy_story_id AND (s.cover_hash IS NOT NULL OR s.cover IS NOT NULL))) AS hasCover,
		       n.best_chapter_count AS total,
		       n.audio_count AS audioCount,
		       0 AS chars, 0 AS issues,
		       n.read_count AS `+"`reads`"+`,
		       0 AS listens,
		       n.source_count AS sourceCount,
		       COALESCE((SELECT ns.latest_chapter_title FROM novel_sources ns WHERE ns.novel_id=n.id AND ns.latest_chapter_title!='' ORDER BY ns.chapter_count DESC LIMIT 1),
		                (SELECT c.title FROM chapters c WHERE c.story_id=n.legacy_story_id AND c.published=1 ORDER BY c.seq DESC LIMIT 1)) AS latest
		FROM novels n
		WHERE n.best_chapter_count > 0 OR n.legacy_story_id IS NOT NULL
		ORDER BY (n.original_title='剑来') DESC, n.source_count DESC, n.best_chapter_count DESC, n.id DESC
		LIMIT 60`)
}

// RelatedNovels serves GET /api/books/{id}/related from `novels`.
func RelatedNovels(ctx context.Context, db *sql.DB, novelID int64) ([]map[string]any, error) {
	var g string
	_ = db.QueryRowContext(ctx, "SELECT COALESCE(genre,'') FROM novels WHERE id=?", novelID).Scan(&g)
	return rows(ctx, db, `
		SELECT n.id, n.title, n.author, n.genre, n.status, n.read_count AS `+"`reads`"+`,
		       n.cover_url AS cover,
		       (n.legacy_story_id IS NOT NULL AND EXISTS(SELECT 1 FROM stories s WHERE s.id=n.legacy_story_id AND (s.cover_hash IS NOT NULL OR s.cover IS NOT NULL))) AS hasCover,
		       n.best_chapter_count AS total,
		       n.audio_count AS audioCount,
		       n.source_count AS sourceCount
		FROM novels n
		WHERE n.id != ? AND (n.best_chapter_count > 0 OR n.legacy_story_id IS NOT NULL)
		ORDER BY (n.genre = ?) DESC, n.source_count DESC, n.read_count DESC, n.id DESC
		LIMIT 6`, novelID, g)
}

// SyncCatalogEntryToNovels mirrors a newly crawled catalogEntry into novels + novel_sources.
func SyncCatalogEntryToNovels(ctx context.Context, db *sql.DB, e catalogEntry) {
	if e.OriginalTitle == "" || e.Provider == "" {
		return
	}
	extID := e.SourceID
	switch e.Provider {
	case "tadu":
		extID = strings.TrimPrefix(extID, "tadu_")
	case "txt520":
		extID = strings.TrimPrefix(extID, "t520_")
	case "ptwxz":
		extID = strings.TrimPrefix(strings.TrimPrefix(extID, "ptw_"), "ptwxz_")
	case "zxcs":
		extID = strings.TrimPrefix(extID, "zxcs_")
	case "qimao":
		extID = strings.TrimPrefix(extID, "qimao_")
	}
	meta := &SourceMeta{
		Provider:       e.Provider,
		ExternalID:     extID,
		SourceURL:      e.SourceURL,
		OriginalTitle:  e.OriginalTitle,
		OriginalAuthor: e.OriginalAuthor,
		Genre:          sections[e.Section],
		Status:         e.Status,
		Description:    e.Description,
		CoverURL:       e.CoverURL,
		Health:         "active",
	}
	_, _, _ = UpsertNovelAndSource(ctx, db, meta)
}

// CheckSourcesHealth probes live sources for a novel (or top sources) and updates health status.
func CheckSourcesHealth(ctx context.Context, db *sql.DB, novelID int64) (object, error) {
	sources, err := loadNovelSources(ctx, db, novelID)
	if err != nil {
		return nil, err
	}
	checked, alive, failed := 0, 0, 0
	for _, s := range sources {
		prov, ok := getLiveProvider(s.Provider)
		if !ok {
			continue
		}
		checked++
		pCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		toc, terr := prov.FetchTOC(pCtx, s.ExternalID, s.SourceURL)
		cancel()
		if terr == nil && len(toc) > 0 {
			alive++
			_ = saveSourceTOC(ctx, db, s.ID, toc)
			newHealth := "active"
			if s.Provider == "zongheng" {
				newHealth = "vip_only"
			}
			_, _ = db.ExecContext(ctx, "UPDATE novel_sources SET health=?, last_checked_at=? WHERE id=?", newHealth, now(), s.ID)
		} else {
			failed++
			_, _ = db.ExecContext(ctx, "UPDATE novel_sources SET last_checked_at=? WHERE id=?", now(), s.ID)
		}
	}
	return object{
		"checked": checked,
		"alive":   alive,
		"failed":  failed,
		"message": fmt.Sprintf("Đã kiểm tra %d nguồn sống: %d hoạt động tốt, %d lỗi.", checked, alive, failed),
	}, nil
}
