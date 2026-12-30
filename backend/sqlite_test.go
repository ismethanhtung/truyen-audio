package main

import (
	"context"
	"net/url"
	"path/filepath"
	"testing"
)

func TestSQLiteWALAndFTS5Search(t *testing.T) {
	prev := isSQLite()
	defer usingSQLite.Store(prev)

	dbPath := filepath.Join(t.TempDir(), "test_thongtha.db")
	db, err := openSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("openSQLiteDB failed: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	entries := []catalogEntry{
		{
			SourceID: "ptwxz_8717", Provider: "ptwxz", Section: "wuxia",
			OriginalTitle: "剑来", Title: "Kiếm Lai",
			OriginalAuthor: "烽火戏诸侯", Author: "Phong Hỏa Hí Chư Hầu",
			Status: "Đang ra", SourceURL: "https://www.ptwxz.com/bookinfo/8/8717.html",
			ChapterCount: 1200, SourceViews: 950000, SourceLikes: 45000,
		},
		{
			SourceID: "czbooks_1001", Provider: "czbooks", Section: "xuanhuan",
			OriginalTitle: "全职法师", Title: "Toàn Chức Pháp Sư",
			OriginalAuthor: "乱", Author: "Loạn",
			Status: "Hoàn thành", SourceURL: "https://czbooks.net/n/1001",
			ChapterCount: 3100, SourceViews: 1200000, SourceLikes: 88000,
		},
		{
			SourceID: "czbooks_1002", Provider: "czbooks", Section: "wangyou",
			OriginalTitle: "网游之全民领主", Title: "Võng Du Chi Toàn Dân Lãnh Chúa",
			OriginalAuthor: "大汉护花使", Author: "Đại Hán Hộ Hoa Sứ",
			Status: "Đang ra", SourceURL: "https://czbooks.net/n/1002",
			ChapterCount: 850, SourceViews: 500000, SourceLikes: 12000,
		},
	}

	added, updated, err := fastBatchUpsertEntries(ctx, db, entries)
	if err != nil || added != 3 || updated != 3 {
		t.Fatalf("fastBatchUpsertEntries failed: added=%d updated=%d err=%v", added, updated, err)
	}

	// 1. Accentless search "kiem" must match "Kiếm Lai" via FTS5!
	res, err := ListUnifiedLibrary(ctx, db, url.Values{"q": {"kiem"}})
	if err != nil {
		t.Fatalf("ListUnifiedLibrary(kiem) err: %v", err)
	}
	if res["total"] != 1 {
		t.Fatalf("expected 1 match for 'kiem', got %v", res["total"])
	}

	// 2. Mid-title accentless search "phap su" must match "Toàn Chức Pháp Sư" via FTS5!
	res2, err := ListUnifiedLibrary(ctx, db, url.Values{"q": {"phap su"}})
	if err != nil {
		t.Fatalf("ListUnifiedLibrary(phap su) err: %v", err)
	}
	if res2["total"] != 1 {
		t.Fatalf("expected 1 match for 'phap su', got %v", res2["total"])
	}

	// 3. Author search "dai han" (đ -> d) must match "Đại Hán Hộ Hoa Sứ"!
	res3, err := ListUnifiedLibrary(ctx, db, url.Values{"q": {"dai han"}})
	if err != nil {
		t.Fatalf("ListUnifiedLibrary(dai han) err: %v", err)
	}
	if res3["total"] != 1 {
		t.Fatalf("expected 1 match for 'dai han', got %v", res3["total"])
	}

	// 4. Featured books must work cleanly on SQLite
	featured, err := ListFeaturedBooks(ctx, db)
	if err != nil || len(featured) != 3 {
		t.Fatalf("ListFeaturedBooks failed: len=%d err=%v", len(featured), err)
	}

	// 5. Admin stored() & listSources() must work cleanly on SQLite
	adm, err := stored(ctx, db, input{Page: 1, Limit: 50, Query: "lanh chua"})
	if err != nil || adm["total"] != 1 {
		t.Fatalf("stored(lanh chua) failed: total=%v err=%v", adm["total"], err)
	}
	srcs, err := listSources(ctx, db)
	if err != nil || len(srcs) == 0 {
		t.Fatalf("listSources failed: len=%d err=%v", len(srcs), err)
	}

	// 6. Purge all must cleanly empty novels + FTS5
	if _, err := purgeAllNovels(ctx, db, "DELETE"); err != nil {
		t.Fatalf("purgeAllNovels failed: %v", err)
	}
	after, _ := ListUnifiedLibrary(ctx, db, url.Values{"q": {"kiem"}})
	if after["total"] != 0 {
		t.Fatalf("expected 0 after purge, got %v", after["total"])
	}
}

func TestCoverURLStoredAndJunshiAutoBlacklisted(t *testing.T) {
	prev := isSQLite()
	defer usingSQLite.Store(prev)

	dbPath := filepath.Join(t.TempDir(), "test_cover_junshi.db")
	db, err := openSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("openSQLiteDB failed: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	entries := []catalogEntry{
		{
			SourceID: "ptwxz_13527", Provider: "ptwxz", Section: "wuxia",
			OriginalTitle: "叩问仙道", Title: "Khấu Vấn Tiên Đạo",
			OriginalAuthor: "雨打青石", Author: "Vũ Đả Thanh Thạch",
			Status: "Đang ra", SourceURL: "https://www.ptwxz.com/bookinfo/13/13527.html",
			CoverURL: "https://www.piaotia.com/files/article/image/13/13527/13527s.jpg",
			Description: "should be stripped",
			ChapterCount: 2883, WordCount: 10900823,
		},
		{
			SourceID: "ptwxz_99001", Provider: "ptwxz", Section: "junshi",
			OriginalTitle: "大明风华录", Title: "Đại Minh Phong Hoa Lục",
			OriginalAuthor: "史官", Author: "Sử Quan",
			Status: "Hoàn thành", SourceURL: "https://www.ptwxz.com/bookinfo/99/99001.html",
			CoverURL: "https://www.piaotia.com/files/article/image/99/99001/99001s.jpg",
			ChapterCount: 300,
		},
		{
			SourceID: "ptwxz_99002", Provider: "ptwxz", Section: "danmei",
			OriginalTitle: "纯爱测试", Title: "Thuần Ái Test",
			OriginalAuthor: "作者", Author: "Tác Giả",
			Status: "Đang ra", SourceURL: "https://www.ptwxz.com/bookinfo/99/99002.html",
		},
	}

	added, _, err := fastBatchUpsertEntries(ctx, db, entries)
	if err != nil || added != 2 {
		t.Fatalf("expected 2 stored (wuxia + junshi, danmei rejected), got added=%d err=%v", added, err)
	}

	// 1. Cover URL persisted in novels and novel_sources, description remains empty
	var nCover, nDesc, sCover string
	if err := db.QueryRowContext(ctx, "SELECT cover_url, description FROM novels WHERE original_title='叩问仙道'").Scan(&nCover, &nDesc); err != nil {
		t.Fatalf("query wuxia novel: %v", err)
	}
	if nCover != "https://www.piaotia.com/files/article/image/13/13527/13527s.jpg" || nDesc != "" {
		t.Fatalf("unexpected wuxia cover/desc: cover=%q desc=%q", nCover, nDesc)
	}
	if err := db.QueryRowContext(ctx, "SELECT cover_url FROM novel_sources WHERE provider='ptwxz' AND external_id='13527'").Scan(&sCover); err != nil {
		t.Fatalf("query novel_sources cover: %v", err)
	}
	if sCover != nCover {
		t.Fatalf("expected novel_sources.cover_url=%q, got %q", nCover, sCover)
	}

	// 2. Junshi novel is stored in DB AND automatically placed in rights_blacklist (status='blocked')
	var junshiID int64
	if err := db.QueryRowContext(ctx, "SELECT id FROM novels WHERE original_title='大明风华录'").Scan(&junshiID); err != nil || junshiID <= 0 {
		t.Fatalf("expected junshi novel stored in DB, got id=%d err=%v", junshiID, err)
	}
	blocked, _, _ := isRightsBlocked(ctx, db, junshiID, "大明风华录", "Đại Minh Phong Hoa Lục")
	if !blocked {
		t.Fatalf("expected junshi novel to be auto-blacklisted in rights_blacklist")
	}

	// 3. Public library hides junshi and shows only the clean wuxia novel (returning stored external cover_url)
	pub, err := ListUnifiedLibrary(ctx, db, url.Values{})
	if err != nil {
		t.Fatalf("ListUnifiedLibrary err: %v", err)
	}
	if pub["total"] != 1 {
		t.Fatalf("expected public library total=1 (junshi hidden), got %v", pub["total"])
	}
	items := pub["items"].([]map[string]any)
	if len(items) != 1 || items[0]["cover"] != "https://www.piaotia.com/files/article/image/13/13527/13527s.jpg" {
		t.Fatalf("expected 1 public item with external cover_url, got %+v", items)
	}

	// 4. Danmei must NOT be stored at all
	var danmeiCount int
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM novels WHERE original_title='纯爱测试'").Scan(&danmeiCount)
	if danmeiCount != 0 {
		t.Fatalf("expected danmei novel to be rejected completely, got count=%d", danmeiCount)
	}
}

func TestSmartDeltaSyncEarlyStopAndRejectedMemory(t *testing.T) {
	prev := isSQLite()
	defer usingSQLite.Store(prev)

	dbPath := filepath.Join(t.TempDir(), "test_delta_sync.db")
	db, err := openSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("openSQLiteDB failed: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	seed := []catalogEntry{
		{
			SourceID: "czbooks_b1", Provider: "czbooks", Section: "xuanhuan",
			OriginalTitle: "剑来第一部", OriginalAuthor: "烽火", Status: "Đang ra",
			SourceURL: "https://czbooks.net/n/b1", ChapterCount: 50, LatestChapter: "第50章 破境",
		},
		{
			SourceID: "czbooks_b2", Provider: "czbooks", Section: "yanqing",
			OriginalTitle: "星汉灿烂传", OriginalAuthor: "关心", Status: "Hoàn thành",
			SourceURL: "https://czbooks.net/n/b2", ChapterCount: 120, LatestChapter: "第120章 大结局",
		},
		{
			// Blocked by Gate 1 (danmei) -> will NOT enter novel_sources, recorded as accepted=0 in crawl_seen
			SourceID: "czbooks_bad1", Provider: "czbooks", Section: "danmei",
			OriginalTitle: "耽美纯爱作品", OriginalAuthor: "某人", Status: "Đang ra",
			SourceURL: "https://czbooks.net/n/bad1", ChapterCount: 10,
		},
	}
	if _, _, err := fastBatchUpsertEntries(ctx, db, seed); err != nil {
		t.Fatalf("seed upsert failed: %v", err)
	}
	recordDeltaSeen(ctx, db, "czbooks", seed)

	// Case A: Exact same frontier page (including the previously rejected danmei ID)
	// MUST report 0 new and 0 updated so Early-Stop triggers immediately!
	diffUnchanged := checkDeltaPageChanges(ctx, db, "czbooks", seed)
	if diffUnchanged.newCount != 0 || diffUnchanged.updatedCount != 0 || diffUnchanged.unchangedCount != 3 || len(diffUnchanged.toUpsert) != 0 {
		t.Fatalf("expected 0 new & 0 updated on known frontier (including rejected memory), got %+v", diffUnchanged)
	}

	// Case B: b1 gets 5 new chapters & completes, b3 is brand new, b2 is unchanged
	day2Page := []catalogEntry{
		{
			SourceID: "czbooks_b3", Provider: "czbooks", Section: "wuxia",
			OriginalTitle: "青云剑仙录", OriginalAuthor: "新作者", Status: "Đang ra",
			SourceURL: "https://czbooks.net/n/b3", ChapterCount: 12, LatestChapter: "第12章 初入山门",
		},
		{
			SourceID: "czbooks_b1", Provider: "czbooks", Section: "xuanhuan",
			OriginalTitle: "剑来第一部", OriginalAuthor: "烽火", Status: "Hoàn thành",
			SourceURL: "https://czbooks.net/n/b1", ChapterCount: 55, LatestChapter: "第55章 飞升（完结）",
		},
		seed[1], // b2 unchanged
	}
	diffDay2 := checkDeltaPageChanges(ctx, db, "czbooks", day2Page)
	if diffDay2.newCount != 1 || diffDay2.updatedCount != 1 || diffDay2.unchangedCount != 1 || len(diffDay2.toUpsert) != 2 {
		t.Fatalf("unexpected day2 delta diff: %+v", diffDay2)
	}
	if _, _, err := fastBatchUpsertEntries(ctx, db, diffDay2.toUpsert); err != nil {
		t.Fatalf("day2 upsert failed: %v", err)
	}
	recordDeltaSeen(ctx, db, "czbooks", diffDay2.toUpsert)

	var b1Ch int
	var b1St string
	if err := db.QueryRowContext(ctx, `
		SELECT ns.chapter_count, n.status
		FROM novel_sources ns JOIN novels n ON n.id = ns.novel_id
		WHERE ns.provider='czbooks' AND ns.external_id='b1'`).Scan(&b1Ch, &b1St); err != nil {
		t.Fatalf("query updated b1: %v", err)
	}
	if b1Ch != 55 || b1St != "Hoàn thành" {
		t.Fatalf("expected b1 upgraded to 55 chapters & Hoàn thành, got ch=%d status=%q", b1Ch, b1St)
	}
}

func TestListUnifiedLibrary_StatusAndChapterRange(t *testing.T) {
	prev := isSQLite()
	defer usingSQLite.Store(prev)

	dir := t.TempDir()
	dbPath := filepath.Join(dir, "library_filter.db")

	db, err := openSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("openSQLiteDB failed: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	seed := []catalogEntry{
		{
			SourceID: "p_a", Provider: "ptwxz", Section: "xuanhuan",
			OriginalTitle: "短篇完结一", OriginalAuthor: "作者甲", Status: "Hoàn thành",
			SourceURL: "https://example.com/a", ChapterCount: 80,
		},
		{
			SourceID: "p_b", Provider: "ptwxz", Section: "xuanhuan",
			OriginalTitle: "长篇完结二", OriginalAuthor: "作者乙", Status: "Hoàn thành",
			SourceURL: "https://example.com/b", ChapterCount: 650,
		},
		{
			SourceID: "p_c", Provider: "ptwxz", Section: "dushi",
			OriginalTitle: "连载中三", OriginalAuthor: "作者丙", Status: "Đang ra",
			SourceURL: "https://example.com/c", ChapterCount: 300,
		},
	}
	if _, _, err := fastBatchUpsertEntries(ctx, db, seed); err != nil {
		t.Fatalf("seed upsert failed: %v", err)
	}

	// 1. status=completed returns only the 2 completed novels
	resCompleted, err := ListUnifiedLibrary(ctx, db, url.Values{"status": {"completed"}})
	if err != nil {
		t.Fatalf("ListUnifiedLibrary(completed): %v", err)
	}
	if resCompleted["total"] != 2 {
		t.Fatalf("expected 2 completed novels, got %v", resCompleted["total"])
	}

	// 2. status=ongoing returns only the 1 ongoing novel
	resOngoing, err := ListUnifiedLibrary(ctx, db, url.Values{"status": {"ongoing"}})
	if err != nil {
		t.Fatalf("ListUnifiedLibrary(ongoing): %v", err)
	}
	if resOngoing["total"] != 1 {
		t.Fatalf("expected 1 ongoing novel, got %v", resOngoing["total"])
	}

	// 3. minChapters=100&maxChapters=500 returns only the 300-chapter novel
	resRange, err := ListUnifiedLibrary(ctx, db, url.Values{"minChapters": {"100"}, "maxChapters": {"500"}})
	if err != nil {
		t.Fatalf("ListUnifiedLibrary(range): %v", err)
	}
	if resRange["total"] != 1 {
		t.Fatalf("expected 1 novel in 100..500 chapters, got %v", resRange["total"])
	}

	// 4. status=completed&minChapters=500 returns only the 650-chapter completed novel
	resCombo, err := ListUnifiedLibrary(ctx, db, url.Values{"status": {"Hoàn thành"}, "minChapters": {"500"}})
	if err != nil {
		t.Fatalf("ListUnifiedLibrary(combo): %v", err)
	}
	if resCombo["total"] != 1 {
		t.Fatalf("expected 1 completed novel with >=500 chapters, got %v", resCombo["total"])
	}
}
