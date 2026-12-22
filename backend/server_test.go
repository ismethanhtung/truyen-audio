package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
