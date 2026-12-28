package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"
)

func testAsInt64(v any) int64 {
	n, _ := strconv.ParseInt(fmt.Sprint(v), 10, 64)
	return n
}

func newTestSQLiteDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := openSQLiteDB(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("openSQLiteDB failed: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
		usingSQLite.Store(false)
		invalidateRightsCache()
		invalidateCatalogCaches()
		dynKeywordsMu.Lock()
		dynSovereignty = nil
		dynAdult = nil
		dynCategory = nil
		dynKeywordsMu.Unlock()
		chapterSafetyHitsMu.Lock()
		chapterSafetyHits = map[int64]map[int]struct{}{}
		chapterSafetyHitsMu.Unlock()
	})
	invalidateRightsCache()
	invalidateCatalogCaches()
	return db
}

func TestSuite_TamQuoc3959676_NotBlocked(t *testing.T) {
	meta := "三国：开局被曹操逼婚\nTam Quốc: Bắt Đầu Bị Tào Tháo Bức Hôn\nĐông Bắc Thương Lang"
	if blocked, reason, rule := checkContentSafetyDetail(meta); blocked {
		t.Fatalf("FALSE POSITIVE on Tam Quoc metadata: reason=%q rule=%q", reason, rule)
	}
	chTitles := []string{
		"第一章穿越三国，我为何晏",
		"第二章霸王枪法证武勇，分析局势有谋略",
		"第三章曹丕戏虐何晏，金乡公主曹颖",
		"第四章曹丕心思毒，双方互约战",
		"第五章司马传递卷轴，演武场上对决",
		"第六章 神鬼八卦显神威，假子曹真断单退",
		"第七章 良辰美月夜，吻别处子时",
		"第八章 大军下许昌，得赐魏王剑",
		"第九章 养由基神箭，关羽险丧命",
		"第十章 凯旋归樊城，扳腕赢曹泰",
		"第十一章 治水有功德，福至离灾祸",
		"第十二章 曹操赏美酒，子建吐真言",
		"第十三章 把酒拜兄弟，深夜躲刺杀",
		"第十四章 神汤解伤寒，阵前退关羽",
		"第十五章 阵前擒关平，深夜转阵地",
		"第十六章 巧计赢人心，山旁坐谈判",
		"第十七章智取千石粮，策划百人队",
		"第十八章半路遇怪人，招兵练体魄",
		"第十九章千里谈合作，练兵等进攻",
		"第二十章 对垒遇偷袭，回城遭活禽",
		"第二十一章 活禽关银屏，退兵回鄴城",
		"第二十二章 宴会哄美人，迎场气曹丕",
		"第二十三章 假意母子情，上街找术士",
		"第二十四章 湖边软语求，府邸猜测多",
		"第二十五章 后门遭堵门，中秋应邀约",
	}
	for _, ct := range chTitles {
		if blocked, reason := checkContentSafety(ct); blocked {
			t.Errorf("FALSE POSITIVE on clean chapter title %q: reason=%q", ct, reason)
		}
	}
}

func TestSuite_SafetyCategoriesAndSovereignty(t *testing.T) {
	if !isSectionBlocked("junshi") {
		t.Error("expected junshi section to be blocked")
	}
	if !isSectionBlocked("danmei") {
		t.Error("expected danmei section to be blocked")
	}
	if !isSectionBlocked("guanchang") {
		t.Error("expected guanchang section to be blocked")
	}
	if isSectionBlocked("tongren", "Đồng nhân") {
		t.Error("expected normal tongren (Đồng nhân) section to be allowed")
	}
	for _, sov := range []string{"九段线", "đường lưỡi bò", "đường chín đoạn", "踏平河内"} {
		if blocked, reason := checkContentSafety(sov); !blocked || reason != "sovereignty" {
			t.Errorf("expected sovereignty block for %q, got blocked=%v reason=%q", sov, blocked, reason)
		}
	}
}

func TestSuite_ComplianceKeywordsAndBlacklistCRUD(t *testing.T) {
	db := newTestSQLiteDB(t)
	ctx := context.Background()

	// 1. Dynamic keyword add -> active -> delete -> inactive
	if _, err := adminAddSafetyKeyword(ctx, db, "adult", "tu_khoa_cam_test_xyz"); err != nil {
		t.Fatalf("adminAddSafetyKeyword failed: %v", err)
	}
	if blocked, reason := checkContentSafety("truyện chứa tu_khoa_cam_test_xyz"); !blocked || reason != "adult_content" {
		t.Fatalf("expected dynamic keyword to block, got blocked=%v reason=%q", blocked, reason)
	}
	summary, err := adminComplianceSummary(ctx, db)
	if err != nil {
		t.Fatalf("adminComplianceSummary failed: %v", err)
	}
	kwList, _ := summary["keywords"].([]object)
	if len(kwList) != 1 {
		t.Fatalf("expected 1 dynamic keyword, got %d", len(kwList))
	}
	kwID := int(testAsInt64(kwList[0]["id"]))
	if _, err := adminDeleteSafetyKeyword(ctx, db, kwID); err != nil {
		t.Fatalf("adminDeleteSafetyKeyword failed: %v", err)
	}
	if blocked, _ := checkContentSafety("truyện chứa tu_khoa_cam_test_xyz"); blocked {
		t.Fatalf("expected deleted dynamic keyword to stop blocking")
	}

	// 2. Blacklist add -> blocked -> unblock -> allowed
	if _, err := adminAddRightsBlacklist(ctx, db, 1001, "测试书", "Sách Test", "NXB Test", "", "vn_copyright"); err != nil {
		t.Fatalf("adminAddRightsBlacklist failed: %v", err)
	}
	if blocked, _, _ := isRightsBlocked(ctx, db, 1001, "测试书", "Sách Test"); !blocked {
		t.Fatalf("expected novel 1001 to be blocked")
	}
	summary, _ = adminComplianceSummary(ctx, db)
	blList, _ := summary["blacklist"].([]object)
	if len(blList) != 1 {
		t.Fatalf("expected 1 blacklist row, got %d", len(blList))
	}
	blID := int(testAsInt64(blList[0]["id"]))
	if _, err := adminDeleteRightsBlacklist(ctx, db, blID); err != nil {
		t.Fatalf("adminDeleteRightsBlacklist failed: %v", err)
	}
	if blocked, _, _ := isRightsBlocked(ctx, db, 1001, "测试书", "Sách Test"); blocked {
		t.Fatalf("expected novel 1001 to be unblocked after deletion")
	}

	// 3. Auto-quarantine idempotency & chapter hit threshold
	recordChapterSafetyHit(ctx, db, 2002, 1, "书A", "Sách A", "adult_content")
	if blocked, _, _ := isRightsBlocked(ctx, db, 2002, "书A", "Sách A"); blocked {
		t.Fatalf("1 adult chapter hit must NOT quarantine novel 2002")
	}
	// Duplicate hit on same chapter 1 must still not quarantine
	recordChapterSafetyHit(ctx, db, 2002, 1, "书A", "Sách A", "adult_content")
	if blocked, _, _ := isRightsBlocked(ctx, db, 2002, "书A", "Sách A"); blocked {
		t.Fatalf("duplicate hit on same chapter 1 must NOT quarantine novel 2002")
	}
	// Hit on distinct chapter 2 MUST quarantine
	recordChapterSafetyHit(ctx, db, 2002, 2, "书A", "Sách A", "adult_content")
	if blocked, _, _ := isRightsBlocked(ctx, db, 2002, "书A", "Sách A"); !blocked {
		t.Fatalf("2 distinct adult chapter hits MUST quarantine novel 2002")
	}
	// Sovereignty hit quarantines immediately on 1st hit
	recordChapterSafetyHit(ctx, db, 3003, 1, "书B", "Sách B", "sovereignty")
	if blocked, _, _ := isRightsBlocked(ctx, db, 3003, "书B", "Sách B"); !blocked {
		t.Fatalf("1 sovereignty hit MUST immediately quarantine novel 3003")
	}
}

func TestSuite_ComplianceSummaryReturnsMoreThan500Rows(t *testing.T) {
	db := newTestSQLiteDB(t)
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 560; i++ {
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO rights_blacklist(novel_id, original_title, title, rights_holder, reason, status, created_at) VALUES(?,?,?,?,?,'blocked',?)",
			10000+i, "orig", "title", "holder", "adult", now()); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	summary, err := adminComplianceSummary(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	blList, _ := summary["blacklist"].([]object)
	if len(blList) != 560 {
		t.Fatalf("expected all 560 blacklist rows (no silent LIMIT 500 truncation), got %d", len(blList))
	}
}

func TestSuite_FeedbackCRUD(t *testing.T) {
	db := newTestSQLiteDB(t)
	ctx := context.Background()

	// Empty message rejected
	badReq := httptest.NewRequest("POST", "/api/feedback", bytes.NewBufferString(`{"topic":"Test","message":"   "}`))
	badReq.RemoteAddr = "127.0.0.1:12345"
	badW := httptest.NewRecorder()
	handleFeedback(badW, badReq, db)
	if badW.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on empty feedback, got %d", badW.Code)
	}

	// Valid feedback saved
	goodReq := httptest.NewRequest("POST", "/api/feedback", bytes.NewBufferString(`{"topic":"Giao diện","name":"Minh","contact":"minh@example.com","message":"Rất tốt, cảm ơn team!"}`))
	goodReq.RemoteAddr = "127.0.0.1:12345"
	goodW := httptest.NewRecorder()
	handleFeedback(goodW, goodReq, db)
	if goodW.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid feedback, got %d: %s", goodW.Code, goodW.Body.String())
	}

	listed, err := adminListFeedback(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	items, _ := listed["items"].([]object)
	if len(items) != 1 {
		t.Fatalf("expected 1 feedback item, got %d", len(items))
	}
	fid := testAsInt64(items[0]["id"])

	updated, err := adminUpdateFeedbackStatus(ctx, db, fid, "done")
	if err != nil {
		t.Fatalf("adminUpdateFeedbackStatus failed: %v", err)
	}
	if updated["items"].([]object)[0]["status"] != "done" {
		t.Fatalf("expected status done")
	}
	if _, err := adminUpdateFeedbackStatus(ctx, db, fid, "invalid"); err == nil {
		t.Fatalf("expected error on invalid feedback status")
	}

	deleted, err := adminDeleteFeedback(ctx, db, fid)
	if err != nil {
		t.Fatalf("adminDeleteFeedback failed: %v", err)
	}
	if len(deleted["items"].([]object)) != 0 {
		t.Fatalf("expected 0 feedback items after delete")
	}
}

func TestSuite_ShelfSaveUnsaveAndNumericJSON(t *testing.T) {
	t.Setenv("ACCOUNTS_ENABLED", "true")
	db := newTestSQLiteDB(t)
	ctx := context.Background()

	// Seed user + session + modern novel
	res, err := db.ExecContext(ctx, "INSERT INTO users(email) VALUES('reader@example.com')")
	if err != nil {
		t.Fatal(err)
	}
	uid, _ := res.LastInsertId()
	tok := "test-token-123456"
	if _, err := db.ExecContext(ctx, "INSERT INTO sessions(token, user_id, expires) VALUES(?,?,?)", digest([]byte(tok)), uid, now()+3600000); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO novels(id, original_title, title, author, genre, status) VALUES(3314393, '剑来', 'Kiếm Tới', 'Phong Hỏa', 'Huyền huyễn', 'Đang ra')"); err != nil {
		t.Fatal(err)
	}

	srv := Server{DB: db}
	callShelf := func(body string) map[string]any {
		req := httptest.NewRequest("POST", "/api/shelf", bytes.NewBufferString(body))
		req.Header.Set("Authorization", "Bearer "+tok)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		srv.account(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("POST /api/shelf %s failed (%d): %s", body, w.Code, w.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatalf("invalid json: %v", err)
		}
		return out
	}

	// Save bookmark
	out1 := callShelf(`{"story":3314393,"saved":true}`)
	items1 := out1["items"].([]any)
	if len(items1) != 1 {
		t.Fatalf("expected 1 shelf item, got %d", len(items1))
	}
	row1 := items1[0].(map[string]any)
	if row1["story"].(float64) != 3314393 || row1["saved"].(float64) != 1 {
		t.Fatalf("expected numeric story=3314393 saved=1, got %#v", row1)
	}

	// Save reading progress (Zero-Storage seq ref)
	out2 := callShelf(`{"story":3314393,"seq":17,"paragraph":1,"seconds":0}`)
	row2 := out2["items"].([]any)[0].(map[string]any)
	if row2["seq"].(float64) != 17 || row2["page"].(string) != "seq:17" {
		t.Fatalf("expected seq=17 page=seq:17, got %#v", row2)
	}

	// Unsave bookmark
	out3 := callShelf(`{"story":3314393,"saved":false}`)
	row3 := out3["items"].([]any)[0].(map[string]any)
	if row3["saved"].(float64) != 0 {
		t.Fatalf("expected saved=0 after unsave, got %#v", row3)
	}
}

func TestSuite_PolicyAndBlockedBookStripsChapters(t *testing.T) {
	db := newTestSQLiteDB(t)
	ctx := context.Background()

	recordComplianceBlock(ctx, db, "adult", 5)
	recordComplianceBlock(ctx, db, "sovereignty", 2)
	pol := getSystemPolicy(ctx, db)
	if pol["zeroStorage"] != true || pol["clientTranslationOnly"] != true || pol["audioEnabled"] != false {
		t.Fatalf("unexpected policy compliance flags: %#v", pol)
	}
	bs := pol["blockedStats"].(object)
	if bs["total"].(int64) != 7 {
		t.Fatalf("expected blockedStats.total=7, got %v", bs["total"])
	}

	// Insert novel + source + chapter, then block it and verify GetNovelDetail strips chapters & sources
	if _, err := db.ExecContext(ctx, "INSERT INTO novels(id, original_title, title, author, genre, status, best_chapter_count) VALUES(99001, '禁书', 'Sách Vi Phạm', 'Tác giả', 'Khác', 'Đang ra', 50)"); err != nil {
		t.Fatal(err)
	}
	if _, err := adminAddRightsBlacklist(ctx, db, 99001, "禁书", "Sách Vi Phạm", "Bộ lọc An toàn Tự động", "", "adult"); err != nil {
		t.Fatal(err)
	}
	detail, err := GetNovelDetail(ctx, db, 99001, 0, false)
	if err != nil {
		t.Fatalf("GetNovelDetail failed: %v", err)
	}
	if detail["rightsBlocked"] != true {
		t.Fatalf("expected rightsBlocked=true")
	}
	if len(detail["chapters"].([]object)) != 0 || len(detail["sources"].([]object)) != 0 {
		t.Fatalf("expected blocked novel to strip chapters and sources")
	}
}

func TestSuite_FeaturedBooksAndLibraryHideBlocked(t *testing.T) {
	db := newTestSQLiteDB(t)
	ctx := context.Background()

	// Seed 1 clean book + 1 blacklisted book + 1 unsafe-title book (not yet in blacklist)
	_, err := db.ExecContext(ctx, `
		INSERT INTO novels(id, original_title, title, author, genre, status, best_chapter_count, source_count, hot_score) VALUES
		(1, '剑来', 'Kiếm Tới', 'Phong Hỏa', 'Huyền huyễn', 'Đang ra', 1200, 5, 99999),
		(2, '正常书', 'Truyện Bị Khóa', 'Tác giả', 'Huyền huyễn', 'Đang ra', 100, 1, 88888),
		(3, '错位关系（校园1v1）h', 'Sai Chỗ Quan Hệ (Sân Trường 1 V1) H', 'Đông Ca', 'Huyền huyễn', 'Đang ra', 50, 1, 77777)
	`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := adminAddRightsBlacklist(ctx, db, 2, "正常书", "Truyện Bị Khóa", "Test", "", "vn_copyright"); err != nil {
		t.Fatal(err)
	}

	featured, err := queryFeaturedBooks(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if len(featured) != 1 || testAsInt64(featured[0]["id"]) != 1 {
		t.Fatalf("expected only clean novel 1 on homepage, got %#v", featured)
	}
}

func TestSuite_CrawlerHygieneAndGenreMapping(t *testing.T) {
	forbidden := map[string]bool{
		"finish": true, "normal": true, "all": true, "favorite": true,
		"danmei": true, "baihe": true, "blerotic": true,
		"herotic": true, "hot": true, "po18": true,
	}
	for _, sh := range czbooksShards {
		if forbidden[sh.Path] {
			t.Errorf("forbidden high-risk/mixed CZBooks shard %q must NOT be crawled", sh.Path)
		}
		if (sh.Path == "lishi" || sh.Path == "lishi/finish") && sh.Section != "junshi" {
			t.Errorf("CZBooks %q must map to junshi (archived+auto-blacklisted), got %q", sh.Path, sh.Section)
		}
	}
	if got := mapQimaoCategory("未知分类XYZ"); got != "qita" {
		t.Errorf("unknown genre must map to 'qita' (Khác), never 'xuanhuan'; got %q", got)
	}
	if got := mapQimaoCategory("耽美"); got != "danmei" {
		t.Errorf("expected '耽美' to map to blocked section 'danmei', got %q", got)
	}
}
