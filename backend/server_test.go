package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestHealthEndpoint(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT 'ok', EXISTS\\(SELECT id FROM stories LIMIT 1\\)").
		WillReturnRows(sqlmock.NewRows([]string{"status", "populated"}).AddRow("ok", true))

	srv := Server{DB: db}
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Thongtha-Backend") != "go" {
		t.Fatalf("missing X-Thongtha-Backend header")
	}
}

func TestSPAFallback(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<!doctype html><html><body>ok</body></html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	srv := Server{DistDir: dir}
	req := httptest.NewRequest(http.MethodGet, "/truyen/123", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for SPA route, got %d", rec.Code)
	}
}

func TestByteRange(t *testing.T) {
	start, end, ok := byteRange("bytes=0-99", 500)
	if !ok || start != 0 || end != 99 {
		t.Fatalf("unexpected range: %d-%d ok=%v", start, end, ok)
	}
	start, end, ok = byteRange("bytes=-50", 500)
	if !ok || start != 450 || end != 499 {
		t.Fatalf("unexpected suffix range: %d-%d ok=%v", start, end, ok)
	}
}

func TestParseNovelURLMultiSource(t *testing.T) {
	cases := []struct {
		raw      string
		provider string
		extID    string
	}{
		{"https://www.ptwxz.com/bookinfo/8/8717.html", "ptwxz", "8717"},
		{"https://www.ptwxz.com/html/8/8717/index.html", "ptwxz", "8717"},
		{"https://www.piaotia.com/html/8/8717/10251205.html", "ptwxz", "8717"},
		{"https://www.qimao.com/shuku/143170/", "qimao", "143170"},
		{"https://www.qimao.com/shuku/143170-123456/", "qimao", "143170"},
		{"https://www.tadu.com/book/1053026", "tadu", "1053026"},
		{"https://www.tadu.com/book/catalogue/1053026", "tadu", "1053026"},
		{"https://book.zongheng.com/book/672340.html", "zongheng", "672340"},
		{"https://book.zongheng.com/showchapter/672340.html", "zongheng", "672340"},
		{"https://www.txt80.cc/xuanhuan/2018/09/txt9205.html", "txt80", "txt9205"},
		{"https://www.txt520.com/xuanhuan/45608.html", "txt520", "45608"},
		{"https://www.zxcs.click/xuanhuan/12345.html", "zxcs", "12345"},
		{"https://www.qidian.com/book/1012261200/", "qidian", "1012261200"},
		{"https://www.idejian.com/book/13256174", "idejian", "13256174"},
		{"https://fanqienovel.com/page/6555680503620439044", "fanqie", "6555680503620439044"},
		{"https://www.69shuba.com/book/51837.htm", "69shu", "51837"},
		{"https://www.uukanshu.com/b/61647/", "uukanshu", "61647"},
		{"https://www.mijiashe.com/2820/", "38kanshu", "2820"},
		{"https://www.biqubu.com/book_202/", "biqubu", "202"},
		{"https://www.yikanxiaoshuo.com/0_4/", "yikanxiaoshuo", "4"},
		{"https://sangtacviet.com/truyen/ptwxz/1/8717/", "ptwxz", "8717"},
		{"https://sangtacviet.com/truyen/qimao/1/143170/", "qimao", "143170"},
	}
	for _, tc := range cases {
		got, ok := ParseNovelURL(tc.raw)
		if !ok {
			t.Fatalf("ParseNovelURL(%q) returned ok=false", tc.raw)
		}
		if got.Provider != tc.provider || got.ExternalID != tc.extID {
			t.Fatalf("ParseNovelURL(%q) = (%s, %s), want (%s, %s)", tc.raw, got.Provider, got.ExternalID, tc.provider, tc.extID)
		}
	}
	if _, ok := ParseNovelURL("kiếm lai"); ok {
		t.Fatalf("plain search keyword should not match ParseNovelURL")
	}
	if coverRank("zongheng") <= coverRank("qimao") || coverRank("qimao") <= coverRank("txt80") {
		t.Fatalf("unexpected coverRank ordering")
	}
}

func TestFormatUpdatedDate(t *testing.T) {
	if got := formatUpdatedDate(0); got != "" {
		t.Fatalf("expected empty for 0, got %q", got)
	}
	if got := formatUpdatedDate(1735689600000); got != "2025-01-01" && got != "2024-12-31" {
		t.Fatalf("unexpected millis date: %q", got)
	}
	if got := formatUpdatedDate(1735689600); got != "2025-01-01" && got != "2024-12-31" {
		t.Fatalf("unexpected seconds date: %q", got)
	}
}

func TestStoredMultiSourceCatalog(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM novels n WHERE EXISTS \(SELECT 1 FROM novel_sources ns WHERE ns\.novel_id=n\.id AND ns\.provider=\?\) AND n\.genre=\? AND n\.status=\?`).
		WithArgs("twkan", "Huyền huyễn", "Đang ra").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	mock.ExpectQuery(`SELECT\s+COUNT\(\*\) AS n`).
		WillReturnRows(sqlmock.NewRows([]string{"n", "covers", "sources", "ready", "synopses"}).
			AddRow(120, 95, 210, 110, 80))

	mock.ExpectQuery(`SELECT DISTINCT genre FROM novels WHERE genre != ''`).
		WillReturnRows(sqlmock.NewRows([]string{"genre"}).AddRow("Huyền huyễn").AddRow("Tiên hiệp"))

	mock.ExpectQuery(`SELECT\s+n\.id, n\.title, n\.original_title`).
		WithArgs("twkan", "Huyền huyễn", "Đang ra", 50, 0).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "original_title", "author", "original_author",
			"genre", "status", "cover_url", "chapters", "source_count",
			"legacy_story_id", "updated_at", "has_description", "has_legacy_cover",
		}).AddRow(
			int64(42), "Kiếm Lai", "剑来", "Phong Hỏa Hí Chư Hầu", "烽火戏诸侯",
			"Huyền huyễn", "Đang ra", "https://twkan.com/cover/42.jpg", 1200, 2,
			nil, int64(1735689600000), 1, 0,
		))

	mock.ExpectQuery(`SELECT novel_id, provider, external_id, source_url, health, chapter_count\s+FROM novel_sources\s+WHERE novel_id IN \(\?\)`).
		WithArgs(int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{
			"novel_id", "provider", "external_id", "source_url", "health", "chapter_count",
		}).
			AddRow(int64(42), "ptwxz", "8717", "https://www.ptwxz.com/bookinfo/8/8717.html", "active", 1200).
			AddRow(int64(42), "twkan", "51837", "https://twkan.com/book/51837.html", "active", 1180))

	res, err := stored(context.Background(), db, input{
		Page:    1,
		Limit:   50,
		Filter:  "twkan",
		Section: "xuanhuan",
		Status:  "Đang ra",
	})
	if err != nil {
		t.Fatalf("stored() error: %v", err)
	}
	if res["total"] != 1 {
		t.Fatalf("expected total=1, got %v", res["total"])
	}
	counts, ok := res["counts"].(object)
	if !ok {
		t.Fatalf("expected counts object, got %T", res["counts"])
	}
	if counts["sources"] != int64(210) || counts["ready"] != int64(110) {
		t.Fatalf("unexpected counts: %+v", counts)
	}
	items, ok := res["items"].([]map[string]any)
	if !ok || len(items) != 1 {
		t.Fatalf("expected 1 item, got %v", res["items"])
	}
	it := items[0]
	if it["story"] != int64(42) {
		t.Fatalf("expected story=42, got %v", it["story"])
	}
	// Filter="twkan" should prioritize twkan as primary provider
	if it["provider"] != "twkan" || it["source_id"] != "twkan:51837" {
		t.Fatalf("expected primary provider twkan:51837, got %v / %v", it["provider"], it["source_id"])
	}
	if it["section"] != "xuanhuan" {
		t.Fatalf("expected section=xuanhuan, got %v", it["section"])
	}
	if it["has_description"] != true {
		t.Fatalf("expected has_description=true, got %v", it["has_description"])
	}
	provs, ok := it["providers"].([]string)
	if !ok || len(provs) != 2 || provs[0] != "twkan" || provs[1] != "ptwxz" {
		t.Fatalf("unexpected providers: %#v", it["providers"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

func TestStoredMultiSourceCatalogEmpty(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM novels n`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	mock.ExpectQuery(`SELECT\s+COUNT\(\*\) AS n`).
		WillReturnRows(sqlmock.NewRows([]string{"n", "covers", "sources", "ready", "synopses"}).
			AddRow(0, 0, 0, 0, 0))

	mock.ExpectQuery(`SELECT DISTINCT genre FROM novels WHERE genre != ''`).
		WillReturnRows(sqlmock.NewRows([]string{"genre"}))

	mock.ExpectQuery(`SELECT\s+n\.id, n\.title, n\.original_title`).
		WithArgs(50, 0).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "original_title", "author", "original_author",
			"genre", "status", "cover_url", "chapters", "source_count",
			"legacy_story_id", "updated_at", "has_description", "has_legacy_cover",
		}))

	res, err := stored(context.Background(), db, input{})
	if err != nil {
		t.Fatalf("stored() empty error: %v", err)
	}
	if res["total"] != 0 {
		t.Fatalf("expected total=0, got %v", res["total"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

func TestStoredQueryAndLegacyCover(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM novels n WHERE \(n\.id=\? OR n\.title LIKE \?`).
		WithArgs(int64(7), "%7%", "%7%", "%7%", "%7%", "7", "7").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	mock.ExpectQuery(`SELECT\s+COUNT\(\*\) AS n`).
		WillReturnRows(sqlmock.NewRows([]string{"n", "covers", "sources", "ready", "synopses"}).
			AddRow(1, 1, 1, 1, 0))

	mock.ExpectQuery(`SELECT DISTINCT genre FROM novels WHERE genre != ''`).
		WillReturnRows(sqlmock.NewRows([]string{"genre"}).AddRow("Tiên hiệp"))

	mock.ExpectQuery(`SELECT\s+n\.id, n\.title, n\.original_title`).
		WithArgs(int64(7), "%7%", "%7%", "%7%", "%7%", "7", "7", 25, 0).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "title", "original_title", "author", "original_author",
			"genre", "status", "cover_url", "chapters", "source_count",
			"legacy_story_id", "updated_at", "has_description", "has_legacy_cover",
		}).AddRow(
			int64(7), "Truyện Cũ", "旧书", "Tác Giả", "作者",
			"Tiên hiệp", "Hoàn thành", "", 500, 1,
			int64(73), int64(1735689600), 0, 1, // Legacy story ID differs from the public novel ID.
		))

	mock.ExpectQuery(`SELECT novel_id, provider, external_id, source_url, health, chapter_count\s+FROM novel_sources\s+WHERE novel_id IN \(\?\)`).
		WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{
			"novel_id", "provider", "external_id", "source_url", "health", "chapter_count",
		}).AddRow(int64(7), "txt80", "txt9205", "https://www.txt80.cc/xuanhuan/txt9205.html", "active", 500))

	res, err := stored(context.Background(), db, input{Page: 1, Limit: 25, Query: "7"})
	if err != nil {
		t.Fatalf("stored() query error: %v", err)
	}
	items := res["items"].([]map[string]any)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0]["cover_url"] != "/api/books/7/cover" {
		t.Fatalf("expected legacy cover fallback, got %v", items[0]["cover_url"])
	}
	if items[0]["has_description"] != false {
		t.Fatalf("expected has_description=false, got %v", items[0]["has_description"])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

func TestDeleteBookNovelOnlyDoesNotTouchStories(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery(`SELECT legacy_story_id FROM novels WHERE id=\?`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"legacy_story_id"}).AddRow(nil))

	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM novels WHERE id=\?`).
		WithArgs(5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	if err := deleteBook(context.Background(), db, 5); err != nil {
		t.Fatalf("deleteBook() novel-only error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

func TestDeleteBookLegacyBackedNovel(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery(`SELECT legacy_story_id FROM novels WHERE id=\?`).
		WithArgs(100).
		WillReturnRows(sqlmock.NewRows([]string{"legacy_story_id"}).AddRow(int64(47)))

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE source_catalog SET story_id=NULL`).WithArgs(47).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`DELETE FROM reading_history`).WithArgs(47).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`DELETE FROM shelf`).WithArgs(47).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`DELETE FROM translations`).WithArgs(47).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`DELETE FROM chapter_audio`).WithArgs(47).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`DELETE FROM chapters`).WithArgs(47).WillReturnResult(sqlmock.NewResult(0, 10))
	mock.ExpectExec(`DELETE FROM stories WHERE id=\?`).WithArgs(47).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`DELETE FROM novels WHERE id=\?`).WithArgs(100).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`DELETE FROM assets`).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()

	if err := deleteBook(context.Background(), db, 100); err != nil {
		t.Fatalf("deleteBook() legacy-backed error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

type failingTOCProvider struct{}

func (failingTOCProvider) ID() string { return "ptwxz" }
func (failingTOCProvider) FetchMetadata(context.Context, string, string) (*SourceMeta, error) {
	return nil, errors.New("not used")
}
func (failingTOCProvider) FetchTOC(context.Context, string, string) ([]TOCEntry, error) {
	return nil, errors.New("upstream 503")
}
func (failingTOCProvider) FetchChapter(context.Context, string, string, string) (string, error) {
	return "", errors.New("not used")
}

func TestUpdateBookNovelOnlyNoSources(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery(`SELECT legacy_story_id FROM novels WHERE id=\?`).
		WithArgs(12).
		WillReturnRows(sqlmock.NewRows([]string{"legacy_story_id"}).AddRow(nil))

	mock.ExpectQuery(`SELECT id, original_title, original_author, title, author, genre, status`).
		WithArgs(int64(12)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "original_title", "original_author", "title", "author", "genre", "status",
			"original_description", "description", "cover_url", "cover_source",
			"best_chapter_count", "source_count", "read_count", "audio_count",
			"legacy_story_id", "created_at", "updated_at",
		}).AddRow(
			int64(12), "剑来", "烽火戏诸侯", "Kiếm Lai", "Phong Hỏa", "Huyền huyễn", "Đang ra",
			"", "", "", "", 0, 0, 0, 0, nil, int64(1700000000), int64(1700000000),
		))

	mock.ExpectQuery(`SELECT id, novel_id, provider, external_id, source_url, cover_url`).
		WithArgs(int64(12)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "novel_id", "provider", "external_id", "source_url", "cover_url",
			"chapter_count", "latest_chapter_title", "health", "health_note",
			"legacy_story_id", "toc_fetched_at",
		}))

	_, err = updateBook(context.Background(), db, 12, false)
	var bad validation
	if !errors.As(err, &bad) || !strings.Contains(string(bad), "chưa có liên kết nguồn") {
		t.Fatalf("expected validation error for novel with no sources, got: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}

func TestUpdateBookNovelOnlySurfacesTOCError(t *testing.T) {
	orig := liveProviders["ptwxz"]
	liveProviders["ptwxz"] = failingTOCProvider{}
	defer func() { liveProviders["ptwxz"] = orig }()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery(`SELECT legacy_story_id FROM novels WHERE id=\?`).
		WithArgs(15).
		WillReturnRows(sqlmock.NewRows([]string{"legacy_story_id"}).AddRow(nil))

	mock.ExpectQuery(`SELECT id, original_title, original_author, title, author, genre, status`).
		WithArgs(int64(15)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "original_title", "original_author", "title", "author", "genre", "status",
			"original_description", "description", "cover_url", "cover_source",
			"best_chapter_count", "source_count", "read_count", "audio_count",
			"legacy_story_id", "created_at", "updated_at",
		}).AddRow(
			int64(15), "剑来", "烽火戏诸侯", "Kiếm Lai", "Phong Hỏa", "Huyền huyễn", "Đang ra",
			"", "", "", "", 100, 1, 0, 0, nil, int64(1700000000), int64(1700000000),
		))

	mock.ExpectQuery(`SELECT id, novel_id, provider, external_id, source_url, cover_url`).
		WithArgs(int64(15)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "novel_id", "provider", "external_id", "source_url", "cover_url",
			"chapter_count", "latest_chapter_title", "health", "health_note",
			"legacy_story_id", "toc_fetched_at",
		}).AddRow(
			int64(99), int64(15), "ptwxz", "8717", "https://www.ptwxz.com/bookinfo/8/8717.html", "",
			100, "", "active", "", nil, int64(0),
		))

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM source_chapters WHERE source_id=\?`).
		WithArgs(int64(99)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	mock.ExpectQuery(`SELECT seq AS id, original_title AS title, r2_cached AS cached`).
		WithArgs(int64(99)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "title", "cached", "quality"}))

	_, err = updateBook(context.Background(), db, 15, false)
	var bad validation
	if !errors.As(err, &bad) || !strings.Contains(string(bad), "upstream 503") {
		t.Fatalf("expected validation error containing 'upstream 503', got: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sqlmock expectations: %v", err)
	}
}
