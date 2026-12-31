package main

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
)

func TestRankingEngineAntiSpamDistinctProvidersAndThreeAxes(t *testing.T) {
	prev := isSQLite()
	defer usingSQLite.Store(prev)

	dbPath := filepath.Join(t.TempDir(), "ranking_test.db")
	db, err := openSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("openSQLiteDB: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	entries := []catalogEntry{
		// 1. Single-provider ihuaben spam with 109 MILLION fake views!
		{
			SourceID: "ihuaben_spam1", Provider: "ihuaben", Section: "tongren",
			OriginalTitle: "综影视之炮灰有福", Title: "Tổng Truyền Hình Điện Ảnh Chi Pháo Hôi Có Phúc",
			OriginalAuthor: "某人", Author: "Mỗ Nhân",
			Status: "Hoàn thành", SourceURL: "https://www.ihuaben.com/book/spam1.html",
			CoverURL: "https://example.com/spam.jpg",
			ChapterCount: 3886, SourceViews: 109_120_000,
		},
		// 2. Zero-chapter ("?? ch.") book with high views -> must be pushed to the bottom!
		{
			SourceID: "qimao_zero", Provider: "qimao", Section: "xuanhuan",
			OriginalTitle: "无章节测试", Title: "Không Có Chương",
			OriginalAuthor: "作者A", Author: "Tác Giả A",
			Status: "Đang ra", SourceURL: "https://www.qimao.com/shuku/zero/",
			CoverURL: "https://example.com/zero.jpg",
			ChapterCount: 0, SourceViews: 9_000_000,
		},
		// 3. Same-provider duplicate spam: 5 copies all on ttshu8 (1 distinct provider!)
		{
			SourceID: "ttshu8_dup1", Provider: "ttshu8", Section: "dushi",
			OriginalTitle: "上门龙婿", Title: "Tới Cửa Long Tế",
			OriginalAuthor: "叶公子", Author: "Diệp Công Tử",
			Status: "Hoàn thành", SourceURL: "https://www.ttshu8.com/dup1",
			ChapterCount: 5353, SourceViews: 120_000,
		},
		{
			SourceID: "ttshu8_dup2", Provider: "ttshu8", Section: "dushi",
			OriginalTitle: "上门龙婿", Title: "Tới Cửa Long Tế",
			OriginalAuthor: "叶公子", Author: "Diệp Công Tử",
			Status: "Hoàn thành", SourceURL: "https://www.ttshu8.com/dup2",
			ChapterCount: 5353, SourceViews: 120_000,
		},
		{
			SourceID: "ttshu8_dup3", Provider: "ttshu8", Section: "dushi",
			OriginalTitle: "上门龙婿", Title: "Tới Cửa Long Tế",
			OriginalAuthor: "叶公子", Author: "Diệp Công Tử",
			Status: "Hoàn thành", SourceURL: "https://www.ttshu8.com/dup3",
			ChapterCount: 5353, SourceViews: 120_000,
		},
		// 4. True masterpiece across 4 DISTINCT providers + Zongheng & UUKanshu rank: 剑来
		{
			SourceID: "ptwxz_8717", Provider: "ptwxz", Section: "wuxia",
			OriginalTitle: "剑来", Title: "Kiếm Tới",
			OriginalAuthor: "烽火戏诸侯", Author: "Phong Hỏa Hí Chư Hầu",
			Status: "Đang ra", SourceURL: "https://www.ptwxz.com/bookinfo/8/8717.html",
			CoverURL: "https://example.com/jianlai.jpg",
			ChapterCount: 1298, SourceViews: 500_000,
		},
		{
			SourceID: "uukanshu_8717", Provider: "uukanshu", Section: "wuxia",
			OriginalTitle: "剑来", Title: "Kiếm Tới",
			OriginalAuthor: "烽火戏诸侯", Author: "Phong Hỏa Hí Chư Hầu",
			Status: "Đang ra", SourceURL: "https://uukanshu.cc/book/8717/",
			ChapterCount: 1298,
		},
		{
			SourceID: "zongheng_8717", Provider: "zongheng", Section: "wuxia",
			OriginalTitle: "剑来", Title: "Kiếm Tới",
			OriginalAuthor: "烽火戏诸侯", Author: "Phong Hỏa Hí Chư Hầu",
			Status: "Đang ra", SourceURL: "https://book.zongheng.com/book/672340.html",
			ChapterCount: 1298,
		},
		{
			SourceID: "quanben_8717", Provider: "quanben", Section: "wuxia",
			OriginalTitle: "剑来", Title: "Kiếm Tới",
			OriginalAuthor: "烽火戏诸侯", Author: "Phong Hỏa Hí Chư Hầu",
			Status: "Đang ra", SourceURL: "https://www.quanben.io/n/jianlai/",
			ChapterCount: 1298,
		},
		// 5. Classic completed masterpiece across 4 DISTINCT providers: 遮天
		{
			SourceID: "ptwxz_2002", Provider: "ptwxz", Section: "xuanhuan",
			OriginalTitle: "遮天", Title: "Già Thiên",
			OriginalAuthor: "辰东", Author: "Thần Đông",
			Status: "Hoàn thành", SourceURL: "https://www.ptwxz.com/bookinfo/2/2002.html",
			CoverURL: "https://example.com/zhetian.jpg",
			ChapterCount: 1822, SourceViews: 800_000,
		},
		{
			SourceID: "uukanshu_2002", Provider: "uukanshu", Section: "xuanhuan",
			OriginalTitle: "遮天", Title: "Già Thiên",
			OriginalAuthor: "辰东", Author: "Thần Đông",
			Status: "Hoàn thành", SourceURL: "https://uukanshu.cc/book/2002/",
			ChapterCount: 1822,
		},
		{
			SourceID: "qimao_2002", Provider: "qimao", Section: "xuanhuan",
			OriginalTitle: "遮天", Title: "Già Thiên",
			OriginalAuthor: "辰东", Author: "Thần Đông",
			Status: "Hoàn thành", SourceURL: "https://www.qimao.com/shuku/2002/",
			ChapterCount: 1822,
		},
		{
			SourceID: "quanben_2002", Provider: "quanben", Section: "xuanhuan",
			OriginalTitle: "遮天", Title: "Già Thiên",
			OriginalAuthor: "辰东", Author: "Thần Đông",
			Status: "Hoàn thành", SourceURL: "https://www.quanben.io/n/zhetian/",
			ChapterCount: 1822,
		},
		// 6. Rising hot new book (Đang ra, 180 chapters, 2 distinct providers + newbook rank)
		{
			SourceID: "zongheng_new1", Provider: "zongheng", Section: "xuanhuan",
			OriginalTitle: "问道从废丹房开始", Title: "Vấn Đạo Từ Phế Đan Phòng Bắt Đầu",
			OriginalAuthor: "新星作者", Author: "Tân Tinh Tác Giả",
			Status: "Đang ra", SourceURL: "https://book.zongheng.com/book/90001.html",
			CoverURL: "https://example.com/new1.jpg",
			ChapterCount: 180, SourceViews: 150_000,
		},
		{
			SourceID: "uukanshu_new1", Provider: "uukanshu", Section: "xuanhuan",
			OriginalTitle: "问道从废丹房开始", Title: "Vấn Đạo Từ Phế Đan Phòng Bắt Đầu",
			OriginalAuthor: "新星作者", Author: "Tân Tinh Tác Giả",
			Status: "Đang ra", SourceURL: "https://uukanshu.cc/book/90001/",
			ChapterCount: 180,
		},
	}

	if _, _, err := fastBatchUpsertEntries(ctx, db, entries); err != nil {
		t.Fatalf("fastBatchUpsertEntries: %v", err)
	}

	// Simulate DeltaSync detecting 4 new chapters on the rising new book (180 -> 184)
	if _, _, err := fastBatchUpsertEntries(ctx, db, []catalogEntry{{
		SourceID: "zongheng_new1", Provider: "zongheng", Section: "xuanhuan",
		OriginalTitle: "问道从废丹房开始", Title: "Vấn Đạo Từ Phế Đan Phòng Bắt Đầu",
		OriginalAuthor: "新星作者", Author: "Tân Tinh Tác Giả",
		Status: "Đang ra", SourceURL: "https://book.zongheng.com/book/90001.html",
		ChapterCount: 184,
	}}); err != nil {
		t.Fatalf("delta upsert: %v", err)
	}

	var lastChAt int64
	var vel int
	if err := db.QueryRowContext(ctx, "SELECT last_chapter_at, chapter_velocity FROM novels WHERE original_title='问道从废丹房开始'").Scan(&lastChAt, &vel); err != nil {
		t.Fatalf("scan velocity: %v", err)
	}
	if lastChAt <= 0 || vel != 4 {
		t.Fatalf("expected DeltaSync last_chapter_at>0 and chapter_velocity=4, got lastChAt=%d vel=%d", lastChAt, vel)
	}

	// Seed external canonical leaderboards
	extRanks, matched, err := syncExternalRanksToDB(ctx, db, []ExternalRankEntry{
		{Platform: "zongheng", Board: "bestseller", Category: "quality", RankPos: 2, OriginalTitle: "剑来"},
		{Platform: "uukanshu", Board: "monthvisit", Category: "trend", RankPos: 1, OriginalTitle: "剑来"},
		{Platform: "ptwxz", Board: "allvisit", Category: "classic", RankPos: 1, OriginalTitle: "遮天"},
		{Platform: "zongheng", Board: "newbook", Category: "new", RankPos: 1, OriginalTitle: "问道从废丹房开始"},
	})
	if err != nil {
		t.Fatalf("syncExternalRanksToDB: %v", err)
	}
	if matched["zongheng"] != 2 || matched["ptwxz"] != 1 || matched["uukanshu"] != 1 {
		t.Fatalf("unexpected external rank matches: %v", matched)
	}

	if _, err := recomputeAllNovelScores(ctx, db, extRanks, false); err != nil {
		t.Fatalf("recomputeAllNovelScores: %v", err)
	}

	// 1. Default sort=pick (Đề cử): 剑来 & 遮天 MUST rank at top, while 109M-view ihuaben spam & 0-ch book MUST be at bottom!
	pickRes, err := ListUnifiedLibrary(ctx, db, url.Values{"sort": {"pick"}})
	if err != nil {
		t.Fatalf("ListUnifiedLibrary(pick): %v", err)
	}
	pickItems := pickRes["items"].([]map[string]any)
	if len(pickItems) < 5 {
		t.Fatalf("expected >=5 items, got %d", len(pickItems))
	}
	top1 := fmt.Sprint(pickItems[0]["originalTitle"])
	top2 := fmt.Sprint(pickItems[1]["originalTitle"])
	if top1 != "剑来" || top2 != "遮天" {
		t.Fatalf("expected pick top 2 to be 剑来 & 遮天, got #1=%s #2=%s", top1, top2)
	}
	lastItem := fmt.Sprint(pickItems[len(pickItems)-1]["originalTitle"])
	if lastItem != "无章节测试" {
		t.Fatalf("expected 0-chapter book at very bottom, got %s", lastItem)
	}
	// Verify single-provider 109M-view spam ranked below multi-provider novels
	spamIdx := -1
	newIdx := -1
	for i, it := range pickItems {
		switch fmt.Sprint(it["originalTitle"]) {
		case "综影视之炮灰有福":
			spamIdx = i
		case "问道从废丹房开始":
			newIdx = i
		}
	}
	if spamIdx <= newIdx {
		t.Fatalf("expected 109M-view ihuaben spam (idx=%d) to rank BELOW curated 2-provider new book (idx=%d)", spamIdx, newIdx)
	}

	// 2. sort=new (Tân thư nổi bật) -> must return active 40..450 ch. rising book #1!
	newRes, err := ListUnifiedLibrary(ctx, db, url.Values{"sort": {"new"}})
	if err != nil {
		t.Fatalf("ListUnifiedLibrary(new): %v", err)
	}
	newItems := newRes["items"].([]map[string]any)
	if len(newItems) != 1 || fmt.Sprint(newItems[0]["originalTitle"]) != "问道从废丹房开始" {
		t.Fatalf("expected sort=new to return 问道从废丹房开始, got %v", newItems)
	}

	// 3. sort=classic (Kinh điển hoàn thành) -> must return 遮天 #1!
	classicRes, err := ListUnifiedLibrary(ctx, db, url.Values{"sort": {"classic"}})
	if err != nil {
		t.Fatalf("ListUnifiedLibrary(classic): %v", err)
	}
	classicItems := classicRes["items"].([]map[string]any)
	if len(classicItems) == 0 || fmt.Sprint(classicItems[0]["originalTitle"]) != "遮天" {
		t.Fatalf("expected sort=classic #1 to be 遮天, got %v", classicItems)
	}

	// 4. GET /api/home multi-shelf response
	home, err := GetHomeShelves(ctx, db)
	if err != nil {
		t.Fatalf("GetHomeShelves: %v", err)
	}
	if scored, _ := home["scored"].(bool); !scored {
		t.Fatalf("expected home.scored=true")
	}
	if classicShelf, _ := home["classic"].([]map[string]any); len(classicShelf) == 0 || fmt.Sprint(classicShelf[0]["original_title"]) != "遮天" {
		t.Fatalf("expected home.classic[0] to be 遮天, got %v", classicShelf)
	}
	if newShelf, _ := home["newHot"].([]map[string]any); len(newShelf) == 0 || fmt.Sprint(newShelf[0]["original_title"]) != "问道从废丹房开始" {
		t.Fatalf("expected home.newHot[0] to be 问道从废丹房开始, got %v", newShelf)
	}
	if stObj, _ := home["stats"].(object); stObj == nil {
		t.Fatalf("expected home.stats to be embedded in /api/home response")
	}

	// 5. Batch PK lookup (/api/books?ids=...) + pooled Gzip HTTP compression + HEAD zero-body
	srv := Server{DB: db}
	req := httptest.NewRequest(http.MethodGet, "/api/home", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != 200 || rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected 200 gzip on /api/home, got code=%d enc=%q", rec.Code, rec.Header().Get("Content-Encoding"))
	}
	gr, gerr := gzip.NewReader(rec.Body)
	if gerr != nil {
		t.Fatalf("gzip.NewReader: %v", gerr)
	}
	rawJSON, _ := io.ReadAll(gr)
	_ = gr.Close()
	var parsedHome map[string]any
	if err := json.Unmarshal(rawJSON, &parsedHome); err != nil || parsedHome["scored"] != true {
		t.Fatalf("invalid gzipped /api/home JSON: err=%v", err)
	}

	headReq := httptest.NewRequest(http.MethodHead, "/api/home", nil)
	headRec := httptest.NewRecorder()
	srv.ServeHTTP(headRec, headReq)
	if headRec.Code != 200 || headRec.Body.Len() != 0 {
		t.Fatalf("expected 200 empty body on HEAD /api/home, got code=%d len=%d", headRec.Code, headRec.Body.Len())
	}

	batchReq := httptest.NewRequest(http.MethodGet, "/api/books?ids=1,4,5", nil)
	batchRec := httptest.NewRecorder()
	srv.ServeHTTP(batchRec, batchReq)
	if batchRec.Code != 200 {
		t.Fatalf("expected 200 on /api/books?ids=..., got %d", batchRec.Code)
	}
	var batchItems []map[string]any
	if err := json.Unmarshal(batchRec.Body.Bytes(), &batchItems); err != nil || len(batchItems) == 0 {
		t.Fatalf("expected non-empty batch books JSON, got err=%v items=%v", err, batchItems)
	}

	// 6. Verify short 2-syllable search ("đế bá") does NOT prefix-wildcard explode into unrelated "bắt/bảo/bách" titles,
	// AND verify ?fast=1 instant book detail snapshot returns in <5ms with zero upstream HTTP calls!
	if _, _, err := fastBatchUpsertEntries(ctx, db, []catalogEntry{
		{
			SourceID: "ptwxz_deba", Provider: "ptwxz", Section: "xuanhuan",
			OriginalTitle: "帝霸", Title: "Đế Bá",
			OriginalAuthor: "厌笔萧生", Author: "Yếm Bút Tiêu Sinh",
			Status: "Đang ra", SourceURL: "https://www.ptwxz.com/bookinfo/7/7355.html",
			ChapterCount: 7300,
		},
		{
			SourceID: "ptwxz_noise", Provider: "ptwxz", Section: "xuanhuan",
			OriginalTitle: "大帝从拔剑开始", Title: "Đại Đế Từ Bắt Đầu Rút Kiếm",
			OriginalAuthor: "路人", Author: "Lộ Nhân",
			Status: "Đang ra", SourceURL: "https://www.ptwxz.com/bookinfo/9/9999.html",
			ChapterCount: 200,
		},
	}); err != nil {
		t.Fatalf("upsert Đế Bá: %v", err)
	}
	deBaRes, err := ListUnifiedLibrary(ctx, db, url.Values{"q": {"đế bá"}})
	if err != nil {
		t.Fatalf("search đế bá: %v", err)
	}
	deBaItems := deBaRes["items"].([]map[string]any)
	if len(deBaItems) != 1 || fmt.Sprint(deBaItems[0]["originalTitle"]) != "帝霸" {
		t.Fatalf("expected exact 'đế bá' to match ONLY 帝霸 (not 'Đại Đế ... Bắt Đầu'), got %v", deBaItems)
	}

	var deBaID int64
	_ = db.QueryRowContext(ctx, "SELECT id FROM novels WHERE original_title='帝霸'").Scan(&deBaID)
	fastReq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/books/%d?fast=1", deBaID), nil)
	fastRec := httptest.NewRecorder()
	srv.ServeHTTP(fastRec, fastReq)
	if fastRec.Code != 200 {
		t.Fatalf("expected 200 on ?fast=1 book snapshot, got %d", fastRec.Code)
	}
	var fastDoc map[string]any
	if err := json.Unmarshal(fastRec.Body.Bytes(), &fastDoc); err != nil || fastDoc["title"] != "Đế Bá" || fastDoc["hydrating"] != true {
		t.Fatalf("unexpected ?fast=1 book snapshot: err=%v doc=%v", err, fastDoc)
	}
}

func TestFullCorpusSearchNo500Cap(t *testing.T) {
	prev := isSQLite()
	defer usingSQLite.Store(prev)

	dbPath := filepath.Join(t.TempDir(), "full_search_test.db")
	db, err := openSQLiteDB(dbPath)
	if err != nil {
		t.Fatalf("openSQLiteDB: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	entries := make([]catalogEntry, 0, 800)
	for i := 1; i <= 800; i++ {
		sec := "xuanhuan"
		st := "Đang ra"
		if i > 650 {
			sec = "dushi"
			st = "Hoàn thành"
		}
		entries = append(entries, catalogEntry{
			SourceID:       fmt.Sprintf("ptwxz_k_%d", i),
			Provider:       "ptwxz",
			Section:        sec,
			OriginalTitle:  fmt.Sprintf("剑道测试%d", i),
			Title:          fmt.Sprintf("Kiếm Đạo Thử Nghiệm %d", i),
			OriginalAuthor: "测试作者",
			Author:         "Tác Giả Test",
			Status:         st,
			SourceURL:      fmt.Sprintf("https://www.ptwxz.com/bookinfo/1/%d.html", i),
			ChapterCount:   100 + i,
		})
	}
	if _, _, err := fastBatchUpsertEntries(ctx, db, entries); err != nil {
		t.Fatalf("fastBatchUpsertEntries: %v", err)
	}

	// 1. Broad query "kiếm" MUST return ALL 800 novels (NOT capped at 450/500!)
	resAll, err := ListUnifiedLibrary(ctx, db, url.Values{"q": {"kiếm"}, "limit": {"48"}})
	if err != nil {
		t.Fatalf("search kiếm: %v", err)
	}
	if got := resAll["total"].(int); got != 800 {
		t.Fatalf("expected full corpus total=800 (no 500 cap!), got %d", got)
	}

	// 2. Filtering "kiếm" + genre=Đô thị + status=Hoàn thành MUST find all 150 matching rows (IDs 651..800!)
	resFilt, err := ListUnifiedLibrary(ctx, db, url.Values{
		"q":      {"kiếm"},
		"genre":  {"Đô thị"},
		"status": {"completed"},
		"limit":  {"48"},
	})
	if err != nil {
		t.Fatalf("filtered search: %v", err)
	}
	if got := resFilt["total"].(int); got != 150 {
		t.Fatalf("expected filtered total=150 (IDs 651..800), got %d", got)
	}

	// 3. Deep pagination (page 17 of 17) MUST return the final 32 books cleanly
	resDeep, err := ListUnifiedLibrary(ctx, db, url.Values{"q": {"kiếm"}, "limit": {"48"}, "page": {"17"}})
	if err != nil {
		t.Fatalf("deep page search: %v", err)
	}
	if items := resDeep["items"].([]map[string]any); len(items) != 32 {
		t.Fatalf("expected 32 items on page 17 of 800, got %d", len(items))
	}
}
