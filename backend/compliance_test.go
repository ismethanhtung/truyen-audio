package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestContentSafetyFirewall(t *testing.T) {
	if blocked, cat := checkContentSafety("这是一段正常的武侠小说文本，少年持剑行天下。"); blocked || cat != "" {
		t.Fatalf("expected clean text to pass, got blocked=%v cat=%q", blocked, cat)
	}
	if blocked, cat := checkContentSafety("地图上画着南海九段线。"); !blocked || cat != "sovereignty" {
		t.Fatalf("expected sovereignty violation to be blocked, got blocked=%v cat=%q", blocked, cat)
	}
	if blocked, cat := checkContentSafety("这是一部高H肉文合集。"); !blocked || cat != "adult_content" {
		t.Fatalf("expected adult content to be blocked, got blocked=%v cat=%q", blocked, cat)
	}
	if !isSectionBlocked("junshi") || !isSectionBlocked("danmei") {
		t.Fatalf("expected junshi and danmei sections to be blocked")
	}
	if isSectionBlocked("tongren") || isSectionBlocked("xuanhuan") {
		t.Fatalf("expected normal tongren and xuanhuan sections to be allowed")
	}
}

func TestAllowServerStreamKillSwitch(t *testing.T) {
	orig := os.Getenv("ALLOW_SERVER_STREAM")
	defer os.Setenv("ALLOW_SERVER_STREAM", orig)

	os.Setenv("ALLOW_SERVER_STREAM", "false")
	if allowServerStream() {
		t.Fatalf("expected allowServerStream() == false when ALLOW_SERVER_STREAM=false")
	}

	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	srv := Server{DB: db}
	req := httptest.NewRequest(http.MethodGet, "/api/books/47/1", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 graceful stream_disabled payload, got %d: %s", rec.Code, rec.Body.String())
	}
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "no-store") {
		t.Fatalf("expected Cache-Control to contain no-store, got %q", cc)
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["quality"] != "stream_disabled" {
		t.Fatalf("expected quality=stream_disabled, got %v", payload["quality"])
	}

	os.Setenv("ALLOW_SERVER_STREAM", "true")
	if !allowServerStream() {
		t.Fatalf("expected allowServerStream() == true when ALLOW_SERVER_STREAM=true")
	}
}

func TestPolicyAndGoneEndpoints(t *testing.T) {
	srv := Server{}

	// 1. /api/policy returns live compliance flags
	req := httptest.NewRequest(http.MethodGet, "/api/policy", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for /api/policy, got %d", rec.Code)
	}
	var pol map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &pol); err != nil {
		t.Fatal(err)
	}
	if pol["zeroStorage"] != true || pol["clientTranslationOnly"] != true || pol["audioEnabled"] != false || pol["coverImagesEnabled"] != false {
		t.Fatalf("unexpected policy flags: %+v", pol)
	}

	// 2. /api/audio/1 returns 410 Gone
	req = httptest.NewRequest(http.MethodGet, "/api/audio/1", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusGone {
		t.Fatalf("expected 410 Gone for /api/audio/1, got %d", rec.Code)
	}

	// 3. /api/books/1/cover returns 410 Gone
	req = httptest.NewRequest(http.MethodGet, "/api/books/1/cover", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusGone {
		t.Fatalf("expected 410 Gone for /api/books/1/cover, got %d", rec.Code)
	}

	// 4. /api/embed returns 403 Forbidden
	req = httptest.NewRequest(http.MethodPost, "/api/embed", bytes.NewBufferString(`{"url":"https://www.ptwxz.com/bookinfo/8/8717.html"}`))
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for public /api/embed, got %d", rec.Code)
	}
}

func TestTakedownEndpointValidationAndQuarantine(t *testing.T) {
	srv := Server{}

	// Missing fields -> 400
	req := httptest.NewRequest(http.MethodPost, "/api/takedown", bytes.NewBufferString(`{"claimantName":"Test"}`))
	req.RemoteAddr = "127.0.0.1:12345"
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for incomplete takedown, got %d", rec.Code)
	}

	// Valid takedown submission (db nil dry-run still returns 200 quarantined)
	body := `{"novelId":47,"claimantName":"NXB Demo","claimantEmail":"legal@nxb.vn","organization":"NXB Demo","proofNote":"Giấy phép độc quyền phát hành tại VN."}`
	req = httptest.NewRequest(http.MethodPost, "/api/takedown", bytes.NewBufferString(body))
	req.RemoteAddr = "127.0.0.1:12346"
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid takedown, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp["status"] != "quarantined" {
		t.Fatalf("expected status=quarantined, got %v", resp["status"])
	}
}
