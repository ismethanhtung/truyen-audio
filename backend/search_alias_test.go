package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"path/filepath"
	"testing"
)

func TestMultiReadingHanVietAndVietPhraseSearch(t *testing.T) {
	prev := isSQLite()
	defer usingSQLite.Store(prev)

	// Point dictRoot to repo ../dict when running inside backend/
	origDictRoot := dictRoot
	dictRoot = "../dict"
	defer func() { dictRoot = origDictRoot }()

	if d, err := dictionary(); err != nil || d == nil || len(d.hanviet) == 0 {
		t.Fatalf("expected real dictionary ../dict loaded, got err=%v", err)
	}

	dbPath := filepath.Join(t.TempDir(), "search_alias.db")
	db, err := openSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("openSQLiteDB: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	entries := []catalogEntry{
		{
			// Distractor with 10x higher fake views containing both "kiem" and "lai"
			SourceID: "qimao_9991", Provider: "qimao", Section: "xuanhuan",
			OriginalTitle: "万剑归来", Title: capitalize(convert("万剑归来")),
			OriginalAuthor: "某人", Author: convertAuthor("某人", 0),
			Status: "Đang ra", SourceURL: "https://www.qimao.com/shuku/9991/",
			ChapterCount: 500, SourceViews: 9_000_000,
		},
		{
			// 1-source homograph distractor "剑却" -> VietPhrase "Kiếm Lại" (title_norm = "kiem lai"!)
			SourceID: "qimao_9992", Provider: "qimao", Section: "wuxia",
			OriginalTitle: "剑却", Title: "Kiếm Lại",
			OriginalAuthor: "慕花君", Author: "Mộ Hoa Quân",
			Status: "Đang ra", SourceURL: "https://www.qimao.com/shuku/9992/",
			ChapterCount: 200, SourceViews: 800_000,
		},
		{
			// Real 剑来 across multiple sources -> convert("剑来") produces "Kiếm Tới"!
			SourceID: "ptwxz_8717", Provider: "ptwxz", Section: "wuxia",
			OriginalTitle: "剑来", Title: capitalize(convert("剑来")),
			OriginalAuthor: "烽火戏诸侯", Author: convertAuthor("烽火戏诸侯", 0),
			Status: "Đang ra", SourceURL: "https://www.ptwxz.com/bookinfo/8/8717.html",
			ChapterCount: 1200, SourceViews: 500_000,
		},
		{
			SourceID: "uukanshu_8717", Provider: "uukanshu", Section: "wuxia",
			OriginalTitle: "剑来", Title: capitalize(convert("剑来")),
			OriginalAuthor: "烽火戏诸侯", Author: convertAuthor("烽火戏诸侯", 0),
			Status: "Đang ra", SourceURL: "https://www.uukanshu.cc/book/8717/",
			ChapterCount: 1205, SourceViews: 500_000,
		},
		{
			SourceID: "quanben_8717", Provider: "quanben", Section: "wuxia",
			OriginalTitle: "剑来", Title: capitalize(convert("剑来")),
			OriginalAuthor: "烽火戏诸侯", Author: convertAuthor("烽火戏诸侯", 0),
			Status: "Đang ra", SourceURL: "https://www.quanben.io/n/jianlai/",
			ChapterCount: 1205, SourceViews: 500_000,
		},
		{
			// 1-source book whose author happens to be named "凡人修仙" ("Phàm Nhân Tu Tiên")
			SourceID: "ihuaben_555", Provider: "ihuaben", Section: "xuanhuan",
			OriginalTitle: "森林求生砍树", Title: "Rừng Rậm Cầu Sinh Đốn Củi",
			OriginalAuthor: "凡人修仙", Author: "Phàm Nhân Tu Tiên",
			Status: "Đang ra", SourceURL: "https://www.ihuaben.com/book/555.html",
			ChapterCount: 438, SourceViews: 900_000,
		},
		{
			// 赤心巡天 -> convert("赤心巡天") produces "Lòng Son Tuần Tra"!
			SourceID: "ptwxz_1122", Provider: "ptwxz", Section: "wuxia",
			OriginalTitle: "赤心巡天", Title: capitalize(convert("赤心巡天")),
			OriginalAuthor: "情何以甚", Author: convertAuthor("情何以甚", 0),
			Status: "Đang ra", SourceURL: "https://www.ptwxz.com/bookinfo/1/1122.html",
			ChapterCount: 1450, SourceViews: 600_000,
		},
		{
			// 凡人修仙传 -> convert("凡人修仙传") produces "Người Bình Thường Tu Tiên Truyền"!
			SourceID: "ptwxz_1001", Provider: "ptwxz", Section: "wuxia",
			OriginalTitle: "凡人修仙传", Title: capitalize(convert("凡人修仙传")),
			OriginalAuthor: "忘语", Author: convertAuthor("忘语", 0),
			Status: "Hoàn thành", SourceURL: "https://www.ptwxz.com/bookinfo/1/1001.html",
			ChapterCount: 2446, SourceViews: 1_200_000,
		},
		{
			// 遮天 fanfic distractor with higher fake views
			SourceID: "ihuaben_777", Provider: "ihuaben", Section: "tongren",
			OriginalTitle: "遮天之万古独尊", Title: capitalize(convert("遮天之万古独尊")),
			OriginalAuthor: "同人客", Author: "Đồng Nhân Khách",
			Status: "Đang ra", SourceURL: "https://www.ihuaben.com/book/777.html",
			ChapterCount: 300, SourceViews: 5_000_000,
		},
		{
			// Real 遮天
			SourceID: "ptwxz_2002", Provider: "ptwxz", Section: "xuanhuan",
			OriginalTitle: "遮天", Title: capitalize(convert("遮天")),
			OriginalAuthor: "辰东", Author: convertAuthor("辰东", 0),
			Status: "Hoàn thành", SourceURL: "https://www.ptwxz.com/bookinfo/2/2002.html",
			ChapterCount: 1822, SourceViews: 800_000,
		},
		{
			// 诡秘之主 by 爱潜水的乌贼
			SourceID: "ptwxz_3003", Provider: "ptwxz", Section: "xuanhuan",
			OriginalTitle: "诡秘之主", Title: capitalize(convert("诡秘之主")),
			OriginalAuthor: "爱潜水的乌贼", Author: convertAuthor("爱潜水的乌贼", 0),
			Status: "Hoàn thành", SourceURL: "https://www.ptwxz.com/bookinfo/3/3003.html",
			ChapterCount: 1430, SourceViews: 1_500_000,
		},
		{
			// 牧神记
			SourceID: "ptwxz_4004", Provider: "ptwxz", Section: "xuanhuan",
			OriginalTitle: "牧神记", Title: capitalize(convert("牧神记")),
			OriginalAuthor: "宅猪", Author: convertAuthor("宅猪", 0),
			Status: "Hoàn thành", SourceURL: "https://www.ptwxz.com/bookinfo/4/4004.html",
			ChapterCount: 1844, SourceViews: 900_000,
		},
	}

	if _, _, err := fastBatchUpsertEntries(ctx, db, entries); err != nil {
		t.Fatalf("fastBatchUpsertEntries: %v", err)
	}

	cases := []struct {
		query        string
		wantTopOrig  string
		wantHvSubstr string
	}{
		// SangTacViet classic case 1: stored as "Kiếm Tới", searched as "kiếm lai" / "kiem lai" / Traditional "劍來"
		{query: "kiếm lai", wantTopOrig: "剑来", wantHvSubstr: "Kiếm Lai"},
		{query: "kiem lai", wantTopOrig: "剑来"},
		{query: "kiếm tới", wantTopOrig: "剑来"},
		{query: "劍來", wantTopOrig: "剑来"},
		{query: "khói lửa đùa giỡn chư hầu", wantTopOrig: "剑来"},
		{query: "gió lửa trò vui chư hầu", wantTopOrig: "剑来"},
		{query: "phong hỏa hí chư hầu", wantTopOrig: "剑来"},

		// SangTacViet classic case 2: stored as "Lòng Son Tuần Tra", searched as "xích tâm tuần thiên"
		{query: "xích tâm tuần thiên", wantTopOrig: "赤心巡天", wantHvSubstr: "Xích Tâm Tuần Thiên"},
		{query: "xich tam tuan thien", wantTopOrig: "赤心巡天"},
		{query: "lòng son tuần tra", wantTopOrig: "赤心巡天"},
		{query: "lòng son tuần thiên", wantTopOrig: "赤心巡天"},

		// Famous multi-meaning case 3: stored as "Người Bình Thường Tu Tiên Truyền", searched as "phàm nhân tu tiên"
		{query: "phàm nhân tu tiên", wantTopOrig: "凡人修仙传"},
		{query: "pham nhan tu tien truyen", wantTopOrig: "凡人修仙传"},

		// Famous multi-meaning + exact ranking case 4: "già thiên" & "che trời" both rank 遮天 #1 ahead of fanfic!
		{query: "già thiên", wantTopOrig: "遮天"},
		{query: "che trời", wantTopOrig: "遮天"},

		// Vietnamese y <-> i spelling variants + author pen-name readings
		{query: "quỉ bí chi chủ", wantTopOrig: "诡秘之主"},
		{query: "ái tiềm thủy đích ô tặc", wantTopOrig: "诡秘之主"},
		{query: "con mực", wantTopOrig: "诡秘之主"},
		{query: "mục thần kí", wantTopOrig: "牧神记"},
	}

	for _, tc := range cases {
		res, err := ListUnifiedLibrary(ctx, db, url.Values{"q": {tc.query}})
		if err != nil {
			t.Fatalf("query %q failed: %v", tc.query, err)
		}
		items, _ := res["items"].([]map[string]any)
		if len(items) == 0 {
			t.Fatalf("query %q returned 0 items, expected top=%s", tc.query, tc.wantTopOrig)
		}
		gotTop := fmt.Sprint(items[0]["originalTitle"])
		if gotTop != tc.wantTopOrig {
			t.Fatalf("query %q ranked %q (#1 title=%v) instead of %q", tc.query, gotTop, items[0]["title"], tc.wantTopOrig)
		}
		if tc.wantHvSubstr != "" {
			gotHV := fmt.Sprint(items[0]["hanvietTitle"])
			if gotHV != tc.wantHvSubstr {
				t.Fatalf("query %q expected hanvietTitle=%q, got %q", tc.query, tc.wantHvSubstr, gotHV)
			}
		}
	}
}

func TestLegacy4ColFTSUpgradeAndSynonymRescue(t *testing.T) {
	prev := isSQLite()
	defer usingSQLite.Store(prev)
	origDictRoot := dictRoot
	dictRoot = "../dict"
	defer func() { dictRoot = origDictRoot }()

	dbPath := filepath.Join(t.TempDir(), "legacy_4col.db")
	rawDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	// Simulate pre-upgrade 4-column novels + novels_fts DB on EC2
	legacyDDL := []string{
		`CREATE TABLE novels (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			original_title TEXT NOT NULL UNIQUE,
			original_author TEXT NOT NULL DEFAULT '',
			title TEXT NOT NULL,
			author TEXT NOT NULL DEFAULT '',
			title_norm TEXT NOT NULL DEFAULT '',
			author_norm TEXT NOT NULL DEFAULT '',
			genre TEXT NOT NULL DEFAULT 'Tiên hiệp',
			status TEXT NOT NULL DEFAULT 'Đang ra',
			original_description TEXT NOT NULL DEFAULT '',
			description TEXT NOT NULL DEFAULT '',
			cover_url TEXT NOT NULL DEFAULT '',
			cover_source TEXT NOT NULL DEFAULT '',
			best_chapter_count INTEGER NOT NULL DEFAULT 1000,
			word_count INTEGER NOT NULL DEFAULT 0,
			source_views INTEGER NOT NULL DEFAULT 1000,
			source_likes INTEGER NOT NULL DEFAULT 0,
			source_popularity INTEGER NOT NULL DEFAULT 0,
			rating REAL NOT NULL DEFAULT 0.0,
			hot_score INTEGER NOT NULL DEFAULT 5000,
			source_count INTEGER NOT NULL DEFAULT 3,
			read_count INTEGER NOT NULL DEFAULT 0,
			audio_count INTEGER NOT NULL DEFAULT 0,
			legacy_story_id INTEGER NULL UNIQUE,
			created_at INTEGER NOT NULL DEFAULT 1,
			updated_at INTEGER NOT NULL DEFAULT 1
		)`,
		`CREATE VIRTUAL TABLE novels_fts USING fts5(
			title_norm, author_norm, original_title, original_author,
			content='novels', content_rowid='id',
			tokenize='unicode61 remove_diacritics 2'
		)`,
		`INSERT INTO novels(original_title, original_author, title, author, title_norm, author_norm) VALUES
			('剑来', '烽火戏诸侯', 'Kiếm Tới', 'Phong Hỏa Hí Chư Hầu', 'kiem toi', 'phong hoa hi chu hau'),
			('赤心巡天', '情何以甚', 'Lòng Son Tuần Tra', 'Tình Hà Dĩ Thậm', 'long son tuan tra', 'tinh ha di tham')`,
		`INSERT INTO novels_fts(novels_fts) VALUES('rebuild')`,
	}
	for _, s := range legacyDDL {
		if _, err := rawDB.Exec(s); err != nil {
			rawDB.Close()
			t.Fatalf("legacy DDL failed: %v", err)
		}
	}
	rawDB.Close()

	// Reopen through openSQLiteDB -> must auto-add hanviet_norm & search_extra, backfill, and rebuild 6-col FTS5!
	db, err := openSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("openSQLiteDB on legacy DB failed: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	for _, tc := range []struct{ q, want string }{
		{"kiếm lai", "剑来"},
		{"xích tâm tuần thiên", "赤心巡天"},
	} {
		res, err := ListUnifiedLibrary(ctx, db, url.Values{"q": {tc.q}})
		if err != nil {
			t.Fatalf("search %q after upgrade failed: %v", tc.q, err)
		}
		items, _ := res["items"].([]map[string]any)
		if len(items) != 1 || fmt.Sprint(items[0]["originalTitle"]) != tc.want {
			t.Fatalf("search %q after upgrade got %v, want %s", tc.q, items, tc.want)
		}
	}
}

func TestZeroSleepSearchHotTokensAndTopKHeap(t *testing.T) {
	// 1. Delta-varint round-trip & sorted intersection correctness
	rawA := []uint32{1, 2, 5, 130, 131, 4099, 99999, 1280001}
	encA := encodeVarintIDs(rawA)
	decA := decodeVarintIDs(encA, len(rawA))
	if len(decA) != len(rawA) {
		t.Fatalf("varint length mismatch: got %d want %d", len(decA), len(rawA))
	}
	for i := range rawA {
		if decA[i] != rawA[i] {
			t.Fatalf("varint mismatch at %d: got %d want %d", i, decA[i], rawA[i])
		}
	}
	inter := intersectSortedUint32(rawA, []uint32{2, 130, 500, 4099, 1280001, 2000000})
	wantInter := []uint32{2, 130, 4099, 1280001}
	if len(inter) != len(wantInter) {
		t.Fatalf("intersection mismatch: got %v want %v", inter, wantInter)
	}
	for i := range wantInter {
		if inter[i] != wantInter[i] {
			t.Fatalf("intersection[%d]: got %d want %d", i, inter[i], wantInter[i])
		}
	}

	// 2. End-to-end Top-K heap + hotTokenCache multi-token RAM intersection across 620 novels
	db, err := openSQLiteDB(":memory:")
	if err != nil {
		t.Fatalf("openSQLiteDB: %v", err)
	}
	defer db.Close()
	globalSearchMeta.invalidate()
	invalidateFTSSearchCache()
	invalidateRightsCache()

	ctx := context.Background()
	for i := 1; i <= 620; i++ {
		title := fmt.Sprintf("Thiên Địa Kiếm Quyết %d", i)
		orig := fmt.Sprintf("天地剑诀%d", i)
		if i%3 == 0 {
			title = fmt.Sprintf("Thiên Tôn Đạo %d", i)
			orig = fmt.Sprintf("天尊道%d", i)
		}
		_, err := db.ExecContext(ctx, `
			INSERT INTO novels(original_title, original_author, title, author, title_norm, hanviet_norm, author_norm, search_extra, genre, status, best_chapter_count, quality_score, source_count, created_at, updated_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			orig, "作者", title, "Tác Giả", normalizeVI(title), normalizeVI(title), "tac gia", "", "Huyền huyễn", "Đang ra",
			i*2, int64(i*100), 2, 1000, 1000)
		if err != nil {
			t.Fatalf("insert novel %d: %v", i, err)
		}
	}

	// Single-token search triggers hotTokenCache + Top-K min-heap (620 > 72*2)
	res1, err := ListUnifiedLibrary(ctx, db, url.Values{"q": {"thiên"}, "sort": {"chapters"}, "limit": {"18"}, "page": {"1"}})
	if err != nil {
		t.Fatalf("search thiên failed: %v", err)
	}
	if toInt64Any(res1["total"]) != 620 {
		t.Fatalf("expected 620 total for thiên, got %v", res1["total"])
	}
	items1, _ := res1["items"].([]map[string]any)
	if len(items1) != 18 || toInt64Any(items1[0]["total"]) != 1240 || toInt64Any(items1[1]["total"]) != 1238 {
		t.Fatalf("Top-K heap order mismatch on page 1: first=%v second=%v", items1[0], items1[1])
	}

	// Warm second token "địa" then verify multi-token RAM intersection "thiên địa"
	resDia, err := ListUnifiedLibrary(ctx, db, url.Values{"q": {"địa"}, "sort": {"chapters"}, "limit": {"18"}, "page": {"1"}})
	if err != nil {
		t.Fatalf("search địa failed: %v", err)
	}
	wantDia := int64(620 - 620/3) // 414 novels
	if toInt64Any(resDia["total"]) != wantDia {
		t.Fatalf("expected %d total for địa, got %v", wantDia, resDia["total"])
	}
	resBoth, err := ListUnifiedLibrary(ctx, db, url.Values{"q": {"thiên địa"}, "sort": {"chapters"}, "limit": {"18"}, "page": {"1"}})
	if err != nil {
		t.Fatalf("search thiên địa failed: %v", err)
	}
	if toInt64Any(resBoth["total"]) != wantDia {
		t.Fatalf("expected %d total for RAM-intersected thiên địa, got %v", wantDia, resBoth["total"])
	}

	// Verify incremental addRightsCacheEntry blocks a novel immediately without wiping cache
	topID := toInt64Any(items1[0]["id"])
	addRightsCacheEntry(db, topID, "天地剑诀620", "Thiên Địa Kiếm Quyết 620", "Test Holder", "")
	resAfter, err := ListUnifiedLibrary(ctx, db, url.Values{"q": {"thiên"}, "sort": {"chapters"}, "limit": {"18"}, "page": {"1"}})
	if err != nil {
		t.Fatalf("search after block failed: %v", err)
	}
	if toInt64Any(resAfter["total"]) != 619 {
		t.Fatalf("expected 619 total after incremental block, got %v", resAfter["total"])
	}
}
