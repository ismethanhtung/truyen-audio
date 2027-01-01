package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	errContentBlocked = errors.New("Nội dung bị từ chối bởi bộ lọc an toàn pháp lý (chủ quyền / nội dung cấm).")
	errRightsBlocked  = errors.New("Tác phẩm đang thuộc diện hạn chế theo yêu cầu bảo vệ bản quyền.")
	errStreamDisabled = errors.New("Hệ thống đang bật chế độ an toàn tuyệt đối (tắt tải chương qua máy chủ). Vui lòng dùng Trình đọc tệp cục bộ trên máy của bạn.")
)

// allowServerStream implements the 1-second emergency kill-switch (ALLOW_SERVER_STREAM=false).
func allowServerStream() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("ALLOW_SERVER_STREAM")))
	return v != "false" && v != "0" && v != "off"
}

func complianceContactEmail() string {
	return env("COPYRIGHT_CONTACT_EMAIL", "ismethanhtung1@gmail.com")
}

// getSystemPolicy returns live verifiable compliance flags + live safety block counters for GET /api/policy.
func getSystemPolicy(ctx context.Context, db *sql.DB) object {
	blocked := loadComplianceMetrics(ctx, db)
	return object{
		"allowServerStream":     allowServerStream(),
		"zeroStorage":           true,
		"r2ChapterCache":        false,
		"clientTranslationOnly": true,
		"audioEnabled":          false,
		"textOnlyCatalog":       false,
		"coverImagesEnabled":    true,
		"copiedSynopsisEnabled": false,
		"publicEmbedEnabled":    false,
		"socialFeaturesEnabled": false,
		"commercialPaywall":     false,
		"safetyFirewallEnabled": true,
		"takedownSlaHours":      24,
		"contactEmail":          complianceContactEmail(),
		"blockedStats":          blocked,
		"legalFramework": []string{
			"Luật Sở hữu trí tuệ (sửa đổi 2022 & Luật 131/2025/QH15)",
			"Nghị định 17/2023/NĐ-CP & Nghị định 341/2025/NĐ-CP",
			"Bộ luật Hình sự 2015 (Điều 225, 326, 344)",
			"Luật Xuất bản 2012 & Luật An ninh mạng 2018",
			"Nghị định 147/2024/NĐ-CP (không vận hành tính năng Mạng xã hội)",
			"Luật Bảo vệ dữ liệu cá nhân 91/2025/QH15",
		},
	}
}

func recordComplianceBlock(ctx context.Context, db *sql.DB, category string, delta int64) {
	if db == nil || delta <= 0 {
		return
	}
	key := "blocked_" + category
	if isSQLite() {
		sqliteWriteMu.Lock()
		_, _ = db.ExecContext(ctx, `
			INSERT INTO compliance_metrics(metric_key, metric_value, updated_at)
			VALUES(?, ?, ?)
			ON CONFLICT(metric_key) DO UPDATE SET metric_value = compliance_metrics.metric_value + excluded.metric_value, updated_at = excluded.updated_at`,
			key, delta, now())
		sqliteWriteMu.Unlock()
		return
	}
	_, _ = db.ExecContext(ctx, `
		INSERT INTO compliance_metrics(metric_key, metric_value, updated_at)
		VALUES(?, ?, ?)
		ON DUPLICATE KEY UPDATE metric_value = metric_value + VALUES(metric_value), updated_at = VALUES(updated_at)`,
		key, delta, now())
}

func loadComplianceMetrics(ctx context.Context, db *sql.DB) object {
	stats := object{
		"total":       int64(0),
		"sovereignty": int64(0),
		"adult":       int64(0),
		"category":    int64(0),
		"rights":      int64(0),
	}
	if db == nil {
		return stats
	}
	rs, err := db.QueryContext(ctx, "SELECT metric_key, metric_value FROM compliance_metrics")
	if err != nil {
		return stats
	}
	defer rs.Close()
	var total int64
	for rs.Next() {
		var k string
		var v int64
		if rs.Scan(&k, &v) != nil {
			continue
		}
		switch k {
		case "blocked_sovereignty":
			stats["sovereignty"] = v
			total += v
		case "blocked_adult_content", "blocked_adult":
			cur, _ := stats["adult"].(int64)
			stats["adult"] = cur + v
			total += v
		case "blocked_category":
			stats["category"] = v
			total += v
		case "blocked_rights":
			stats["rights"] = v
			total += v
		}
	}
	stats["total"] = total
	return stats
}

// ensureComplianceSchema idempotently creates the rights_blacklist and takedown_requests tables.
func ensureComplianceSchema(ctx context.Context, db *sql.DB) error {
	if isSQLite() {
		return nil
	}
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS blocked_catalog_log (
			id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
			provider VARCHAR(32) NOT NULL DEFAULT '',
			original_title VARCHAR(255) NOT NULL,
			title VARCHAR(300) NOT NULL DEFAULT '',
			author VARCHAR(200) NOT NULL DEFAULT '',
			reason VARCHAR(32) NOT NULL,
			matched_rule VARCHAR(160) NOT NULL DEFAULT '',
			created_at BIGINT NOT NULL DEFAULT 0,
			UNIQUE KEY uq_bcl_title_reason (original_title(190), reason),
			KEY idx_bcl_reason_time (reason, created_at DESC, id DESC)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
		`CREATE TABLE IF NOT EXISTS rights_blacklist (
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
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
		`CREATE TABLE IF NOT EXISTS takedown_requests (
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
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
		`CREATE TABLE IF NOT EXISTS compliance_metrics (
			metric_key VARCHAR(64) NOT NULL PRIMARY KEY,
			metric_value BIGINT NOT NULL DEFAULT 0,
			updated_at BIGINT NOT NULL DEFAULT 0
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
		`CREATE TABLE IF NOT EXISTS safety_keywords (
			id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
			category ENUM('sovereignty','adult','category') NOT NULL DEFAULT 'sovereignty',
			keyword VARCHAR(160) NOT NULL,
			created_at BIGINT NOT NULL,
			UNIQUE KEY uq_sk_cat_kw (category, keyword)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
	}
	for _, s := range stmts {
		if _, err := db.ExecContext(ctx, s); err != nil {
			return err
		}
	}
	return nil
}

// Layer 1: RAM Content & Metadata Safety Firewall.
// Blocks territorial sovereignty violations, anti-Vietnam historical distortions, and explicit 18+/adult content.
var sovereigntyBlockTerms = []string{
	"九段线",
	"十段线",
	"九段線",
	"十段線",
	"南海九段线",
	"南海十段线",
	"u形线",
	"u型线",
	"西沙群岛自古以来",
	"南沙群岛自古以来",
	"南海诸岛自古以来",
	"西沙群岛属于中国",
	"南沙群岛属于中国",
	"黄岩岛属于中国",
	"三沙市",
	"对越自卫反击战",
	"惩罚越南",
	"教训越南",
	"越南猴子",
	"猴国",
	"交趾省",
	"收复越南",
	"占领河内",
	"踏平河内",
	"灭亡越南",
	"đường lưỡi bò",
	"đường chín đoạn",
	"đường mười đoạn",
	"đường chữ u phi pháp",
}

var explicitAdultBlockTerms = []string{
	"高h肉文",
	"肉文合集",
	"肉文小说",
	"np肉文",
	"1v1肉文",
	"辣文",
	"乱伦小说",
	"母子乱伦",
	"父女乱伦",
	"兄妹乱伦",
	"强奸描写",
	"迷奸",
	"轮奸",
	"成人情色小说",
	"色情小说",
	"情色小说",
	"黄文",
	"工口小说",
	"禁书18+",
	"耽美肉文",
	"truyện sắc 18+",
	"truyện cao h",
	"loạn luân 18+",
	"sắc hiệp 18+",
	"dâm thư",
	// Unambiguous explicit 18+ markers (never match clean novels)
	"av女优",
	"av女演员",
	"av男优",
	"av拍摄",
	"av quay chụp",
	"quay phim av",
	"po18",
	"高h",
	"肉文",
	"thịt văn",
	"淫穴",
	"huyệt dâm",
	"肉棒",
	"肏屄",
	"淫水",
	"日日偷欢",
	"ngày ngày thâu hoan",
	"nhục dục nuông chiều",
	"bị thao lật",
	"耽美",
	"纯爱",
	"sắc tình",
	"loạn luân",
	"乱伦",
	"吃肉",
	"ăn thịt hành trình",
	"被男人操",
	"被操",
	"高h",
	"肉文",
	"dụ bắt",
	"誘捕",
	"诱捕",
}

var explicitAdultBlockRegexes = []*regexp.Regexp{
	// Tagged explicit markers anywhere in a line: (H), [H], (Cao H), (18+), (R18), (NP H), (NPH), (1v1 H), [Thầy Trò H], (Cổ Ngôn 1 V1 Cao H)
	regexp.MustCompile(`(?im)[\(（\[【][^\)）\]】]{0,28}(?:\b(?:h|nph|np\s*h|cao\s*h|1\s*v\s*1\s*h|sm\s*h|18\+|r18)\b|高\s*h)\s*[\)）\]】]`),
	// Trailing " H" tag after closing bracket on ANY line (multiline (?m)!), e.g. "那个男人有点野 BL（1v1）h\n..." or "错位关系（校园1v1）h"
	regexp.MustCompile(`(?im)[\)）\]】]\s*(?:h|高\s*h|nph)\s*$`),
	// Standalone Cao H / 高H / H文 / 1v1 H / NPH / BL tokens
	regexp.MustCompile(`(?im)(?:^|[\s（(\[【·\-_/])(?:cao\s*h|高\s*h|h\s*文|np\s*h|nph|1\s*v\s*1\s*h)(?:$|[\s）)\]】!！?？,，.。/])`),
	// Standalone BL tag in title (avoiding words like "block", "black", "blue")
	regexp.MustCompile(`(?im)(?:^|[\s（(\[【·\-_/])bl(?:$|[\s（(\[【）)\]】!！?？,，.。/])`),
	// "操逼" must NOT match across "曹操" + "逼婚" (Tào Tháo bức hôn)
	regexp.MustCompile(`(?:^|[^曹])操逼`),
	// "AV" strictly paired with filming / adult actor context (never matches Avatar/Java/Save)
	regexp.MustCompile(`(?i)(?:\bav\b.{0,20}(?:拍摄|女优|女演员|男优|quay\s*chụp|diễn\s*viên|phim)|(?:拍摄|女优|女演员|男优|quay\s*chụp).{0,20}\bav\b)`),
}

type softAdultSignal struct {
	id    string
	terms []string
	re    *regexp.Regexp
}

// Soft signals: NEVER include clean romance tags like "1v1" or "宠爱".
// Require >= 2 distinct signals to flag a title/synopsis, preventing false positives on good books.
var adultSoftSignals = []softAdultSignal{
	{id: "tiaojiao", terms: []string{"调教", "dạy dỗ"}},
	{id: "touhuan", terms: []string{"偷欢", "thâu hoan"}},
	{id: "qingshi", terms: []string{"情事", "tình sự"}},
	{id: "rouyu", terms: []string{"肉欲", "nhục dục"}},
	{id: "qingse", terms: []string{"情色", "tình sắc"}},
	{id: "chuangxi", terms: []string{"床戏", "cảnh giường chiếu"}},
	{id: "shangchuang", terms: []string{"上床", "lên giường"}},
	{id: "yin", terms: []string{"淫", "dâm đãng", "dâm dục"}},
	{id: "sex", terms: []string{"啪啪啪", "做爱", "性爱"}},
	{id: "yuti", terms: []string{"玉体横陈", "ngọc thể hoành trần"}},
	{id: "chunyao", terms: []string{"春药", "thuốc kích dục"}},
	{id: "routi", terms: []string{"肉体", "nhục thể"}},
	{id: "np_tag", re: regexp.MustCompile(`(?i)[\(（\[【]\s*np\s*[\)）\]】]`)},
}

// Category Gate: block high-risk military/political & danmei/BL sections while keeping normal Tongren (Đồng nhân).
var blockedCategoryKeywords = []string{
	"耽美",
	"纯爱",
	"官场",
	"抗战",
	"军事战争",
	"军旅",
}

var (
	dynKeywordsMu  sync.RWMutex
	dynSovereignty []string
	dynAdult       []string
	dynCategory    []string
)

func loadDynamicSafetyKeywords(ctx context.Context, db *sql.DB) {
	if db == nil {
		return
	}
	rs, err := db.QueryContext(ctx, "SELECT category, keyword FROM safety_keywords")
	if err != nil {
		return
	}
	defer rs.Close()
	var sov, ad, cat []string
	for rs.Next() {
		var c, kw string
		if rs.Scan(&c, &kw) != nil || strings.TrimSpace(kw) == "" {
			continue
		}
		switch c {
		case "sovereignty":
			sov = append(sov, kw)
		case "adult":
			ad = append(ad, kw)
		case "category":
			cat = append(cat, kw)
		}
	}
	dynKeywordsMu.Lock()
	dynSovereignty = sov
	dynAdult = ad
	dynCategory = cat
	dynKeywordsMu.Unlock()
}

func isJunshiSection(section string) bool {
	return strings.EqualFold(strings.TrimSpace(section), "junshi")
}

func isSectionBlocked(section string, extraLabels ...string) bool {
	s := strings.ToLower(strings.TrimSpace(section))
	if s == "junshi" || s == "danmei" || s == "guanchang" {
		return true
	}
	dynKeywordsMu.RLock()
	extraCat := dynCategory
	dynKeywordsMu.RUnlock()
	for _, lbl := range extraLabels {
		low := strings.ToLower(lbl)
		for _, kw := range blockedCategoryKeywords {
			if strings.Contains(low, strings.ToLower(kw)) {
				return true
			}
		}
		for _, kw := range extraCat {
			if kw != "" && strings.Contains(low, strings.ToLower(kw)) {
				return true
			}
		}
	}
	return false
}

func checkContentSafety(text string) (bool, string) {
	blocked, reason, _ := checkContentSafetyDetail(text)
	return blocked, reason
}

func checkContentSafetyDetail(text string) (bool, string, string) {
	if text == "" {
		return false, "", ""
	}
	lower := strings.ToLower(text)
	for _, term := range sovereigntyBlockTerms {
		if strings.Contains(lower, strings.ToLower(term)) {
			return true, "sovereignty", term
		}
	}
	dynKeywordsMu.RLock()
	extraSov := dynSovereignty
	extraAd := dynAdult
	dynKeywordsMu.RUnlock()
	for _, term := range extraSov {
		if term != "" && strings.Contains(lower, strings.ToLower(term)) {
			return true, "sovereignty", "dyn:" + term
		}
	}
	// Check line-by-line for hard blocks (so (?m) regexes and titles never hide inside concatenated text)
	for _, term := range explicitAdultBlockTerms {
		if strings.Contains(lower, strings.ToLower(term)) {
			return true, "adult_content", "term:" + term
		}
	}
	for _, re := range explicitAdultBlockRegexes {
		if re.MatchString(text) {
			return true, "adult_content", "re:" + re.String()
		}
	}
	for _, term := range extraAd {
		if term != "" && strings.Contains(lower, strings.ToLower(term)) {
			return true, "adult_content", "dyn:" + term
		}
	}
	// Soft composite scoring: require >= 2 distinct erotic signals to avoid false positives on clean books.
	softScore := 0
	var softHits []string
	for _, sig := range adultSoftSignals {
		hit := false
		if sig.re != nil {
			hit = sig.re.MatchString(text)
		} else {
			for _, term := range sig.terms {
				if strings.Contains(lower, strings.ToLower(term)) {
					hit = true
					break
				}
			}
		}
		if hit {
			softScore++
			softHits = append(softHits, sig.id)
			if softScore >= 2 {
				return true, "adult_content", "soft:" + strings.Join(softHits, "+")
			}
		}
	}
	return false, "", ""
}

// isHomepageClean applies a stricter editorial curation gate for the public Homepage ONLY
// (rejects even 1 soft adult/BL cue so the front page stays 100% mainstream & family-safe,
// without false-blocking clean books in search/library).
func isHomepageClean(origTitle, title string) bool {
	combined := origTitle + "\n" + title
	if blocked, _ := checkContentSafety(combined); blocked {
		return false
	}
	lower := strings.ToLower(combined)
	for _, kw := range []string{
		"dâm", "淫", "tình dục", "dục hỏa", "thuần h", "song tính",
		"lên giường", "ngọc thể", "đẩy ngã", "bổ nhào", "đụng hư",
		"thịt quá nhiều", "ma đạo tổ sư", "魔道祖师", "天官赐福", "thiên quan chúc phúc",
		"ngủ nhân vật phản diện", "lại tới một lần nữa", "tính phúc",
	} {
		if strings.Contains(lower, kw) {
			return false
		}
	}
	// Reject any soft adult signal on the homepage (e.g. [NP], 偷欢, 情事, 肉欲, 调教...)
	for _, sig := range adultSoftSignals {
		if sig.re != nil {
			if sig.re.MatchString(combined) {
				return false
			}
		} else {
			for _, term := range sig.terms {
				if strings.Contains(lower, strings.ToLower(term)) {
					return false
				}
			}
		}
	}
	return true
}

var (
	chapterSafetyHitsMu sync.Mutex
	chapterSafetyHits   = map[int64]map[int]struct{}{}
)

// quarantineNovelAuto idempotently quarantines a novel in rights_blacklist (Zero-Storage: stores only ID/title/reason).
func quarantineNovelAuto(ctx context.Context, db *sql.DB, novelID int64, origTitle, title, reason, holder string) {
	if db == nil || novelID <= 0 {
		return
	}
	if blocked, _, _ := isRightsBlocked(ctx, db, novelID, origTitle, title); blocked {
		return
	}
	_ = ensureComplianceSchema(ctx, db)
	if holder == "" {
		holder = "Bộ lọc An toàn Tự động"
	}
	dbReason := "auto_" + reason
	ts := now()
	if isSQLite() {
		sqliteWriteMu.Lock()
		_, _ = db.ExecContext(ctx, `
			INSERT INTO rights_blacklist(novel_id, original_title, title, rights_holder, reason, status, created_at)
			SELECT ?, ?, ?, ?, ?, 'quarantined', ?
			WHERE NOT EXISTS (SELECT 1 FROM rights_blacklist WHERE novel_id=? AND status IN ('blocked','quarantined'))`,
			novelID, cut(origTitle, 250), cut(title, 250), holder, dbReason, ts, novelID)
		sqliteWriteMu.Unlock()
	} else {
		_, _ = db.ExecContext(ctx, `
			INSERT INTO rights_blacklist(novel_id, original_title, title, rights_holder, reason, status, created_at)
			SELECT ?, ?, ?, ?, ?, 'quarantined', ?
			FROM DUAL
			WHERE NOT EXISTS (SELECT 1 FROM rights_blacklist WHERE novel_id=? AND status IN ('blocked','quarantined'))`,
			novelID, cut(origTitle, 250), cut(title, 250), holder, dbReason, ts, novelID)
	}
	addRightsCacheEntry(db, novelID, origTitle, title, holder, "")
	invalidateCatalogCaches()
}

// recordChapterSafetyHit auto-quarantines immediately on sovereignty violations,
// and after 2 distinct violating chapters on adult_content to avoid false positives on clean books.
func recordChapterSafetyHit(ctx context.Context, db *sql.DB, novelID int64, seq int, origTitle, title, reason string) {
	if db == nil || novelID <= 0 {
		return
	}
	if reason == "sovereignty" {
		quarantineNovelAuto(ctx, db, novelID, origTitle, title, reason, "Bộ lọc Chủ quyền RAM")
		return
	}
	chapterSafetyHitsMu.Lock()
	seqs := chapterSafetyHits[novelID]
	if seqs == nil {
		seqs = map[int]struct{}{}
		chapterSafetyHits[novelID] = seqs
	}
	seqs[seq] = struct{}{}
	count := len(seqs)
	chapterSafetyHitsMu.Unlock()
	if count >= 2 {
		quarantineNovelAuto(ctx, db, novelID, origTitle, title, reason, "Bộ lọc 18+ RAM (≥2 chương)")
	}
}

type rightsBlockEntry struct {
	holder      string
	officialURL string
}

var rightsMemCache struct {
	sync.RWMutex
	db         *sql.DB
	loadedAt   time.Time
	refreshing bool
	byID       map[int64]rightsBlockEntry
	byOrig     map[string]rightsBlockEntry
	byTitle    map[string]rightsBlockEntry
}

var rightsLoadMu sync.Mutex

func invalidateRightsCache() {
	rightsMemCache.Lock()
	rightsMemCache.loadedAt = time.Time{}
	rightsMemCache.refreshing = false
	rightsMemCache.Unlock()
}

// addRightsCacheEntry updates the in-RAM rights_blacklist cache in O(1) without wiping
// 73,000+ rows or triggering a synchronous SQLite scan + GC storm on user searches!
func addRightsCacheEntry(db *sql.DB, novelID int64, origTitle, title, holder, officialURL string) {
	if db == nil {
		return
	}
	ent := rightsBlockEntry{holder: holder, officialURL: officialURL}
	rightsMemCache.Lock()
	if rightsMemCache.db == db && !rightsMemCache.loadedAt.IsZero() {
		if novelID > 0 {
			rightsMemCache.byID[novelID] = ent
		}
		if o := strings.TrimSpace(origTitle); o != "" {
			rightsMemCache.byOrig[o] = ent
		}
		if t := strings.ToLower(strings.TrimSpace(title)); t != "" {
			rightsMemCache.byTitle[t] = ent
		}
	}
	rightsMemCache.Unlock()
	if novelID > 0 {
		globalSearchMeta.markBlocked(db, novelID)
	}
}

func loadRightsCacheFromDB(ctx context.Context, db *sql.DB) bool {
	rightsLoadMu.Lock()
	defer rightsLoadMu.Unlock()

	// Double-check after acquiring singleflight lock so concurrent goroutines never stampede!
	rightsMemCache.RLock()
	if rightsMemCache.db == db && !rightsMemCache.loadedAt.IsZero() && time.Since(rightsMemCache.loadedAt) < 30*time.Minute {
		rightsMemCache.RUnlock()
		return true
	}
	rightsMemCache.RUnlock()

	// Fast check: in unit tests that only mock the point-lookup query, fall back gracefully if full load fails
	rs, err := db.QueryContext(ctx, `
		SELECT COALESCE(novel_id, 0), COALESCE(original_title, ''), COALESCE(title, ''),
		       COALESCE(rights_holder, ''), COALESCE(official_url, '')
		FROM rights_blacklist
		WHERE status IN ('quarantined','blocked')`)
	if err != nil {
		return false
	}
	defer rs.Close()
	byID := make(map[int64]rightsBlockEntry, 1024)
	byOrig := make(map[string]rightsBlockEntry, 1024)
	byTitle := make(map[string]rightsBlockEntry, 1024)
	for rs.Next() {
		var nid int64
		var orig, tit, holder, urlStr string
		if rs.Scan(&nid, &orig, &tit, &holder, &urlStr) != nil {
			continue
		}
		ent := rightsBlockEntry{holder: holder, officialURL: urlStr}
		if nid > 0 {
			byID[nid] = ent
		}
		if o := strings.TrimSpace(orig); o != "" {
			byOrig[o] = ent
		}
		if t := strings.ToLower(strings.TrimSpace(tit)); t != "" {
			byTitle[t] = ent
		}
	}
	if rs.Err() != nil {
		return false
	}
	loadedAt := time.Now()
	rightsMemCache.Lock()
	rightsMemCache.db = db
	rightsMemCache.byID = byID
	rightsMemCache.byOrig = byOrig
	rightsMemCache.byTitle = byTitle
	rightsMemCache.loadedAt = loadedAt
	rightsMemCache.refreshing = false
	rightsMemCache.Unlock()
	globalSearchMeta.syncBlockedIDs(db, byID, loadedAt)
	return true
}

func ensureRightsCache(ctx context.Context, db *sql.DB) {
	if db == nil {
		return
	}
	rightsMemCache.RLock()
	loaded := rightsMemCache.db == db && !rightsMemCache.loadedAt.IsZero()
	if loaded {
		stale := time.Since(rightsMemCache.loadedAt) >= 30*time.Minute
		alreadyRefreshing := rightsMemCache.refreshing
		rightsMemCache.RUnlock()
		// Non-blocking Stale-While-Revalidate: NEVER stall user searches after initial warm!
		if stale && !alreadyRefreshing {
			rightsMemCache.Lock()
			if !rightsMemCache.refreshing {
				rightsMemCache.refreshing = true
				go func() {
					defer func() {
						rightsMemCache.Lock()
						rightsMemCache.refreshing = false
						rightsMemCache.Unlock()
					}()
					bgCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
					defer cancel()
					loadRightsCacheFromDB(bgCtx, db)
				}()
			}
			rightsMemCache.Unlock()
		}
		return
	}
	rightsMemCache.RUnlock()
	loadRightsCacheFromDB(ctx, db)
}

// Layer 2: Check rights_blacklist by novel_id, original_title, or title in O(1) RAM (0 SQL per book!).
func isRightsBlocked(ctx context.Context, db *sql.DB, novelID int64, origTitle, title string) (bool, string, string) {
	if db == nil {
		return false, "", ""
	}
	ensureRightsCache(ctx, db)
	rightsMemCache.RLock()
	loaded := rightsMemCache.db == db && !rightsMemCache.loadedAt.IsZero()
	if loaded {
		if novelID > 0 {
			if ent, ok := rightsMemCache.byID[novelID]; ok {
				rightsMemCache.RUnlock()
				return true, ent.holder, ent.officialURL
			}
		}
		if o := strings.TrimSpace(origTitle); o != "" {
			if ent, ok := rightsMemCache.byOrig[o]; ok {
				rightsMemCache.RUnlock()
				return true, ent.holder, ent.officialURL
			}
		}
		if t := strings.ToLower(strings.TrimSpace(title)); t != "" {
			if ent, ok := rightsMemCache.byTitle[t]; ok {
				rightsMemCache.RUnlock()
				return true, ent.holder, ent.officialURL
			}
		}
		rightsMemCache.RUnlock()
		return false, "", ""
	}
	rightsMemCache.RUnlock()

	// Fallback single-row query (e.g. sqlmock tests expecting exact point query)
	var holder, officialURL string
	err := db.QueryRowContext(ctx, `
		SELECT COALESCE(rights_holder,''), COALESCE(official_url,'')
		FROM rights_blacklist
		WHERE status IN ('quarantined','blocked')
		  AND (
		    (? > 0 AND novel_id = ?)
		    OR (? != '' AND original_title = ?)
		    OR (? != '' AND title = ?)
		  )
		LIMIT 1`,
		novelID, novelID,
		strings.TrimSpace(origTitle), strings.TrimSpace(origTitle),
		strings.TrimSpace(title), strings.TrimSpace(title),
	).Scan(&holder, &officialURL)
	if err != nil {
		return false, "", ""
	}
	return true, holder, officialURL
}

type takedownInput struct {
	NovelID       int64  `json:"novelId"`
	TargetURL     string `json:"targetUrl"`
	Title         string `json:"title"`
	ClaimantName  string `json:"claimantName"`
	ClaimantEmail string `json:"claimantEmail"`
	Organization  string `json:"organization"`
	OfficialURL   string `json:"officialUrl"`
	ProofNote     string `json:"proofNote"`
}

func handleTakedown(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("CDN-Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if !allowed(r, "takedown", 10, time.Minute) {
		failure(w, http.StatusTooManyRequests, "Bạn gửi yêu cầu quá nhanh, vui lòng thử lại sau ít phút.")
		return
	}
	var in takedownInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&in); err != nil {
		failure(w, http.StatusBadRequest, "Dữ liệu biểu mẫu không hợp lệ.")
		return
	}
	in.ClaimantName = clean(in.ClaimantName, 180)
	in.ClaimantEmail = strings.TrimSpace(in.ClaimantEmail)
	in.Organization = clean(in.Organization, 220)
	in.TargetURL = clean(in.TargetURL, 500)
	in.Title = clean(in.Title, 280)
	in.OfficialURL = clean(in.OfficialURL, 500)
	in.ProofNote = clean(in.ProofNote, 4000)

	if in.ClaimantName == "" || !emailPattern.MatchString(in.ClaimantEmail) {
		failure(w, http.StatusBadRequest, "Vui lòng cung cấp họ tên và email liên hệ hợp lệ.")
		return
	}
	if in.NovelID <= 0 && in.TargetURL == "" && in.Title == "" {
		failure(w, http.StatusBadRequest, "Vui lòng cung cấp ID truyện, liên kết hoặc tên tác phẩm cần gỡ bỏ.")
		return
	}
	if in.ProofNote == "" {
		failure(w, http.StatusBadRequest, "Vui lòng mô tả căn cứ sở hữu bản quyền hoặc lý do yêu cầu gỡ bỏ.")
		return
	}

	// Extract novel ID from targetUrl if omitted (e.g. /truyen/47)
	if in.NovelID <= 0 && in.TargetURL != "" {
		if idx := strings.Index(in.TargetURL, "/truyen/"); idx >= 0 {
			rest := in.TargetURL[idx+len("/truyen/"):]
			for i, c := range rest {
				if c < '0' || c > '9' {
					rest = rest[:i]
					break
				}
			}
			if parsed, perr := strconv.ParseInt(rest, 10, 64); perr == nil && parsed > 0 {
				in.NovelID = parsed
			}
		}
	}

	ts := now()
	var claimID int64
	if db != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		_ = ensureComplianceSchema(ctx, db)

		var origTitle, dbTitle string
		if in.NovelID > 0 {
			_ = db.QueryRowContext(ctx, "SELECT COALESCE(original_title,''), COALESCE(title,'') FROM novels WHERE id=?", in.NovelID).Scan(&origTitle, &dbTitle)
		}
		if in.Title == "" {
			in.Title = dbTitle
		}
		var nidArg any
		if in.NovelID > 0 {
			nidArg = in.NovelID
		}
		res, err := db.ExecContext(ctx, `
			INSERT INTO takedown_requests(novel_id, target_url, claimant_name, claimant_email, organization, proof_note, status, created_at)
			VALUES(?,?,?,?,?,?,'quarantined',?)`,
			nidArg, in.TargetURL, in.ClaimantName, in.ClaimantEmail, in.Organization, in.ProofNote, ts)
		if err != nil {
			failure(w, http.StatusInternalServerError, "Không thể ghi nhận yêu cầu lúc này. Vui lòng gửi trực tiếp tới "+complianceContactEmail())
			return
		}
		claimID, _ = res.LastInsertId()

		holder := in.Organization

		_, _ = db.ExecContext(ctx, `
			INSERT INTO rights_blacklist(novel_id, original_title, title, rights_holder, reason, official_url, status, created_at)
			VALUES(?,?,?,?,'copyright_claim',?,'quarantined',?)`,
			nidArg, origTitle, in.Title, holder, in.OfficialURL, ts)
		addRightsCacheEntry(db, in.NovelID, origTitle, in.Title, holder, in.OfficialURL)
		invalidateCatalogCaches()
	}

	jsonResponse(w, http.StatusOK, object{
		"id":           claimID,
		"status":       "quarantined",
		"novelId":      in.NovelID,
		"contactEmail": complianceContactEmail(),
		"message":      "Đã tiếp nhận yêu cầu bản quyền và tạm ngưng truy cập tác phẩm ngay lập tức (trong vòng < 24 giờ theo quy trình). Mã hồ sơ: #" + strconv.FormatInt(claimID, 10),
	})
}

type cachedDictAsset struct {
	etag    string
	raw     []byte
	gzipped []byte
}

var dictAssetCache sync.Map

func loadCachedDictAsset(filename string) (*cachedDictAsset, error) {
	fullPath := filepath.Join(dictRoot, filename)
	info, err := os.Stat(fullPath)
	if err != nil {
		return nil, err
	}
	etag := fmt.Sprintf(`"%x-%x"`, info.Size(), info.ModTime().Unix())
	if v, ok := dictAssetCache.Load(filename); ok {
		if c := v.(*cachedDictAsset); c.etag == etag {
			return c, nil
		}
	}
	raw, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	gz, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	_, _ = gz.Write(raw)
	_ = gz.Close()

	asset := &cachedDictAsset{
		etag:    etag,
		raw:     raw,
		gzipped: buf.Bytes(),
	}
	dictAssetCache.Store(filename, asset)
	return asset, nil
}

// serveDictAsset serves pre-compressed dict/ files with exact Content-Length for instant client download progress.
func serveDictAsset(w http.ResponseWriter, r *http.Request, filename, contentType string) {
	asset, err := loadCachedDictAsset(filename)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("ETag", asset.etag)
	w.Header().Set("Cache-Control", "public, max-age=86400, stale-while-revalidate=604800")
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Vary", "Accept-Encoding")
	if r.Header.Get("If-None-Match") == asset.etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	useGzip := strings.Contains(r.Header.Get("Accept-Encoding"), "gzip")
	payload := asset.raw
	if useGzip {
		w.Header().Set("Content-Encoding", "gzip")
		payload = asset.gzipped
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(payload)
	}
}

func serveDictOverrides(ctx context.Context, db *sql.DB, storyID int) object {
	if db != nil {
		dictOverridesMu.RLock()
		empty := len(globalOverrides) == 0 && len(storyOverrides) == 0
		dictOverridesMu.RUnlock()
		if empty {
			loadDictOverrides(ctx, db)
		}
	}
	dictOverridesMu.RLock()
	defer dictOverridesMu.RUnlock()

	gCopy := make(map[string]string, len(globalOverrides))
	for k, v := range globalOverrides {
		gCopy[k] = v
	}
	sCopy := make(map[string]string)
	if storyID > 0 {
		for k, v := range storyOverrides[storyID] {
			sCopy[k] = v
		}
	}
	return object{
		"storyId": storyID,
		"global":  gCopy,
		"story":   sCopy,
	}
}

// Layer 7: Personal Data Deletion (Law 91/2025/QH15).
func deleteUserAccount(ctx context.Context, db *sql.DB, uid int) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, q := range []string{
		"DELETE FROM reading_history WHERE user_id=?",
		"DELETE FROM shelf WHERE user_id=?",
		"DELETE FROM sessions WHERE user_id=?",
		"DELETE FROM users WHERE id=?",
	} {
		if _, err := tx.ExecContext(ctx, q, uid); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ===================== Admin Compliance Control Center APIs =====================

func adminComplianceSummary(ctx context.Context, db *sql.DB) (object, error) {
	_ = ensureComplianceSchema(ctx, db)
	loadDynamicSafetyKeywords(ctx, db)

	kwRows, _ := rows(ctx, db, "SELECT id, category, keyword, created_at FROM safety_keywords ORDER BY id DESC LIMIT 500")
	blRows, _ := rows(ctx, db, "SELECT id, COALESCE(novel_id,0) AS novel_id, original_title, title, rights_holder, reason, official_url, status, created_at FROM rights_blacklist ORDER BY id DESC LIMIT 5000")
	tdRows, _ := rows(ctx, db, "SELECT id, COALESCE(novel_id,0) AS novel_id, target_url, claimant_name, claimant_email, organization, proof_note, status, created_at FROM takedown_requests ORDER BY id DESC LIMIT 200")

	return object{
		"keywords":       kwRows,
		"blacklist":      blRows,
		"takedowns":      tdRows,
		"stats":          loadComplianceMetrics(ctx, db),
		"builtinCounts":  object{"sovereignty": len(sovereigntyBlockTerms), "adult": len(explicitAdultBlockTerms), "category": len(blockedCategoryKeywords)},
		"streamAllowed":  allowServerStream(),
	}, nil
}

func adminAddSafetyKeyword(ctx context.Context, db *sql.DB, category, keyword string) (object, error) {
	category = strings.TrimSpace(category)
	keyword = clean(keyword, 150)
	if category != "sovereignty" && category != "adult" && category != "category" {
		return nil, validation("Nhóm từ khóa không hợp lệ (sovereignty / adult / category).")
	}
	if keyword == "" {
		return nil, validation("Vui lòng nhập từ khóa cần chặn.")
	}
	_ = ensureComplianceSchema(ctx, db)
	var err error
	if isSQLite() {
		sqliteWriteMu.Lock()
		_, err = db.ExecContext(ctx,
			"INSERT OR IGNORE INTO safety_keywords(category, keyword, created_at) VALUES(?,?,?)",
			category, keyword, now())
		sqliteWriteMu.Unlock()
	} else {
		_, err = db.ExecContext(ctx,
			"INSERT IGNORE INTO safety_keywords(category, keyword, created_at) VALUES(?,?,?)",
			category, keyword, now())
	}
	if err != nil {
		return nil, err
	}
	loadDynamicSafetyKeywords(ctx, db)
	return object{"ok": true, "message": "Đã thêm từ khóa cấm: " + keyword}, nil
}

func adminDeleteSafetyKeyword(ctx context.Context, db *sql.DB, id int) (object, error) {
	if id <= 0 {
		return nil, validation("ID từ khóa không hợp lệ.")
	}
	var err error
	if isSQLite() {
		sqliteWriteMu.Lock()
		_, err = db.ExecContext(ctx, "DELETE FROM safety_keywords WHERE id=?", id)
		sqliteWriteMu.Unlock()
	} else {
		_, err = db.ExecContext(ctx, "DELETE FROM safety_keywords WHERE id=?", id)
	}
	if err != nil {
		return nil, err
	}
	loadDynamicSafetyKeywords(ctx, db)
	return object{"deleted": id, "message": "Đã xóa từ khóa."}, nil
}

func adminAddRightsBlacklist(ctx context.Context, db *sql.DB, novelID int, origTitle, title, holder, officialURL, reason string) (object, error) {
	origTitle = clean(origTitle, 240)
	title = clean(title, 280)
	holder = clean(holder, 240)
	officialURL = clean(officialURL, 500)
	reason = clean(reason, 240)
	if reason == "" {
		reason = "vn_copyright"
	}
	if novelID <= 0 && origTitle == "" && title == "" {
		return nil, validation("Vui lòng nhập ID truyện, tên gốc hoặc tên tiếng Việt.")
	}
	_ = ensureComplianceSchema(ctx, db)
	var nidArg any
	if novelID > 0 {
		nidArg = novelID
		if origTitle == "" || title == "" {
			var dbOrig, dbTitle string
			_ = db.QueryRowContext(ctx, "SELECT COALESCE(original_title,''), COALESCE(title,'') FROM novels WHERE id=?", novelID).Scan(&dbOrig, &dbTitle)
			if origTitle == "" {
				origTitle = dbOrig
			}
			if title == "" {
				title = dbTitle
			}
		}
	}
	var err error
	if isSQLite() {
		sqliteWriteMu.Lock()
		_, err = db.ExecContext(ctx, `
			INSERT INTO rights_blacklist(novel_id, original_title, title, rights_holder, reason, official_url, status, created_at)
			VALUES(?,?,?,?,?,?,'blocked',?)`,
			nidArg, origTitle, title, holder, reason, officialURL, now())
		sqliteWriteMu.Unlock()
	} else {
		_, err = db.ExecContext(ctx, `
			INSERT INTO rights_blacklist(novel_id, original_title, title, rights_holder, reason, official_url, status, created_at)
			VALUES(?,?,?,?,?,?,'blocked',?)`,
			nidArg, origTitle, title, holder, reason, officialURL, now())
	}
	if err != nil {
		return nil, err
	}
	recordComplianceBlock(ctx, db, "rights", 1)
	recordBlockedItems(ctx, db, []blockedLogItem{{
		Provider:      "blacklist",
		OriginalTitle: origTitle,
		Title:         title,
		Author:        holder,
		Reason:        "rights",
		MatchedRule:   reason,
	}})
	addRightsCacheEntry(db, int64(novelID), origTitle, title, holder, officialURL)
	invalidateCatalogCaches()
	return object{"ok": true, "message": "Đã đưa tác phẩm vào danh sách đen bản quyền."}, nil
}

func adminDeleteRightsBlacklist(ctx context.Context, db *sql.DB, id int) (object, error) {
	if id <= 0 {
		return nil, validation("ID danh sách đen không hợp lệ.")
	}
	var err error
	if isSQLite() {
		sqliteWriteMu.Lock()
		_, err = db.ExecContext(ctx, "DELETE FROM rights_blacklist WHERE id=?", id)
		sqliteWriteMu.Unlock()
	} else {
		_, err = db.ExecContext(ctx, "DELETE FROM rights_blacklist WHERE id=?", id)
	}
	if err != nil {
		return nil, err
	}
	invalidateRightsCache()
	invalidateCatalogCaches()
	return object{"deleted": id, "message": "Đã gỡ khỏi danh sách đen."}, nil
}

// adminRescanAllNovels scans every novel in DB against built-in + dynamic safety keywords and categories,
// automatically adding newly detected violations into rights_blacklist (status='blocked').
func adminRescanAllNovels(ctx context.Context, db *sql.DB) (object, error) {
	_ = ensureComplianceSchema(ctx, db)
	loadDynamicSafetyKeywords(ctx, db)

	rs, err := db.QueryContext(ctx, `
		SELECT n.id, COALESCE(n.original_title,''), COALESCE(n.title,''), COALESCE(n.original_author,''), COALESCE(n.author,''), COALESCE(n.genre,'')
		FROM novels n
		WHERE NOT EXISTS (
			SELECT 1 FROM rights_blacklist rb
			WHERE rb.status IN ('quarantined','blocked')
			  AND (rb.novel_id = n.id OR (rb.original_title != '' AND rb.original_title = n.original_title))
		)`)
	if err != nil {
		return nil, err
	}
	type scanRow struct {
		id         int64
		origTitle  string
		title      string
		origAuthor string
		author     string
		genre      string
	}
	var list []scanRow
	for rs.Next() {
		var r scanRow
		if rs.Scan(&r.id, &r.origTitle, &r.title, &r.origAuthor, &r.author, &r.genre) == nil {
			list = append(list, r)
		}
	}
	rs.Close()

	var newlyBlocked, sovCount, adultCount, catCount int64
	var logBatch []blockedLogItem
	ts := now()
	for _, r := range list {
		reason := ""
		matched := ""
		if blocked, cat := checkContentSafety(r.origTitle + "\n" + r.title + "\n" + r.origAuthor + "\n" + r.author); blocked {
			if cat == "sovereignty" {
				reason = "sovereignty"
				matched = "Bộ lọc Chủ quyền VN"
				sovCount++
			} else {
				reason = "adult"
				matched = "Bộ lọc 18+ / Nhạy cảm"
				adultCount++
			}
		} else if isSectionBlocked("", r.genre, r.origTitle, r.title) || strings.Contains(strings.ToLower(r.genre), "quân sự") || strings.Contains(strings.ToLower(r.genre), "đam mỹ") {
			reason = "category"
			matched = r.genre
			catCount++
		}
		if reason != "" {
			_, _ = db.ExecContext(ctx, `
				INSERT INTO rights_blacklist(novel_id, original_title, title, rights_holder, reason, official_url, status, created_at)
				VALUES(?,?,?,'Bộ lọc An toàn Tự động',?,'','blocked',?)`,
				r.id, r.origTitle, r.title, reason, ts)
			logBatch = append(logBatch, blockedLogItem{
				Provider:      "rescan",
				OriginalTitle: r.origTitle,
				Title:         r.title,
				Author:        r.author,
				Reason:        reason,
				MatchedRule:   matched,
			})
			newlyBlocked++
		}
	}
	if len(logBatch) > 0 {
		recordBlockedItems(ctx, db, logBatch)
	}
	if sovCount > 0 {
		recordComplianceBlock(ctx, db, "sovereignty", sovCount)
	}
	if adultCount > 0 {
		recordComplianceBlock(ctx, db, "adult", adultCount)
	}
	if catCount > 0 {
		recordComplianceBlock(ctx, db, "category", catCount)
	}
	if newlyBlocked > 0 {
		invalidateRightsCache()
		invalidateCatalogCaches()
	}
	return object{
		"scanned":      len(list),
		"newlyBlocked": newlyBlocked,
		"sovereignty":  sovCount,
		"adult":        adultCount,
		"category":     catCount,
		"message":      fmt.Sprintf("Đã quét lại %d truyện trong kho → phát hiện và đưa %d truyện vi phạm vào danh sách đen.", len(list), newlyBlocked),
	}, nil
}

type blockedLogItem struct {
	Provider      string
	OriginalTitle string
	Title         string
	Author        string
	Reason        string // sovereignty | adult | category | rights
	MatchedRule   string
}

// recordBlockedItems logs rejected titles (Zero-Storage: metadata log only, zero story content or read links)
// into blocked_catalog_log so the public /kiem-duyet transparency page displays verifiable proof of active filtering.
func recordBlockedItems(ctx context.Context, db *sql.DB, items []blockedLogItem) {
	if db == nil || len(items) == 0 {
		return
	}
	ts := now()
	if isSQLite() {
		sqliteWriteMu.Lock()
		defer sqliteWriteMu.Unlock()
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return
		}
		stmt, err := tx.PrepareContext(ctx, `
			INSERT OR IGNORE INTO blocked_catalog_log(provider, original_title, title, author, reason, matched_rule, created_at)
			VALUES(?,?,?,?,?,?,?)`)
		if err != nil {
			_ = tx.Rollback()
			return
		}
		for _, it := range items {
			orig := cut(strings.TrimSpace(it.OriginalTitle), 240)
			if orig == "" || it.Reason == "" {
				continue
			}
			_, _ = stmt.ExecContext(ctx,
				cut(it.Provider, 28),
				orig,
				cut(strings.TrimSpace(it.Title), 280),
				cut(strings.TrimSpace(it.Author), 180),
				cut(it.Reason, 28),
				cut(strings.TrimSpace(it.MatchedRule), 150),
				ts,
			)
		}
		_ = stmt.Close()
		_ = tx.Commit()
		return
	}
	for _, it := range items {
		orig := cut(strings.TrimSpace(it.OriginalTitle), 240)
		if orig == "" || it.Reason == "" {
			continue
		}
		_, _ = db.ExecContext(ctx, `
			INSERT IGNORE INTO blocked_catalog_log(provider, original_title, title, author, reason, matched_rule, created_at)
			VALUES(?,?,?,?,?,?,?)`,
			cut(it.Provider, 28),
			orig,
			cut(strings.TrimSpace(it.Title), 280),
			cut(strings.TrimSpace(it.Author), 180),
			cut(it.Reason, 28),
			cut(strings.TrimSpace(it.MatchedRule), 150),
			ts,
		)
	}
}

// listPublicModerationLog serves GET /api/moderation for the public /kiem-duyet transparency page.
func listPublicModerationLog(ctx context.Context, db *sql.DB, reason, query string, page int) (object, error) {
	stats := loadComplianceMetrics(ctx, db)
	if db == nil {
		return object{"stats": stats, "total": 0, "loggedTotal": 0, "blacklistCount": 0, "page": 1, "pages": 1, "items": []any{}}, nil
	}
	if page < 1 {
		page = 1
	}
	const limit = 30
	reason = strings.ToLower(strings.TrimSpace(reason))
	query = clean(query, 120)

	var blacklistCount, loggedTotal int64
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM rights_blacklist WHERE status IN ('quarantined','blocked')").Scan(&blacklistCount)
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM blocked_catalog_log").Scan(&loggedTotal)

	var terms []string
	var args []any
	if reason == "sovereignty" || reason == "adult" || reason == "category" || reason == "rights" {
		terms = append(terms, "reason = ?")
		args = append(args, reason)
	}
	if query != "" {
		terms = append(terms, "(title LIKE ? OR original_title LIKE ? OR author LIKE ?)")
		pat := "%" + query + "%"
		args = append(args, pat, pat, pat)
	}
	clause := where(terms)

	var total int
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM blocked_catalog_log"+clause, args...).Scan(&total)
	p, pages := paginate(total, page, limit)
	items, err := rows(ctx, db, `
		SELECT id, provider, original_title, title, author, reason, matched_rule, created_at
		FROM blocked_catalog_log`+clause+`
		ORDER BY created_at DESC, id DESC
		LIMIT ? OFFSET ?`, append(args, limit, (p-1)*limit)...)
	if err != nil {
		items = []map[string]any{}
	}

	// If filtering specifically for 'rights' and blocked_catalog_log has fewer entries than rights_blacklist, include blacklist rows too
	if reason == "rights" && len(items) == 0 && blacklistCount > 0 {
		rbItems, rerr := rows(ctx, db, `
			SELECT id, 'blacklist' AS provider, original_title, title, rights_holder AS author,
			       'rights' AS reason, reason AS matched_rule, created_at
			FROM rights_blacklist
			WHERE status IN ('quarantined','blocked')
			ORDER BY id DESC LIMIT ? OFFSET ?`, limit, (p-1)*limit)
		if rerr == nil && len(rbItems) > 0 {
			items = rbItems
			total = int(blacklistCount)
			p, pages = paginate(total, page, limit)
		}
	}

	return object{
		"stats":          stats,
		"blacklistCount": blacklistCount,
		"loggedTotal":    loggedTotal,
		"total":          total,
		"page":           p,
		"pages":          pages,
		"items":          items,
	}, nil
}

func adminUpdateTakedownStatus(ctx context.Context, db *sql.DB, id int, status string) (object, error) {
	if id <= 0 {
		return nil, validation("Thiếu mã hồ sơ báo cáo.")
	}
	status = strings.TrimSpace(status)
	switch status {
	case "quarantined", "resolved", "rejected":
	default:
		return nil, validation("Trạng thái không hợp lệ (quarantined / resolved / rejected).")
	}
	_ = ensureComplianceSchema(ctx, db)
	if isSQLite() {
		sqliteWriteMu.Lock()
		_, err := db.ExecContext(ctx, "UPDATE takedown_requests SET status=? WHERE id=?", status, id)
		sqliteWriteMu.Unlock()
		if err != nil {
			return nil, err
		}
	} else {
		if _, err := db.ExecContext(ctx, "UPDATE takedown_requests SET status=? WHERE id=?", status, id); err != nil {
			return nil, err
		}
	}
	return adminComplianceSummary(ctx, db)
}

func adminDeleteTakedown(ctx context.Context, db *sql.DB, id int) (object, error) {
	if id <= 0 {
		return nil, validation("Thiếu mã hồ sơ báo cáo.")
	}
	_ = ensureComplianceSchema(ctx, db)
	if isSQLite() {
		sqliteWriteMu.Lock()
		_, err := db.ExecContext(ctx, "DELETE FROM takedown_requests WHERE id=?", id)
		sqliteWriteMu.Unlock()
		if err != nil {
			return nil, err
		}
	} else {
		if _, err := db.ExecContext(ctx, "DELETE FROM takedown_requests WHERE id=?", id); err != nil {
			return nil, err
		}
	}
	return adminComplianceSummary(ctx, db)
}
