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
