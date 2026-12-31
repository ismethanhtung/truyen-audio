package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestObservabilityHistogramAndPrivacy(t *testing.T) {
	var h obsHistogram
	for i := 1; i <= 100; i++ {
		h.observe(float64(i))
	}
	if h.Count != 100 {
		t.Fatalf("expected count 100, got %d", h.Count)
	}
	p50 := h.percentile(50)
	p95 := h.percentile(95)
	if p50 < 40 || p50 > 60 {
		t.Fatalf("unexpected P50: %v", p50)
	}
	if p95 < 85 || p95 > 105 {
		t.Fatalf("unexpected P95: %v", p95)
	}

	if got := maskIP("113.161.42.99"); got != "113.161.x.x" {
		t.Fatalf("expected masked IPv4, got %q", got)
	}
	if got := maskIP("2402:800:6105:abcd::1"); !strings.HasSuffix(got, "::*") {
		t.Fatalf("expected masked IPv6, got %q", got)
	}
	if isBot, dev, _ := classifyUA("Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 Mobile Safari/604.1"); isBot || dev != "mobile" {
		t.Fatalf("expected human mobile, got bot=%v dev=%s", isBot, dev)
	}
	if isBot, dev, _ := classifyUA("Googlebot/2.1 (+http://www.google.com/bot.html)"); !isBot || dev != "bot" {
		t.Fatalf("expected googlebot, got bot=%v dev=%s", isBot, dev)
	}
}

func TestObservabilityBeaconSpansAndAdminAPI(t *testing.T) {
	db, err := openSQLiteDB(":memory:")
	if err != nil {
		t.Fatalf("open sqlite memory: %v", err)
	}
	defer db.Close()
	if err := ensureObservabilitySchema(context.Background(), db); err != nil {
		t.Fatalf("ensureObservabilitySchema: %v", err)
	}
	if err := ensureFeedbackSchema(context.Background(), db); err != nil {
		t.Fatalf("ensureFeedbackSchema: %v", err)
	}

	srv := Server{DB: db}

	// 1. Send anonymous pageview + vitals + translate beacons to POST /api/t
	for _, payload := range []string{
		`{"v":"testvis123","t":"pv","p":"/truyen/42","r":"google.com","d":"mobile","l":"vi","u":1,"nid":42}`,
		`{"v":"testvis123","t":"vitals","p":"/truyen/42","d":"mobile","l":"vi","u":1,"lcp":1420,"fcp":680,"cls":0.012,"ttfb":180,"inp":45}`,
		`{"v":"testvis123","t":"translate","p":"/truyen/42/chuong/1","d":"mobile","l":"vi","u":1}`,
		`{"v":"testvis123","t":"pv","p":"/thanhtung","d":"desktop","l":"vi","u":1}`, // must be ignored
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/t", strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) Mobile Safari")
		req.Header.Set("CF-IPCountry", "VN")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("beacon expected 204, got %d", rec.Code)
		}
		if rec.Header().Get("X-Trace-Id") == "" {
			t.Fatalf("expected X-Trace-Id header on response")
		}
	}

	// 2. Trigger normal API calls from the SAME browser (IP+UA) -> must deduplicate to 1 online user!
	reqHome := httptest.NewRequest(http.MethodGet, "/api/stats", nil)
	reqHome.Header.Set("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) Mobile Safari")
	recHome := httptest.NewRecorder()
	srv.ServeHTTP(recHome, reqHome)
	if recHome.Code != http.StatusOK {
		t.Fatalf("/api/stats expected 200, got %d", recHome.Code)
	}

	// Verify /thanhtung/import/status also returns 200 cleanly on fresh SQLite
	impReq := httptest.NewRequest(http.MethodPost, "/thanhtung/import/status", bytes.NewBufferString(`{}`))
	impReq.Header.Set("Content-Type", "application/json")
	impRec := httptest.NewRecorder()
	srv.ServeHTTP(impRec, impReq)
	if impRec.Code != http.StatusOK {
		t.Fatalf("/thanhtung/import/status expected 200 on sqlite, got %d: %s", impRec.Code, impRec.Body.String())
	}

	// Record a synthetic search & provider call
	obs.recordSearchQuery("kiếm lai", 128, 14*time.Millisecond)
	obs.recordProviderCall("ptwxz", "chapter", 210*time.Millisecond, nil, false)
	flushObservabilityToDB(db)

	// 3. Verify POST /thanhtung/observability/summary
	sumReq := httptest.NewRequest(http.MethodPost, "/thanhtung/observability/summary", bytes.NewBufferString(`{"filter":"60m"}`))
	sumReq.Header.Set("Content-Type", "application/json")
	sumRec := httptest.NewRecorder()
	srv.ServeHTTP(sumRec, sumReq)
	if sumRec.Code != http.StatusOK {
		t.Fatalf("observability summary expected 200, got %d: %s", sumRec.Code, sumRec.Body.String())
	}
	var sum map[string]any
	if err := json.Unmarshal(sumRec.Body.Bytes(), &sum); err != nil {
		t.Fatalf("decode summary json: %v", err)
	}
	online, _ := sum["online"].(map[string]any)
	if online == nil || toInt64Any(online["now"]) < 1 {
		t.Fatalf("expected online.now >= 1, got %v", online)
	}
	if sum["infra"] == nil || sum["caches"] == nil || sum["rum"] == nil || sum["alerts"] == nil {
		t.Fatalf("missing core observability sections in summary")
	}

	// 4. Verify multi-day 7d rollup reads cleanly from SQLite obs_hourly_stats
	sum7dReq := httptest.NewRequest(http.MethodPost, "/thanhtung/observability/summary", bytes.NewBufferString(`{"filter":"7d"}`))
	sum7dReq.Header.Set("Content-Type", "application/json")
	sum7dRec := httptest.NewRecorder()
	srv.ServeHTTP(sum7dRec, sum7dReq)
	if sum7dRec.Code != http.StatusOK {
		t.Fatalf("observability 7d summary expected 200, got %d", sum7dRec.Code)
	}

	// 5. Verify traces, logs, and Prometheus /thanhtung/metrics endpoints
	trReq := httptest.NewRequest(http.MethodPost, "/thanhtung/observability/traces", bytes.NewBufferString(`{"filter":"all"}`))
	trReq.Header.Set("Content-Type", "application/json")
	trRec := httptest.NewRecorder()
	srv.ServeHTTP(trRec, trReq)
	if trRec.Code != http.StatusOK {
		t.Fatalf("observability traces expected 200, got %d", trRec.Code)
	}

	lgReq := httptest.NewRequest(http.MethodPost, "/thanhtung/observability/logs", bytes.NewBufferString(`{"filter":"ALL","section":"all"}`))
	lgReq.Header.Set("Content-Type", "application/json")
	lgRec := httptest.NewRecorder()
	srv.ServeHTTP(lgRec, lgReq)
	if lgRec.Code != http.StatusOK {
		t.Fatalf("observability logs expected 200, got %d", lgRec.Code)
	}

	promReq := httptest.NewRequest(http.MethodGet, "/thanhtung/metrics", nil)
	promRec := httptest.NewRecorder()
	srv.ServeHTTP(promRec, promReq)
	if promRec.Code != http.StatusOK || !strings.Contains(promRec.Body.String(), "thongtha_online_users") {
		t.Fatalf("prometheus metrics failed: status=%d body=%s", promRec.Code, promRec.Body.String())
	}
}
