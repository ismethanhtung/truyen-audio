package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// ============================================================================
// Thong Thả Ultra-Lightweight Native Observability Engine
//   - Metrics (RED: Rate, Errors, Duration HDR-style 24-bucket histograms)
//   - Real-Time Online Presence & Audience Analytics (Human vs Bot, Device, Geo)
//   - Distributed Request Tracing (300-entry ring with hierarchical Span Waterfalls)
//   - Structured Live Logs (500-entry ring hooked into Go stdlib log + events)
//   - Real User Web Vitals (RUM: LCP, FCP, CLS, TTFB, INP split Mobile/Desktop)
//   - Upstream Provider Health & Latency (18+ Chinese novel sources)
//   - OS/Container/Go Runtime/SQLite/Cache/RateLimit/Compliance Telemetry
//   - Total RAM budget: < 2.5 MB | Hot-path overhead: < 0.5 µs | 0 DB write/req
//   - Strictly Zero-Storage & Privacy compliant (masked IPs, 0 chapter text logged)
// ============================================================================

var obsHistBounds = [23]float64{
	1, 2, 5, 10, 20, 35, 50, 75, 100, 150, 250, 400, 600,
	1000, 1500, 2500, 4000, 6000, 10000, 15000, 20000, 30000, 60000,
}

type obsHistogram struct {
	Buckets [24]uint64
	Count   uint64
	SumMs   float64
	MaxMs   float64
}

func (h *obsHistogram) observe(ms float64) {
	if ms < 0 || math.IsNaN(ms) || math.IsInf(ms, 0) {
		ms = 0
	}
	h.Count++
	h.SumMs += ms
	if ms > h.MaxMs {
		h.MaxMs = ms
	}
	idx := len(obsHistBounds)
	for i, b := range obsHistBounds {
		if ms <= b {
			idx = i
			break
		}
	}
	h.Buckets[idx]++
}

func (h *obsHistogram) avg() float64 {
	if h.Count == 0 {
		return 0
	}
	return math.Round((h.SumMs/float64(h.Count))*10) / 10
}

func (h *obsHistogram) percentile(p float64) float64 {
	if h.Count == 0 {
		return 0
	}
	target := uint64(math.Ceil(float64(h.Count) * p / 100.0))
	if target == 0 {
		target = 1
	}
	var cum uint64
	var prevBound float64
	for i, c := range h.Buckets {
		if c == 0 {
			if i < len(obsHistBounds) {
				prevBound = obsHistBounds[i]
			}
			continue
		}
		if cum+c >= target {
			var upper float64
			if i < len(obsHistBounds) {
				upper = obsHistBounds[i]
			} else {
				upper = h.MaxMs
				if upper < prevBound {
					upper = prevBound
				}
			}
			// Linear interpolation inside bucket, capped at actual MaxMs
			frac := float64(target-cum) / float64(c)
			val := prevBound + frac*(upper-prevBound)
			if val > h.MaxMs && h.MaxMs > 0 {
				val = h.MaxMs
			}
			return math.Round(val*10) / 10
		}
		cum += c
		if i < len(obsHistBounds) {
			prevBound = obsHistBounds[i]
		}
	}
	return math.Round(h.MaxMs*10) / 10
}

// --- Distributed Tracing & Spans ---

type ObsSpan struct {
	Name       string  `json:"name"`
	Category   string  `json:"category"` // "db" | "cache" | "search" | "upstream" | "safety" | "http"
	Detail     string  `json:"detail,omitempty"`
	StartMs    float64 `json:"startMs"`
	DurationMs float64 `json:"durationMs"`
	Status     string  `json:"status"` // "ok" | "error" | "hit" | "miss" | "stale" | "failover"
}

type ObsTrace struct {
	TraceID    string    `json:"traceId"`
	Ts         int64     `json:"ts"`
	Method     string    `json:"method"`
	Route      string    `json:"route"`
	Path       string    `json:"path"`
	Status     int       `json:"status"`
	DurationMs float64   `json:"durationMs"`
	BytesOut   int64     `json:"bytesOut"`
	ClientType string    `json:"clientType"` // "human" | "bot" | "admin"
	IPMasked   string    `json:"ipMasked"`
	Country    string    `json:"country"`
	Device     string    `json:"device"`
	UAShort    string    `json:"uaShort"`
	Error      string    `json:"error,omitempty"`
	Spans      []ObsSpan `json:"spans"`
}

type obsTraceCtxKey struct{}

type obsActiveTrace struct {
	traceID string
	started time.Time
	mu      sync.Mutex
	spans   []ObsSpan
}

func (t *obsActiveTrace) addSpan(sp ObsSpan) {
	if t == nil {
		return
	}
	t.mu.Lock()
	if len(t.spans) < 24 {
		t.spans = append(t.spans, sp)
	}
	t.mu.Unlock()
}

// startObsSpan records a sub-operation span onto the request's active trace (zero cost if untraced).
func startObsSpan(ctx context.Context, name, category, detail string) func(status string, err error) {
	at, _ := ctx.Value(obsTraceCtxKey{}).(*obsActiveTrace)
	if at == nil {
		return func(string, error) {}
	}
	t0 := time.Now()
	offsetMs := float64(t0.Sub(at.started).Microseconds()) / 1000.0
	return func(status string, err error) {
		durMs := float64(time.Since(t0).Microseconds()) / 1000.0
		if status == "" {
			if err != nil {
				status = "error"
			} else {
				status = "ok"
			}
		}
		d := detail
		if err != nil {
			emsg := cut(err.Error(), 80)
			if d != "" {
				d += " · " + emsg
			} else {
				d = emsg
			}
		}
		at.addSpan(ObsSpan{
			Name:       name,
			Category:   category,
			Detail:     cut(d, 120),
			StartMs:    math.Round(offsetMs*10) / 10,
			DurationMs: math.Round(durMs*10) / 10,
			Status:     status,
		})
	}
}

func obsTraceIDFromCtx(ctx context.Context) string {
	if at, ok := ctx.Value(obsTraceCtxKey{}).(*obsActiveTrace); ok && at != nil {
		return at.traceID
	}
	return ""
}

// --- Structured Logs ---

type ObsLog struct {
	ID      uint64         `json:"id"`
	Ts      int64          `json:"ts"`
	Level   string         `json:"level"`  // "INFO" | "WARN" | "ERROR" | "AUDIT"
	Source  string         `json:"source"` // "http" | "search" | "crawler" | "delta" | "rank" | "safety" | "provider" | "client" | "system"
	TraceID string         `json:"traceId,omitempty"`
	Message string         `json:"message"`
	Meta    map[string]any `json:"meta,omitempty"`
}

// --- Visitors, Time Buckets, Route & Provider Metrics ---

type obsVisitor struct {
	lastSeen  int64 // unix sec
	firstSeen int64
	path      string
	pageGroup string
	device    string // "mobile" | "desktop" | "tablet" | "bot"
	lang      string // "vi" | "en" | "zh"
	country   string
	referrer  string
	loggedIn  bool
	isBot     bool
	beaconed  bool
	ipMasked  string
}

type obsTimeBucket struct {
	Ts            int64 // unix minute (for 60m ring) or unix hour (for 24h ring)
	Pageviews     uint64
	APIRequests   uint64
	BotRequests   uint64
	ChapterReads  uint64
	BookOpens     uint64
	Searches      uint64
	Translations  uint64
	Errors4xx     uint64
	Errors5xx     uint64
	RateLimited   uint64
	SafetyBlocked uint64
	BytesOut      uint64
	Hist          obsHistogram
	UniqueSet     map[string]struct{} // only used for hour buckets (capped 10,000)
	UniqueCount   uint64              // hydrated from DB or len(UniqueSet)
}

type obsRouteMetric struct {
	Route      string
	Requests   uint64
	Status2xx  uint64
	Status3xx  uint64
	Status4xx  uint64
	Status429  uint64
	Status451  uint64
	Status5xx  uint64
	BytesOut   uint64
	Satisfied  uint64 // <= 200ms (Apdex T=200ms)
	Tolerating uint64 // <= 800ms (4T)
	Hist       obsHistogram
	LastAt     int64
}

type obsProviderMetric struct {
	Provider     string
	Requests     uint64
	Success      uint64
	Errors       uint64
	VIP          uint64
	Failovers    uint64
	TOCCalls     uint64
	ChapterCalls uint64
	MetaCalls    uint64
	DeltaCalls   uint64
	Hist         obsHistogram
	LastError    string
	LastErrAt    int64
	LastOkAt     int64
}

type obsNovelHit struct {
	NovelID      int64
	BookOpens    uint64
	ChapterReads uint64
	LastAt       int64
}

type obsSearchHit struct {
	Query       string
	Count       uint64
	ZeroCount   uint64
	TotalSum    uint64
	LatencySum  float64
	LastAt      int64
}

type obsClientErr struct {
	Key     string
	Message string
	Page    string
	Device  string
	Count   uint64
	LastAt  int64
}

type obsSysSample struct {
	Ts           int64   `json:"ts"`
	CPUPct       float64 `json:"cpuPct"`
	HeapMB       float64 `json:"heapMb"`
	ContainerMB  float64 `json:"containerMb"`
	Goroutines   int     `json:"goroutines"`
	DBOpenConns  int     `json:"dbOpenConns"`
	ReqPerMin    uint64  `json:"reqPerMin"`
	OnlineNow    int     `json:"onlineNow"`
}

type obsCacheStats struct {
	HomeHits     atomic.Uint64
	HomeStale    atomic.Uint64
	HomeMisses   atomic.Uint64
	BooksHits    atomic.Uint64
	BooksStale   atomic.Uint64
	BooksMisses  atomic.Uint64
	StatsHits    atomic.Uint64
	StatsStale   atomic.Uint64
	StatsMisses  atomic.Uint64
	FTSHits      atomic.Uint64
	FTSMisses    atomic.Uint64
	TOCHits      atomic.Uint64
	TOCMisses    atomic.Uint64
}

type obsRateLimitStats struct {
	mu          sync.Mutex
	totalHit    uint64
	totalDenied uint64
	byKey       map[string]uint64
	topIPs      map[string]uint64
}

type obsRUMStats struct {
	LCPMobile  obsHistogram
	LCPDesktop obsHistogram
	FCPMobile  obsHistogram
	FCPDesktop obsHistogram
	CLSMobile  obsHistogram // stored as CLS * 1000
	CLSDesktop obsHistogram
	TTFBMobile obsHistogram
	TTFBDesk   obsHistogram
	INPMobile  obsHistogram
	INPDesktop obsHistogram
}

type obsDBSnapshot struct {
	fetchedAt        time.Time
	usersTotal       int64
	usersGoogle      int64
	sessionsActive   int64
	dauUsers         int64
	wauUsers         int64
	mauUsers         int64
	shelfSavedTotal  int64
	historyTotal     int64
	novelsTotal      int64
	novelsMultiSrc   int64
	novelsCompleted  int64
	sourcesTotal     int64
	tocChaptersTotal int64
	externalRanks    int64
	takedownPending  int64
	takedownOldestHr float64
	feedbackNew      int64
	compliance       map[string]int64
	providerDBCounts map[string]map[string]int64
	topReadNovelsDB  []map[string]any
	crawlJobs        []map[string]any
}

const (
	obsTraceRingSize  = 300
	obsLogRingSize    = 500
	obsSysRingSize    = 60
	obsMaxVisitors    = 50000
	obsMaxTopNovels   = 1000
	obsMaxTopSearches = 1000
	obsMaxReferrers   = 256
	obsMaxClientErrs  = 100
)

type observabilityEngine struct {
	mu             sync.RWMutex
	bootNonce      uint32
	traceSeq       atomic.Uint64
	logSeq         atomic.Uint64
	sampleSeq      atomic.Uint64
	dayKey         string

	// Counters since process boot
	totalRequests   atomic.Uint64
	totalPageviews  atomic.Uint64
	totalChapters   atomic.Uint64
	totalSearches   atomic.Uint64
	totalTranslates atomic.Uint64
	totalErrors5xx  atomic.Uint64
	totalErrors4xx  atomic.Uint64
	totalBytesOut   atomic.Uint64
	activeInFlight  atomic.Int64
	peakInFlight    atomic.Int64

	// Ring buffers
	minuteRing [60]obsTimeBucket
	hourRing   [24]obsTimeBucket
	traces     [obsTraceRingSize]ObsTrace
	traceHead  int
	traceCount int

	logs      [obsLogRingSize]ObsLog
	logHead   int
	logCount  int

	sysRing  [obsSysRingSize]obsSysSample
	sysHead  int
	sysCount int

	// Live presence & breakdowns
	visitors       map[string]*obsVisitor
	ipHashToBeacon map[string]string
	lastPruneSec   int64
	routes       map[string]*obsRouteMetric
	providers    map[string]*obsProviderMetric
	topNovels    map[int64]*obsNovelHit
	topSearches  map[string]*obsSearchHit
	topReferrers map[string]uint64
	clientErrors map[string]*obsClientErr
	rum          obsRUMStats

	// OS CPU / container sampler state
	cpuSampleMu   sync.Mutex
	lastCPUPct    float64
	lastProcCPU   float64
	lastHostTotal uint64
	lastHostIdle  uint64
	lastRusageNS  int64
	lastRusageAt  time.Time
	load1         float64
	load5         float64
	load15        float64
	hostMemTotal    uint64
	hostMemAvail    uint64
	cgroupMemUsed   uint64
	cgroupFileCache uint64
	cgroupMemMax    uint64
	openFDs       int
	maxFDs        uint64

	// Cached DB analytics snapshot (60s TTL so admin refreshes stay <3ms!)
	dbSnapMu sync.Mutex
	dbSnap   obsDBSnapshot

	// Sub-trackers
	caches obsCacheStats
	rl     obsRateLimitStats
}

var obs = newObservabilityEngine()

func newObservabilityEngine() *observabilityEngine {
	e := &observabilityEngine{
		bootNonce:    uint32(time.Now().UnixNano() & 0xffffffff),
		dayKey:         time.Now().Format("2006-01-02"),
		visitors:       make(map[string]*obsVisitor, 256),
		ipHashToBeacon: make(map[string]string, 256),
		routes:         make(map[string]*obsRouteMetric, 24),
		providers:    make(map[string]*obsProviderMetric, 24),
		topNovels:    make(map[int64]*obsNovelHit, 128),
		topSearches:  make(map[string]*obsSearchHit, 128),
		topReferrers: make(map[string]uint64, 64),
		clientErrors: make(map[string]*obsClientErr, 32),
		rl: obsRateLimitStats{
			byKey:  make(map[string]uint64, 16),
			topIPs: make(map[string]uint64, 64),
		},
	}
	return e
}

var obsInitOnce sync.Once

// initObservability wires log tapping, loads recent hourly stats from DB, and starts lightweight background samplers.
func initObservability(ctx context.Context, db *sql.DB) {
	obsInitOnce.Do(func() {
		log.SetOutput(io.MultiWriter(os.Stderr, &obsLogWriter{}))
		obs.sampleSystemStats(db)
	})
	if db != nil {
		if err := ensureObservabilitySchema(ctx, db); err != nil {
			log.Printf("[Observability] schema warning: %v", err)
		} else {
			loadRecentObservabilityFromDB(ctx, db)
		}
		go obs.backgroundLoop(ctx, db)
	}
}

func ensureObservabilitySchema(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return nil
	}
	if isSQLite() {
		sqliteWriteMu.Lock()
		defer sqliteWriteMu.Unlock()
		_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS obs_hourly_stats (
			hour_ts INTEGER PRIMARY KEY,
			pageviews INTEGER NOT NULL DEFAULT 0,
			unique_visitors INTEGER NOT NULL DEFAULT 0,
			api_requests INTEGER NOT NULL DEFAULT 0,
			bot_requests INTEGER NOT NULL DEFAULT 0,
			chapter_reads INTEGER NOT NULL DEFAULT 0,
			book_opens INTEGER NOT NULL DEFAULT 0,
			searches INTEGER NOT NULL DEFAULT 0,
			translations INTEGER NOT NULL DEFAULT 0,
			errors_4xx INTEGER NOT NULL DEFAULT 0,
			errors_5xx INTEGER NOT NULL DEFAULT 0,
			rate_limited INTEGER NOT NULL DEFAULT 0,
			safety_blocked INTEGER NOT NULL DEFAULT 0,
			bytes_out INTEGER NOT NULL DEFAULT 0,
			avg_latency_ms REAL NOT NULL DEFAULT 0,
			p95_latency_ms REAL NOT NULL DEFAULT 0,
			updated_at INTEGER NOT NULL DEFAULT 0
		)`)
		return err
	}
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS obs_hourly_stats (
		hour_ts BIGINT PRIMARY KEY,
		pageviews BIGINT NOT NULL DEFAULT 0,
		unique_visitors BIGINT NOT NULL DEFAULT 0,
		api_requests BIGINT NOT NULL DEFAULT 0,
		bot_requests BIGINT NOT NULL DEFAULT 0,
		chapter_reads BIGINT NOT NULL DEFAULT 0,
		book_opens BIGINT NOT NULL DEFAULT 0,
		searches BIGINT NOT NULL DEFAULT 0,
		translations BIGINT NOT NULL DEFAULT 0,
		errors_4xx BIGINT NOT NULL DEFAULT 0,
		errors_5xx BIGINT NOT NULL DEFAULT 0,
		rate_limited BIGINT NOT NULL DEFAULT 0,
		safety_blocked BIGINT NOT NULL DEFAULT 0,
		bytes_out BIGINT NOT NULL DEFAULT 0,
		avg_latency_ms DOUBLE NOT NULL DEFAULT 0,
		p95_latency_ms DOUBLE NOT NULL DEFAULT 0,
		updated_at BIGINT NOT NULL DEFAULT 0
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func loadRecentObservabilityFromDB(ctx context.Context, db *sql.DB) {
	if db == nil {
		return
	}
	cutoff := time.Now().Truncate(time.Hour).Add(-23 * time.Hour).Unix()
	rs, err := db.QueryContext(ctx, `
		SELECT hour_ts, pageviews, unique_visitors, api_requests, bot_requests,
		       chapter_reads, book_opens, searches, translations,
		       errors_4xx, errors_5xx, rate_limited, safety_blocked, bytes_out,
		       avg_latency_ms, p95_latency_ms
		FROM obs_hourly_stats
		WHERE hour_ts >= ?
		ORDER BY hour_ts ASC`, cutoff)
	if err != nil {
		return
	}
	defer rs.Close()

	obs.mu.Lock()
	defer obs.mu.Unlock()
	for rs.Next() {
		var b obsTimeBucket
		var avgMs, p95Ms float64
		if rs.Scan(&b.Ts, &b.Pageviews, &b.UniqueCount, &b.APIRequests, &b.BotRequests,
			&b.ChapterReads, &b.BookOpens, &b.Searches, &b.Translations,
			&b.Errors4xx, &b.Errors5xx, &b.RateLimited, &b.SafetyBlocked, &b.BytesOut,
			&avgMs, &p95Ms) != nil {
			continue
		}
		if b.APIRequests > 0 && avgMs > 0 {
			b.Hist.Count = b.APIRequests
			b.Hist.SumMs = avgMs * float64(b.APIRequests)
			b.Hist.MaxMs = p95Ms
		}
		slot := int((b.Ts / 3600) % 24)
		if slot < 0 {
			slot += 24
		}
		if obs.hourRing[slot].Ts < b.Ts {
			obs.hourRing[slot] = b
		}
	}
}

func flushObservabilityToDB(db *sql.DB) {
	if db == nil {
		return
	}
	// Snapshot up to 24 active hour buckets without holding obs.mu during SQLite write
	type hourSnap struct {
		ts            int64
		pageviews     uint64
		unique        uint64
		apiReqs       uint64
		botReqs       uint64
		chapterReads  uint64
		bookOpens     uint64
		searches      uint64
		translations  uint64
		err4xx        uint64
		err5xx        uint64
		rateLimited   uint64
		safetyBlocked uint64
		bytesOut      uint64
		avgMs         float64
		p95Ms         float64
	}
	var snaps []hourSnap
	nowHour := time.Now().Truncate(time.Hour).Unix()
	obs.mu.RLock()
	for i := range obs.hourRing {
		b := &obs.hourRing[i]
		if b.Ts <= 0 || nowHour-b.Ts > 26*3600 {
			continue
		}
		if b.APIRequests == 0 && b.Pageviews == 0 && b.Translations == 0 {
			continue
		}
		uniq := b.UniqueCount
		if uint64(len(b.UniqueSet)) > uniq {
			uniq = uint64(len(b.UniqueSet))
		}
		snaps = append(snaps, hourSnap{
			ts:            b.Ts,
			pageviews:     b.Pageviews,
			unique:        uniq,
			apiReqs:       b.APIRequests,
			botReqs:       b.BotRequests,
			chapterReads:  b.ChapterReads,
			bookOpens:     b.BookOpens,
			searches:      b.Searches,
			translations:  b.Translations,
			err4xx:        b.Errors4xx,
			err5xx:        b.Errors5xx,
			rateLimited:   b.RateLimited,
			safetyBlocked: b.SafetyBlocked,
			bytesOut:      b.BytesOut,
			avgMs:         b.Hist.avg(),
			p95Ms:         b.Hist.percentile(95),
		})
	}
	obs.mu.RUnlock()
	if len(snaps) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if isSQLite() {
		sqliteWriteMu.Lock()
		defer sqliteWriteMu.Unlock()
	}
	q := `INSERT INTO obs_hourly_stats(
		hour_ts, pageviews, unique_visitors, api_requests, bot_requests,
		chapter_reads, book_opens, searches, translations,
		errors_4xx, errors_5xx, rate_limited, safety_blocked, bytes_out,
		avg_latency_ms, p95_latency_ms, updated_at
	) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
	ON CONFLICT(hour_ts) DO UPDATE SET
		pageviews = MAX(obs_hourly_stats.pageviews, excluded.pageviews),
		unique_visitors = MAX(obs_hourly_stats.unique_visitors, excluded.unique_visitors),
		api_requests = MAX(obs_hourly_stats.api_requests, excluded.api_requests),
		bot_requests = MAX(obs_hourly_stats.bot_requests, excluded.bot_requests),
		chapter_reads = MAX(obs_hourly_stats.chapter_reads, excluded.chapter_reads),
		book_opens = MAX(obs_hourly_stats.book_opens, excluded.book_opens),
		searches = MAX(obs_hourly_stats.searches, excluded.searches),
		translations = MAX(obs_hourly_stats.translations, excluded.translations),
		errors_4xx = MAX(obs_hourly_stats.errors_4xx, excluded.errors_4xx),
		errors_5xx = MAX(obs_hourly_stats.errors_5xx, excluded.errors_5xx),
		rate_limited = MAX(obs_hourly_stats.rate_limited, excluded.rate_limited),
		safety_blocked = MAX(obs_hourly_stats.safety_blocked, excluded.safety_blocked),
		bytes_out = MAX(obs_hourly_stats.bytes_out, excluded.bytes_out),
		avg_latency_ms = excluded.avg_latency_ms,
		p95_latency_ms = excluded.p95_latency_ms,
		updated_at = excluded.updated_at`
	if !isSQLite() {
		q = `INSERT INTO obs_hourly_stats(
			hour_ts, pageviews, unique_visitors, api_requests, bot_requests,
			chapter_reads, book_opens, searches, translations,
			errors_4xx, errors_5xx, rate_limited, safety_blocked, bytes_out,
			avg_latency_ms, p95_latency_ms, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON DUPLICATE KEY UPDATE
			pageviews = GREATEST(pageviews, VALUES(pageviews)),
			unique_visitors = GREATEST(unique_visitors, VALUES(unique_visitors)),
			api_requests = GREATEST(api_requests, VALUES(api_requests)),
			bot_requests = GREATEST(bot_requests, VALUES(bot_requests)),
			chapter_reads = GREATEST(chapter_reads, VALUES(chapter_reads)),
			book_opens = GREATEST(book_opens, VALUES(book_opens)),
			searches = GREATEST(searches, VALUES(searches)),
			translations = GREATEST(translations, VALUES(translations)),
			errors_4xx = GREATEST(errors_4xx, VALUES(errors_4xx)),
			errors_5xx = GREATEST(errors_5xx, VALUES(errors_5xx)),
			rate_limited = GREATEST(rate_limited, VALUES(rate_limited)),
			safety_blocked = GREATEST(safety_blocked, VALUES(safety_blocked)),
			bytes_out = GREATEST(bytes_out, VALUES(bytes_out)),
			avg_latency_ms = VALUES(avg_latency_ms),
			p95_latency_ms = VALUES(p95_latency_ms),
			updated_at = VALUES(updated_at)`
	}
	tsNow := now()
	for _, s := range snaps {
		_, _ = db.ExecContext(ctx, q,
			s.ts, s.pageviews, s.unique, s.apiReqs, s.botReqs,
			s.chapterReads, s.bookOpens, s.searches, s.translations,
			s.err4xx, s.err5xx, s.rateLimited, s.safetyBlocked, s.bytesOut,
			s.avgMs, s.p95Ms, tsNow)
	}
	// Prune hourly rows older than 90 days to keep table permanently < 250 KB
	cutoff90 := time.Now().Add(-90 * 24 * time.Hour).Unix()
	_, _ = db.ExecContext(ctx, "DELETE FROM obs_hourly_stats WHERE hour_ts < ?", cutoff90)
}

func (e *observabilityEngine) backgroundLoop(ctx context.Context, db *sql.DB) {
	sampleTick := time.NewTicker(10 * time.Second)
	sysRingTick := time.NewTicker(60 * time.Second)
	flushTick := time.NewTicker(5 * time.Minute)
	defer sampleTick.Stop()
	defer sysRingTick.Stop()
	defer flushTick.Stop()

	for {
		select {
		case <-ctx.Done():
			flushObservabilityToDB(db)
			return
		case <-sampleTick.C:
			e.sampleSystemStats(db)
		case <-sysRingTick.C:
			e.recordSysRingSample(db)
			e.pruneStaleState()
		case <-flushTick.C:
			flushObservabilityToDB(db)
		}
	}
}

// --- Lightweight OS & Container Telemetry (/proc + cgroup v2/v1 + Getrusage fallback) ---

func (e *observabilityEngine) sampleSystemStats(db *sql.DB) {
	e.cpuSampleMu.Lock()
	defer e.cpuSampleMu.Unlock()

	// 1. Process CPU % via syscall.Getrusage (works on BOTH Linux EC2 & macOS!)
	var ru syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &ru) == nil {
		procNS := int64(ru.Utime.Sec)*1e9 + int64(ru.Utime.Usec)*1000 +
			int64(ru.Stime.Sec)*1e9 + int64(ru.Stime.Usec)*1000
		nowT := time.Now()
		if !e.lastRusageAt.IsZero() {
			wallNS := nowT.Sub(e.lastRusageAt).Nanoseconds()
			if wallNS > 0 && procNS >= e.lastRusageNS {
				pct := (float64(procNS-e.lastRusageNS) / float64(wallNS)) * 100.0 / float64(max(1, runtime.NumCPU()))
				if pct < 0 {
					pct = 0
				}
				if pct > 100 {
					pct = 100
				}
				e.lastProcCPU = math.Round(pct*10) / 10
			}
		}
		e.lastRusageNS = procNS
		e.lastRusageAt = nowT
	}

	// 2. Host CPU % from /proc/stat (Linux)
	if raw, err := os.ReadFile("/proc/stat"); err == nil {
		if line, _, ok := strings.Cut(string(raw), "\n"); ok && strings.HasPrefix(line, "cpu ") {
			fields := strings.Fields(line)[1:]
			var total, idle uint64
			for i, f := range fields {
				v, _ := strconv.ParseUint(f, 10, 64)
				total += v
				if i == 3 || i == 4 { // idle + iowait
					idle += v
				}
			}
			if e.lastHostTotal > 0 && total > e.lastHostTotal {
				dt := total - e.lastHostTotal
				di := idle - e.lastHostIdle
				if dt > 0 && dt >= di {
					e.lastCPUPct = math.Round((float64(dt-di)/float64(dt)*100.0)*10) / 10
				}
			}
			e.lastHostTotal = total
			e.lastHostIdle = idle
		}
	} else {
		e.lastCPUPct = e.lastProcCPU
	}

	// 3. Load average from /proc/loadavg (Linux)
	if raw, err := os.ReadFile("/proc/loadavg"); err == nil {
		fields := strings.Fields(string(raw))
		if len(fields) >= 3 {
			e.load1, _ = strconv.ParseFloat(fields[0], 64)
			e.load5, _ = strconv.ParseFloat(fields[1], 64)
			e.load15, _ = strconv.ParseFloat(fields[2], 64)
		}
	}

	// 4. Host memory from /proc/meminfo (Linux)
	if raw, err := os.ReadFile("/proc/meminfo"); err == nil {
		for line := range strings.SplitSeq(string(raw), "\n") {
			if strings.HasPrefix(line, "MemTotal:") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					v, _ := strconv.ParseUint(fields[1], 10, 64)
					e.hostMemTotal = v * 1024
				}
			} else if strings.HasPrefix(line, "MemAvailable:") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					v, _ := strconv.ParseUint(fields[1], 10, 64)
					e.hostMemAvail = v * 1024
				}
			}
		}
	}

	// 5. Docker container cgroup v2 (or v1 fallback) working-set memory (matches `docker stats`:
	//    memory.current - inactive_file so SQLite's reclaimable OS mmap page cache never triggers false RAM alerts!)
	var rawCGUsed, inactiveFile, fileCache uint64
	if raw, err := os.ReadFile("/sys/fs/cgroup/memory.current"); err == nil {
		rawCGUsed, _ = strconv.ParseUint(strings.TrimSpace(string(raw)), 10, 64)
		if statRaw, serr := os.ReadFile("/sys/fs/cgroup/memory.stat"); serr == nil {
			for line := range strings.SplitSeq(string(statRaw), "\n") {
				if k, v, ok := strings.Cut(line, " "); ok {
					switch k {
					case "inactive_file":
						inactiveFile, _ = strconv.ParseUint(strings.TrimSpace(v), 10, 64)
					case "file":
						fileCache, _ = strconv.ParseUint(strings.TrimSpace(v), 10, 64)
					}
				}
			}
		}
	} else if raw, err := os.ReadFile("/sys/fs/cgroup/memory/memory.usage_in_bytes"); err == nil {
		rawCGUsed, _ = strconv.ParseUint(strings.TrimSpace(string(raw)), 10, 64)
		if statRaw, serr := os.ReadFile("/sys/fs/cgroup/memory/memory.stat"); serr == nil {
			for line := range strings.SplitSeq(string(statRaw), "\n") {
				if k, v, ok := strings.Cut(line, " "); ok {
					switch k {
					case "total_inactive_file":
						inactiveFile, _ = strconv.ParseUint(strings.TrimSpace(v), 10, 64)
					case "cache":
						fileCache, _ = strconv.ParseUint(strings.TrimSpace(v), 10, 64)
					}
				}
			}
		}
	}
	if rawCGUsed > inactiveFile {
		e.cgroupMemUsed = rawCGUsed - inactiveFile
	} else {
		e.cgroupMemUsed = rawCGUsed
	}
	e.cgroupFileCache = fileCache
	if raw, err := os.ReadFile("/sys/fs/cgroup/memory.max"); err == nil {
		s := strings.TrimSpace(string(raw))
		if s != "max" {
			e.cgroupMemMax, _ = strconv.ParseUint(s, 10, 64)
		}
	} else if raw, err := os.ReadFile("/sys/fs/cgroup/memory/memory.limit_in_bytes"); err == nil {
		v, _ := strconv.ParseUint(strings.TrimSpace(string(raw)), 10, 64)
		if v > 0 && v < (1<<60) {
			e.cgroupMemMax = v
		}
	}

	// 6. Open file descriptors (/proc/self/fd + RLIMIT_NOFILE)
	if entries, err := os.ReadDir("/proc/self/fd"); err == nil {
		e.openFDs = len(entries)
	}
	var rl syscall.Rlimit
	if syscall.Getrlimit(syscall.RLIMIT_NOFILE, &rl) == nil {
		e.maxFDs = rl.Cur
	}
}

func (e *observabilityEngine) recordSysRingSample(db *sql.DB) {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	dbOpen := 0
	if db != nil {
		dbOpen = db.Stats().OpenConnections
	}
	e.cpuSampleMu.Lock()
	cpuPct := e.lastCPUPct
	cgMB := float64(e.cgroupMemUsed) / (1024 * 1024)
	e.cpuSampleMu.Unlock()
	if cgMB <= 0 {
		cgMB = float64(mem.Sys) / (1024 * 1024)
	}

	nowSec := time.Now().Unix()
	prevMin := (nowSec/60 - 1) * 60
	var reqMin uint64
	onlineNow := 0

	e.mu.Lock()
	slot := int((prevMin / 60) % 60)
	if slot < 0 {
		slot += 60
	}
	if e.minuteRing[slot].Ts == prevMin {
		reqMin = e.minuteRing[slot].APIRequests
	}
	for _, v := range e.visitors {
		if !v.isBot && nowSec-v.lastSeen <= 120 {
			onlineNow++
		}
	}
	e.sysRing[e.sysHead] = obsSysSample{
		Ts:          nowSec * 1000,
		CPUPct:      cpuPct,
		HeapMB:      math.Round((float64(mem.HeapAlloc)/(1024*1024))*10) / 10,
		ContainerMB: math.Round(cgMB*10) / 10,
		Goroutines:  runtime.NumGoroutine(),
		DBOpenConns: dbOpen,
		ReqPerMin:   reqMin,
		OnlineNow:   onlineNow,
	}
	e.sysHead = (e.sysHead + 1) % obsSysRingSize
	if e.sysCount < obsSysRingSize {
		e.sysCount++
	}
	e.mu.Unlock()
}

func (e *observabilityEngine) pruneStaleState() {
	nowSec := time.Now().Unix()
	today := time.Now().Format("2006-01-02")
	e.mu.Lock()
	defer e.mu.Unlock()

	for k, v := range e.visitors {
		if nowSec-v.lastSeen > 1800 {
			delete(e.visitors, k)
		}
	}
	for pk, bk := range e.ipHashToBeacon {
		if e.visitors[bk] == nil {
			delete(e.ipHashToBeacon, pk)
		}
	}
	// Daily rollover of 24h top-K maps so hot lists stay fresh without unbounded RAM growth
	if e.dayKey != today {
		e.dayKey = today
		// Soft decay: keep top entries scaled down 50% instead of wiping abruptly at midnight
		for id, hit := range e.topNovels {
			hit.BookOpens /= 2
			hit.ChapterReads /= 2
			if hit.BookOpens == 0 && hit.ChapterReads == 0 {
				delete(e.topNovels, id)
			}
		}
		for q, sh := range e.topSearches {
			sh.Count /= 2
			sh.ZeroCount /= 2
			sh.TotalSum /= 2
			sh.LatencySum /= 2
			if sh.Count == 0 {
				delete(e.topSearches, q)
			}
		}
		for ref, c := range e.topReferrers {
			if c/2 == 0 {
				delete(e.topReferrers, ref)
			} else {
				e.topReferrers[ref] = c / 2
			}
		}
	}
	e.lastPruneSec = nowSec
}

// --- Log Tap (hooks Go stdlib log.Printf -> structured ring buffer) ---

type obsLogWriter struct{}

func (w *obsLogWriter) Write(p []byte) (int, error) {
	line := strings.TrimSpace(string(p))
	if line == "" {
		return len(p), nil
	}
	// Strip standard Go log timestamp prefix "2026/12/31 22:00:00 "
	if len(line) > 20 && line[4] == '/' && line[7] == '/' && line[10] == ' ' {
		line = strings.TrimSpace(line[20:])
	}
	level := "INFO"
	low := strings.ToLower(line)
	if strings.Contains(low, "error") || strings.Contains(low, "failed") || strings.Contains(low, "panic") || strings.Contains(low, "fatal") {
		level = "ERROR"
	} else if strings.Contains(low, "warn") || strings.Contains(low, "timeout") || strings.Contains(low, "aborted") || strings.Contains(low, "blocked") {
		level = "WARN"
	}
	source := "system"
	switch {
	case strings.Contains(line, "[DeltaSync]"):
		source = "delta"
	case strings.Contains(line, "[RankSeeder]") || strings.Contains(line, "[RankingEngine]"):
		source = "rank"
	case strings.Contains(line, "[SearchMeta]") || strings.Contains(low, "fts"):
		source = "search"
	case strings.Contains(low, "crawl") || strings.Contains(low, "ttshu8") || strings.Contains(low, "ihuaben") || strings.Contains(low, "hjwzw"):
		source = "crawler"
	case strings.Contains(low, "safety") || strings.Contains(low, "compliance") || strings.Contains(low, "takedown") || strings.Contains(low, "blacklist"):
		source = "safety"
	}
	obs.pushLog(level, source, "", line, nil)
	return len(p), nil
}

func (e *observabilityEngine) pushLog(level, source, traceID, msg string, meta map[string]any) {
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return
	}
	id := e.logSeq.Add(1)
	entry := ObsLog{
		ID:      id,
		Ts:      time.Now().UnixMilli(),
		Level:   level,
		Source:  source,
		TraceID: traceID,
		Message: cut(msg, 320),
		Meta:    meta,
	}
	e.mu.Lock()
	e.logs[e.logHead] = entry
	e.logHead = (e.logHead + 1) % obsLogRingSize
	if e.logCount < obsLogRingSize {
		e.logCount++
	}
	e.mu.Unlock()
}

// --- Privacy & Classification Helpers ---

func maskIP(ip string) string {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return "unknown"
	}
	if strings.Contains(ip, ":") {
		parts := strings.Split(ip, ":")
		if len(parts) >= 3 {
			return parts[0] + ":" + parts[1] + ":" + parts[2] + "::*"
		}
		return "ipv6:*"
	}
	parts := strings.Split(ip, ".")
	if len(parts) == 4 {
		return parts[0] + "." + parts[1] + ".x.x"
	}
	return "masked"
}

func visitorHash(salt, raw string) string {
	sum := sha256.Sum256([]byte(salt + "|" + raw))
	return hex.EncodeToString(sum[:8])
}

func classifyUA(ua string) (isBot bool, device string, shortUA string) {
	low := strings.ToLower(ua)
	if low == "" {
		return true, "bot", "Empty UA"
	}
	for _, b := range []string{
		"googlebot", "bingbot", "yandex", "baiduspider", "duckduckbot", "slurp",
		"ahrefsbot", "semrushbot", "mj12bot", "dotbot", "petalbot", "bytespider",
		"gptbot", "claudebot", "anthropic", "ccbot", "facebookexternalhit", "twitterbot",
		"telegrambot", "discordbot", "curl/", "wget/", "python-requests", "python-urllib",
		"go-http-client", "okhttp", "axios/", "node-fetch", "scrapy", "headlesschrome",
		"lighthouse", "uptimerobot", "pingdom", "datadog", "statuscake", "bot/", "spider", "crawler",
	} {
		if strings.Contains(low, b) {
			name := b
			name = strings.TrimRight(name, "/")
			return true, "bot", name
		}
	}
	device = "desktop"
	if strings.Contains(low, "ipad") || strings.Contains(low, "tablet") {
		device = "tablet"
	} else if strings.Contains(low, "mobile") || strings.Contains(low, "iphone") || strings.Contains(low, "android") {
		device = "mobile"
	}
	switch {
	case strings.Contains(low, "edg/"):
		shortUA = "Edge"
	case strings.Contains(low, "crios") || (strings.Contains(low, "chrome/") && !strings.Contains(low, "edg")):
		shortUA = "Chrome"
	case strings.Contains(low, "firefox/") || strings.Contains(low, "fxios"):
		shortUA = "Firefox"
	case strings.Contains(low, "safari/"):
		shortUA = "Safari"
	default:
		shortUA = "Browser"
	}
	switch {
	case strings.Contains(low, "iphone") || strings.Contains(low, "ipad"):
		shortUA += " · iOS"
	case strings.Contains(low, "android"):
		shortUA += " · Android"
	case strings.Contains(low, "mac os x"):
		shortUA += " · macOS"
	case strings.Contains(low, "windows"):
		shortUA += " · Windows"
	case strings.Contains(low, "linux"):
		shortUA += " · Linux"
	}
	return false, device, shortUA
}

func extractCountry(r *http.Request) string {
	for _, h := range []string{"CF-IPCountry", "X-Vercel-IP-Country", "CloudFront-Viewer-Country"} {
		if v := strings.ToUpper(strings.TrimSpace(r.Header.Get(h))); len(v) == 2 && v != "XX" && v != "T1" {
			return v
		}
	}
	return "—"
}

func classifyRoute(method, path string, r *http.Request) string {
	switch {
	case path == "/api/home":
		return "GET /api/home"
	case path == "/api/books":
		if r.URL.Query().Get("ids") != "" {
			return "GET /api/books?ids="
		}
		return "GET /api/books"
	case path == "/api/stats":
		return "GET /api/stats"
	case path == "/api/library":
		if strings.TrimSpace(r.URL.Query().Get("q")) != "" {
			return "GET /api/library?q="
		}
		return "GET /api/library"
	case chapterPath.MatchString(path):
		return "GET /api/books/:id/:seq"
	case relatedPath.MatchString(path):
		return "GET /api/books/:id/related"
	case bookPath.MatchString(path):
		if r.URL.Query().Get("fast") == "1" {
			return "GET /api/books/:id?fast=1"
		}
		if r.URL.Query().Get("meta") == "1" {
			return "GET /api/books/:id?meta=1"
		}
		return "GET /api/books/:id"
	case path == "/api/policy":
		return "GET /api/policy"
	case path == "/api/moderation":
		return "GET /api/moderation"
	case strings.HasPrefix(path, "/api/dict/"):
		return "GET /api/dict/*"
	case path == "/api/t":
		return "POST /api/t"
	case path == "/api/health":
		return "GET /api/health"
	case path == "/api/takedown":
		return "POST /api/takedown"
	case path == "/api/feedback":
		return "POST /api/feedback"
	case path == "/api/me" || path == "/api/me/delete" || path == "/api/login" || path == "/api/logout" || path == "/api/register" || path == "/api/google" || path == "/api/shelf":
		return method + " /api/account/*"
	case strings.HasPrefix(path, "/thanhtung"):
		return method + " /thanhtung/*"
	case audioPath.MatchString(path) || coverPath.MatchString(path):
		return "GET /api/gone (410)"
	case strings.HasPrefix(path, "/api/"):
		return method + " /api/other"
	default:
		return "GET /static-spa"
	}
}

func pageGroupFromPath(p string) string {
	switch {
	case p == "" || p == "/":
		return "Trang chủ"
	case strings.HasPrefix(p, "/truyen/") && strings.Contains(p, "/chuong/"):
		return "Đọc chương"
	case strings.HasPrefix(p, "/truyen/"):
		return "Trang truyện"
	case strings.HasPrefix(p, "/tim-kiem"):
		return "Tìm nhanh"
	case strings.HasPrefix(p, "/thu-vien"):
		return "Thư viện"
	case strings.HasPrefix(p, "/bang-xep-hang"):
		return "Bảng xếp hạng"
	case strings.HasPrefix(p, "/tu-truyen"):
		return "Tủ truyện"
	case strings.HasPrefix(p, "/ban-quyen") || strings.HasPrefix(p, "/lien-he"):
		return "Bản quyền & Liên hệ"
	case strings.HasPrefix(p, "/donate"):
		return "Donate"
	case strings.HasPrefix(p, "/gop-y"):
		return "Góp ý"
	case strings.HasPrefix(p, "/dang-nhap") || strings.HasPrefix(p, "/dang-ky") || strings.HasPrefix(p, "/tai-khoan"):
		return "Tài khoản"
	default:
		return "Trang khác"
	}
}

func sanitizeTracePath(r *http.Request) string {
	path := r.URL.Path
	q := r.URL.Query()
	if len(q) == 0 {
		return path
	}
	keep := make([]string, 0, 4)
	for _, k := range []string{"q", "genre", "status", "sort", "page", "fast", "meta", "refresh", "source", "lang"} {
		if v := strings.TrimSpace(q.Get(k)); v != "" {
			keep = append(keep, k+"="+cut(v, 48))
		}
	}
	if len(keep) == 0 {
		return path
	}
	return path + "?" + strings.Join(keep, "&")
}

// --- HTTP Response Wrapper (captures status + real wire bytes with zero extra allocs) ---

type obsResponseWriter struct {
	http.ResponseWriter
	status int
	bytes  int64
}

func (w *obsResponseWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *obsResponseWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += int64(n)
	return n, err
}

func (w *obsResponseWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *obsResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (e *observabilityEngine) nextTraceID() string {
	seq := e.traceSeq.Add(1)
	return fmt.Sprintf("%08x%08x", e.bootNonce, uint32(seq))
}

func (e *observabilityEngine) minuteBucketLocked(nowSec int64) *obsTimeBucket {
	minTs := (nowSec / 60) * 60
	slot := int((minTs / 60) % 60)
	if slot < 0 {
		slot += 60
	}
	b := &e.minuteRing[slot]
	if b.Ts != minTs {
		*b = obsTimeBucket{Ts: minTs}
	}
	return b
}

func (e *observabilityEngine) hourBucketLocked(nowSec int64) *obsTimeBucket {
	hrTs := (nowSec / 3600) * 3600
	slot := int((hrTs / 3600) % 24)
	if slot < 0 {
		slot += 24
	}
	b := &e.hourRing[slot]
	if b.Ts != hrTs {
		*b = obsTimeBucket{Ts: hrTs, UniqueSet: make(map[string]struct{}, 128)}
	}
	if b.UniqueSet == nil {
		b.UniqueSet = make(map[string]struct{}, 128)
	}
	return b
}

// wrapRequest wraps Server.ServeHTTP to record RED metrics, online presence, traces & error logs.
func (e *observabilityEngine) wrapHTTP(w http.ResponseWriter, r *http.Request, next func(http.ResponseWriter, *http.Request)) {
	path := r.URL.Path
	isAdmin := path == "/thanhtung" || strings.HasPrefix(path, "/thanhtung/")
	isHealth := path == "/api/health"
	isBeacon := path == "/api/t"

	traceID := e.nextTraceID()
	w.Header().Set("X-Trace-Id", traceID)

	started := time.Now()
	var at *obsActiveTrace
	// Attach span collector to user-facing API requests (skip static/health/beacon/admin for zero hot overhead)
	if strings.HasPrefix(path, "/api/") && !isHealth && !isBeacon {
		at = &obsActiveTrace{traceID: traceID, started: started}
		r = r.WithContext(context.WithValue(r.Context(), obsTraceCtxKey{}, at))
	}

	cur := e.activeInFlight.Add(1)
	for {
		peak := e.peakInFlight.Load()
		if cur <= peak || e.peakInFlight.CompareAndSwap(peak, cur) {
			break
		}
	}
	defer e.activeInFlight.Add(-1)

	orw := &obsResponseWriter{ResponseWriter: w}
	next(orw, r)

	status := orw.status
	if status == 0 {
		status = http.StatusOK
	}
	dur := time.Since(started)
	durMs := float64(dur.Microseconds()) / 1000.0
	bytesOut := orw.bytes

	if isHealth || isBeacon {
		// Still record minimal route metric for /api/t and /api/health without polluting traffic totals
		e.recordRouteOnly(classifyRoute(r.Method, path, r), status, durMs, bytesOut)
		return
	}

	route := classifyRoute(r.Method, path, r)
	ip := clientIP(r)
	ipMask := maskIP(ip)
	ua := r.UserAgent()
	isBot, device, uaShort := classifyUA(ua)
	country := extractCountry(r)
	hasAuth := strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ")

	e.totalRequests.Add(1)
	e.totalBytesOut.Add(uint64(max(int64(0), bytesOut)))
	if status >= 500 {
		e.totalErrors5xx.Add(1)
	} else if status >= 400 {
		e.totalErrors4xx.Add(1)
	}

	isChapter := route == "GET /api/books/:id/:seq" && status == 200
	isBookOpen := (route == "GET /api/books/:id" || route == "GET /api/books/:id?fast=1") && status == 200
	isSearch := route == "GET /api/library?q=" && status == 200
	if isChapter {
		e.totalChapters.Add(1)
	}
	if isSearch {
		e.totalSearches.Add(1)
	}

	nowSec := started.Unix()
	vKey := visitorHash(e.dayKey, ip+"|"+ua)

	e.mu.Lock()

	// 1. Update per-minute & per-hour ring buckets (skip admin polling so admin doesn't distort user traffic!)
	if !isAdmin {
		mb := e.minuteBucketLocked(nowSec)
		hb := e.hourBucketLocked(nowSec)
		for _, b := range []*obsTimeBucket{mb, hb} {
			b.APIRequests++
			b.BytesOut += uint64(max(int64(0), bytesOut))
			if isBot {
				b.BotRequests++
			}
			if isChapter {
				b.ChapterReads++
			}
			if isBookOpen {
				b.BookOpens++
			}
			if isSearch {
				b.Searches++
			}
			if status >= 500 {
				b.Errors5xx++
			} else if status >= 400 {
				b.Errors4xx++
			}
			if status == http.StatusTooManyRequests {
				b.RateLimited++
			}
			if status == http.StatusUnavailableForLegalReasons {
				b.SafetyBlocked++
			}
			b.Hist.observe(durMs)
		}
		if !isBot && len(hb.UniqueSet) < 10000 {
			hb.UniqueSet[vKey] = struct{}{}
			if uint64(len(hb.UniqueSet)) > hb.UniqueCount {
				hb.UniqueCount = uint64(len(hb.UniqueSet))
			}
		}

		// Update passive API presence (redirect to verified beacon visitor if same browser already beaconed!)
		if bk, ok := e.ipHashToBeacon[vKey]; ok && e.visitors[bk] != nil {
			vKey = bk
		}
		if len(e.visitors) < obsMaxVisitors || e.visitors[vKey] != nil {
			vis := e.visitors[vKey]
			if vis == nil {
				vis = &obsVisitor{firstSeen: nowSec, device: device, lang: "vi", country: country, isBot: isBot, ipMasked: ipMask}
				e.visitors[vKey] = vis
			}
			vis.lastSeen = nowSec
			vis.isBot = isBot
			if hasAuth {
				vis.loggedIn = true
			}
			if country != "—" {
				vis.country = country
			}
			if !vis.beaconed {
				switch route {
				case "GET /api/books/:id/:seq":
					vis.pageGroup = "Đọc chương"
				case "GET /api/books/:id", "GET /api/books/:id?fast=1":
					vis.pageGroup = "Trang truyện"
				case "GET /api/library?q=":
					vis.pageGroup = "Tìm nhanh"
				case "GET /api/library":
					vis.pageGroup = "Thư viện"
				case "GET /api/home", "GET /api/books":
					vis.pageGroup = "Trang chủ"
				case "GET /api/books?ids=":
					vis.pageGroup = "Tủ truyện"
				default:
					if vis.pageGroup == "" {
						vis.pageGroup = "API / Khác"
					}
				}
			}
		}
	}

	// 2. Per-route RED metrics & latency histogram
	rm := e.routes[route]
	if rm == nil {
		rm = &obsRouteMetric{Route: route}
		e.routes[route] = rm
	}
	rm.Requests++
	rm.BytesOut += uint64(max(int64(0), bytesOut))
	rm.LastAt = started.UnixMilli()
	switch {
	case status >= 500:
		rm.Status5xx++
	case status == http.StatusTooManyRequests:
		rm.Status429++
		rm.Status4xx++
	case status == http.StatusUnavailableForLegalReasons:
		rm.Status451++
		rm.Status4xx++
	case status >= 400:
		rm.Status4xx++
	case status >= 300:
		rm.Status3xx++
	default:
		rm.Status2xx++
	}
	if status < 500 {
		if durMs <= 200 {
			rm.Satisfied++
		} else if durMs <= 800 {
			rm.Tolerating++
		}
	}
	rm.Hist.observe(durMs)

	// 3. Hot novel tracker (for live 24h Top Novels)
	if isChapter || isBookOpen {
		var nid int64
		if m := chapterPath.FindStringSubmatch(path); m != nil {
			nid, _ = strconv.ParseInt(m[1], 10, 64)
		} else if m := bookPath.FindStringSubmatch(path); m != nil {
			nid, _ = strconv.ParseInt(m[1], 10, 64)
		}
		if nid > 0 && (len(e.topNovels) < obsMaxTopNovels || e.topNovels[nid] != nil) {
			nh := e.topNovels[nid]
			if nh == nil {
				nh = &obsNovelHit{NovelID: nid}
				e.topNovels[nid] = nh
			}
			if isChapter {
				nh.ChapterReads++
			} else {
				nh.BookOpens++
			}
			nh.LastAt = started.UnixMilli()
		}
	}

	// 4. Trace ring recording (always record errors, slow >=180ms, live chapter reads, non-fast book detail, or 1-in-16 sampled)
	shouldTrace := false
	if isAdmin {
		shouldTrace = status >= 400 || durMs >= 500
	} else if strings.HasPrefix(path, "/api/") {
		seq := e.sampleSeq.Add(1)
		shouldTrace = status >= 400 ||
			durMs >= 180 ||
			route == "GET /api/books/:id/:seq" ||
			route == "GET /api/books/:id" ||
			(route == "GET /api/library?q=" && seq%3 == 0) ||
			seq%16 == 0
	}
	if shouldTrace {
		var spans []ObsSpan
		if at != nil {
			at.mu.Lock()
			if len(at.spans) > 0 {
				spans = make([]ObsSpan, len(at.spans))
				copy(spans, at.spans)
			}
			at.mu.Unlock()
		}
		cType := "human"
		if isAdmin {
			cType = "admin"
		} else if isBot {
			cType = "bot"
		}
		errNote := ""
		if status == 451 {
			errNote = "Blocked by Safety/Rights Firewall (HTTP 451)"
		} else if status == 429 {
			errNote = "Rate Limit Exceeded (HTTP 429)"
		} else if status >= 500 {
			errNote = fmt.Sprintf("Server Error (HTTP %d)", status)
		} else if status >= 400 {
			errNote = fmt.Sprintf("Client Error (HTTP %d)", status)
		}
		e.traces[e.traceHead] = ObsTrace{
			TraceID:    traceID,
			Ts:         started.UnixMilli(),
			Method:     r.Method,
			Route:      route,
			Path:       sanitizeTracePath(r),
			Status:     status,
			DurationMs: math.Round(durMs*10) / 10,
			BytesOut:   bytesOut,
			ClientType: cType,
			IPMasked:   ipMask,
			Country:    country,
			Device:     device,
			UAShort:    uaShort,
			Error:      errNote,
			Spans:      spans,
		}
		e.traceHead = (e.traceHead + 1) % obsTraceRingSize
		if e.traceCount < obsTraceRingSize {
			e.traceCount++
		}
	}
	e.mu.Unlock()

	// 5. Structured HTTP log for errors, rate limits, 451 safety blocks, and very slow requests (>1.5s)
	if !isAdmin {
		if status >= 500 {
			e.pushLog("ERROR", "http", traceID, fmt.Sprintf("%s %s -> %d (%.1fms) [%s]", r.Method, sanitizeTracePath(r), status, durMs, ipMask), map[string]any{"status": status, "ms": math.Round(durMs*10) / 10, "route": route})
		} else if status == http.StatusUnavailableForLegalReasons {
			e.pushLog("AUDIT", "safety", traceID, fmt.Sprintf("Chặn pháp lý/an toàn HTTP 451: %s [%s]", sanitizeTracePath(r), ipMask), map[string]any{"status": status, "route": route})
		} else if status == http.StatusTooManyRequests {
			e.pushLog("WARN", "http", traceID, fmt.Sprintf("Rate limit HTTP 429: %s [%s · %s]", sanitizeTracePath(r), ipMask, uaShort), map[string]any{"status": status, "route": route})
		} else if durMs >= 1500 {
			e.pushLog("WARN", "http", traceID, fmt.Sprintf("Slow request %.0fms: %s %s -> %d", durMs, r.Method, sanitizeTracePath(r), status), map[string]any{"status": status, "ms": math.Round(durMs*10) / 10, "route": route})
		}
	}
}

func (e *observabilityEngine) recordRouteOnly(route string, status int, durMs float64, bytesOut int64) {
	e.mu.Lock()
	rm := e.routes[route]
	if rm == nil {
		rm = &obsRouteMetric{Route: route}
		e.routes[route] = rm
	}
	rm.Requests++
	rm.BytesOut += uint64(max(int64(0), bytesOut))
	rm.LastAt = time.Now().UnixMilli()
	if status >= 500 {
		rm.Status5xx++
	} else if status >= 400 {
		rm.Status4xx++
	} else {
		rm.Status2xx++
	}
	if durMs <= 200 {
		rm.Satisfied++
	} else if durMs <= 800 {
		rm.Tolerating++
	}
	rm.Hist.observe(durMs)
	e.mu.Unlock()
}

// recordSearchQuery tracks search frequency, average result count, latency, and zero-result queries.
func (e *observabilityEngine) recordSearchQuery(q string, total int, dur time.Duration) {
	q = strings.TrimSpace(cut(q, 80))
	if q == "" {
		return
	}
	key := strings.ToLower(q)
	ms := float64(dur.Microseconds()) / 1000.0
	e.mu.Lock()
	if len(e.topSearches) < obsMaxTopSearches || e.topSearches[key] != nil {
		sh := e.topSearches[key]
		if sh == nil {
			sh = &obsSearchHit{Query: q}
			e.topSearches[key] = sh
		}
		sh.Count++
		if total == 0 {
			sh.ZeroCount++
		}
		if total > 0 {
			sh.TotalSum += uint64(total)
		}
		sh.LatencySum += ms
		sh.LastAt = time.Now().UnixMilli()
	}
	e.mu.Unlock()
}

// recordProviderCall tracks live upstream latency, success rate, VIP hits, and failover count per Chinese provider.
func (e *observabilityEngine) recordProviderCall(provider, op string, dur time.Duration, err error, isFailover bool) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	if provider == "" {
		return
	}
	ms := float64(dur.Microseconds()) / 1000.0
	ts := time.Now().UnixMilli()
	isVIP := err != nil && errors.Is(err, errVIPChapter)

	e.mu.Lock()
	pm := e.providers[provider]
	if pm == nil {
		pm = &obsProviderMetric{Provider: provider}
		e.providers[provider] = pm
	}
	pm.Requests++
	switch op {
	case "toc":
		pm.TOCCalls++
	case "chapter":
		pm.ChapterCalls++
	case "meta":
		pm.MetaCalls++
	case "delta":
		pm.DeltaCalls++
	}
	if isFailover {
		pm.Failovers++
	}
	if err == nil {
		pm.Success++
		pm.LastOkAt = ts
	} else if isVIP {
		pm.VIP++
		pm.LastError = "VIP locked"
		pm.LastErrAt = ts
	} else {
		pm.Errors++
		pm.LastError = cut(err.Error(), 100)
		pm.LastErrAt = ts
	}
	pm.Hist.observe(ms)
	e.mu.Unlock()

	if err != nil && !isVIP && op == "chapter" {
		e.pushLog("WARN", "provider", "", fmt.Sprintf("Nguồn %s lỗi tải chương (%.0fms): %s", provider, ms, cut(err.Error(), 120)), map[string]any{"provider": provider, "op": op, "ms": math.Round(ms)})
	}
}

// recordRateLimitDecision hooks inside allowed() in account.go.
func (e *observabilityEngine) recordRateLimitDecision(key, ip string, ok bool) {
	e.rl.mu.Lock()
	e.rl.totalHit++
	if !ok {
		e.rl.totalDenied++
		e.rl.byKey[key]++
		masked := maskIP(ip)
		if len(e.rl.topIPs) < 256 || e.rl.topIPs[masked] > 0 {
			e.rl.topIPs[masked]++
		}
	}
	e.rl.mu.Unlock()
}

// --- Client Telemetry Beacon Endpoint: POST /api/t (204 No Content, <0.05ms, Zero PII!) ---

type telemetryBeaconPayload struct {
	V       string  `json:"v"`       // anonymous ephemeral session visitor ID (no PII, no cookies)
	T       string  `json:"t"`       // "pv" | "hb" | "vitals" | "err" | "translate"
	P       string  `json:"p"`       // pathname (e.g. "/truyen/4290428")
	R       string  `json:"r"`       // referrer hostname (e.g. "google.com")
	D       string  `json:"d"`       // "mobile" | "desktop" | "tablet"
	L       string  `json:"l"`       // "vi" | "en" | "zh"
	U       int     `json:"u"`       // 1 if signed-in user, 0 guest
	NovelID int64   `json:"nid"`     // optional novel ID on /truyen/{id}
	LCP     float64 `json:"lcp"`     // ms
	FCP     float64 `json:"fcp"`     // ms
	CLS     float64 `json:"cls"`     // raw CLS (e.g. 0.012)
	TTFB    float64 `json:"ttfb"`    // ms
	INP     float64 `json:"inp"`     // ms
	ErrMsg  string  `json:"err"`     // client JS error message (capped 180 chars)
}

func handleTelemetryBeacon(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("CDN-Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if !allowed(r, "telemetry", 120, time.Minute) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	var in telemetryBeaconPayload
	if json.NewDecoder(io.LimitReader(r.Body, 2048)).Decode(&in) != nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	// Never pollute reader stats with admin studio pages
	if strings.HasPrefix(in.P, "/thanhtung") {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	ip := clientIP(r)
	ipMask := maskIP(ip)
	isBot, uaDevice, _ := classifyUA(r.UserAgent())
	device := strings.ToLower(strings.TrimSpace(in.D))
	if device != "mobile" && device != "desktop" && device != "tablet" {
		device = uaDevice
	}
	lang := strings.ToLower(strings.TrimSpace(in.L))
	if lang != "vi" && lang != "en" && lang != "zh" {
		lang = "vi"
	}
	country := extractCountry(r)
	cleanPath := cut(strings.TrimSpace(in.P), 96)
	if cleanPath == "" {
		cleanPath = "/"
	}
	pg := pageGroupFromPath(cleanPath)
	ref := strings.ToLower(cut(strings.TrimSpace(in.R), 64))

	vid := strings.TrimSpace(in.V)
	var vKey string
	if len(vid) >= 6 && len(vid) <= 48 {
		vKey = "b:" + vid
	} else {
		vKey = visitorHash(obs.dayKey, ip+"|"+r.UserAgent())
	}

	nowSec := time.Now().Unix()

	obs.mu.Lock()
	// Update verified real-browser visitor presence and deduplicate any passive API-only entry
	// created by the same IP+UA before the idle browser beacon fired (so 1 real browser = 1 online user!).
	if !isBot && (len(obs.visitors) < obsMaxVisitors || obs.visitors[vKey] != nil) {
		passiveKey := visitorHash(obs.dayKey, ip+"|"+r.UserAgent())
		var inheritedFirst int64
		if passiveKey != vKey {
			if old, ok := obs.visitors[passiveKey]; ok {
				inheritedFirst = old.firstSeen
				delete(obs.visitors, passiveKey)
			}
			if len(obs.ipHashToBeacon) < obsMaxVisitors {
				obs.ipHashToBeacon[passiveKey] = vKey
			}
		}
		vis := obs.visitors[vKey]
		if vis == nil {
			fs := nowSec
			if inheritedFirst > 0 && inheritedFirst < fs {
				fs = inheritedFirst
			}
			vis = &obsVisitor{firstSeen: fs, ipMasked: ipMask}
			obs.visitors[vKey] = vis
		}
		vis.lastSeen = nowSec
		vis.path = cleanPath
		vis.pageGroup = pg
		vis.device = device
		vis.lang = lang
		vis.country = country
		vis.loggedIn = in.U == 1
		vis.isBot = false
		vis.beaconed = true
		if ref != "" && vis.referrer == "" {
			vis.referrer = ref
		}
	}

	mb := obs.minuteBucketLocked(nowSec)
	hb := obs.hourBucketLocked(nowSec)
	if !isBot && len(hb.UniqueSet) < 10000 {
		hb.UniqueSet[vKey] = struct{}{}
		if uint64(len(hb.UniqueSet)) > hb.UniqueCount {
			hb.UniqueCount = uint64(len(hb.UniqueSet))
		}
	}

	switch in.T {
	case "pv":
		obs.totalPageviews.Add(1)
		mb.Pageviews++
		hb.Pageviews++
		if ref != "" && (len(obs.topReferrers) < obsMaxReferrers || obs.topReferrers[ref] > 0) {
			obs.topReferrers[ref]++
		}
		if in.NovelID > 0 && (len(obs.topNovels) < obsMaxTopNovels || obs.topNovels[in.NovelID] != nil) {
			nh := obs.topNovels[in.NovelID]
			if nh == nil {
				nh = &obsNovelHit{NovelID: in.NovelID}
				obs.topNovels[in.NovelID] = nh
			}
			if pg == "Đọc chương" {
				nh.ChapterReads++
			} else {
				nh.BookOpens++
			}
			nh.LastAt = nowSec * 1000
		}
	case "translate":
		obs.totalTranslates.Add(1)
		mb.Translations++
		hb.Translations++
	case "vitals":
		isMob := device == "mobile" || device == "tablet"
		if in.LCP > 0 && in.LCP < 60000 {
			if isMob {
				obs.rum.LCPMobile.observe(in.LCP)
			} else {
				obs.rum.LCPDesktop.observe(in.LCP)
			}
		}
		if in.FCP > 0 && in.FCP < 60000 {
			if isMob {
				obs.rum.FCPMobile.observe(in.FCP)
			} else {
				obs.rum.FCPDesktop.observe(in.FCP)
			}
		}
		if in.TTFB > 0 && in.TTFB < 30000 {
			if isMob {
				obs.rum.TTFBMobile.observe(in.TTFB)
			} else {
				obs.rum.TTFBDesk.observe(in.TTFB)
			}
		}
		if in.INP > 0 && in.INP < 30000 {
			if isMob {
				obs.rum.INPMobile.observe(in.INP)
			} else {
				obs.rum.INPDesktop.observe(in.INP)
			}
		}
		if in.CLS >= 0 && in.CLS < 10 {
			clsMilli := in.CLS * 1000.0
			if isMob {
				obs.rum.CLSMobile.observe(clsMilli)
			} else {
				obs.rum.CLSDesktop.observe(clsMilli)
			}
		}
	case "err":
		msg := strings.TrimSpace(cut(in.ErrMsg, 180))
		if msg != "" {
			errKey := cut(msg, 80) + "|" + pg
			if len(obs.clientErrors) < obsMaxClientErrs || obs.clientErrors[errKey] != nil {
				ce := obs.clientErrors[errKey]
				if ce == nil {
					ce = &obsClientErr{Key: errKey, Message: msg, Page: cleanPath, Device: device}
					obs.clientErrors[errKey] = ce
				}
				ce.Count++
				ce.LastAt = nowSec * 1000
			}
		}
	}
	obs.mu.Unlock()

	if in.T == "err" && strings.TrimSpace(in.ErrMsg) != "" {
		obs.pushLog("ERROR", "client", "", fmt.Sprintf("JS Error [%s · %s]: %s", device, cleanPath, cut(in.ErrMsg, 180)), map[string]any{"page": cleanPath, "device": device})
	}

	w.WriteHeader(http.StatusNoContent)
}

// --- Cached DB Analytics Snapshot (refreshed at most once per 60s -> <3ms admin API!) ---

func (e *observabilityEngine) getDBSnapshot(ctx context.Context, db *sql.DB, force bool) obsDBSnapshot {
	e.dbSnapMu.Lock()
	if !force && !e.dbSnap.fetchedAt.IsZero() && time.Since(e.dbSnap.fetchedAt) < 60*time.Second {
		snap := e.dbSnap
		e.dbSnapMu.Unlock()
		return snap
	}
	e.dbSnapMu.Unlock()

	snap := obsDBSnapshot{
		fetchedAt:        time.Now(),
		compliance:       make(map[string]int64, 8),
		providerDBCounts: make(map[string]map[string]int64, 24),
	}
	if db == nil {
		return snap
	}

	qCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	nowMs := now()
	dayMs := nowMs - 24*3600*1000
	weekMs := nowMs - 7*24*3600*1000
	monthMs := nowMs - 30*24*3600*1000

	// 1. User & engagement stats (tiny indexed tables -> ~1-2ms total!)
	_ = db.QueryRowContext(qCtx, "SELECT COUNT(*) FROM users").Scan(&snap.usersTotal)
	_ = db.QueryRowContext(qCtx, "SELECT COUNT(*) FROM users WHERE google IS NOT NULL AND google != ''").Scan(&snap.usersGoogle)
	_ = db.QueryRowContext(qCtx, "SELECT COUNT(*) FROM sessions WHERE expires > ?", nowMs).Scan(&snap.sessionsActive)
	_ = db.QueryRowContext(qCtx, "SELECT COUNT(*) FROM shelf WHERE saved = 1").Scan(&snap.shelfSavedTotal)
	_ = db.QueryRowContext(qCtx, "SELECT COUNT(*) FROM reading_history").Scan(&snap.historyTotal)
	_ = db.QueryRowContext(qCtx, "SELECT COUNT(DISTINCT user_id) FROM (SELECT user_id FROM reading_history WHERE updated >= ? UNION SELECT user_id FROM shelf WHERE updated >= ?)", dayMs, dayMs).Scan(&snap.dauUsers)
	_ = db.QueryRowContext(qCtx, "SELECT COUNT(DISTINCT user_id) FROM (SELECT user_id FROM reading_history WHERE updated >= ? UNION SELECT user_id FROM shelf WHERE updated >= ?)", weekMs, weekMs).Scan(&snap.wauUsers)
	_ = db.QueryRowContext(qCtx, "SELECT COUNT(DISTINCT user_id) FROM (SELECT user_id FROM reading_history WHERE updated >= ? UNION SELECT user_id FROM shelf WHERE updated >= ?)", monthMs, monthMs).Scan(&snap.mauUsers)

	// 2. Catalog scale (reuse cached GetLibraryStats & sourcesStatsCache — ZERO full-table scans on 1.28M rows!)
	if st, err := GetLibraryStats(qCtx, db); err == nil && st != nil {
		snap.novelsTotal = toInt64Any(st["total"])
		snap.novelsMultiSrc = toInt64Any(st["multiSource"])
		snap.novelsCompleted = toInt64Any(st["completed"])
	}
	// Reuse prewarmed sourcesStatsCache (<0.01ms!) instead of scanning 1.5M novel_sources rows synchronously
	sourcesStatsCache.Lock()
	cachedProvs := sourcesStatsCache.byProvider
	sourcesStatsCache.Unlock()
	if len(cachedProvs) == 0 && snap.novelsTotal < 50000 {
		cachedProvs = getProviderStatsCached(qCtx, db)
	}
	for prov, pm := range cachedProvs {
		tot := toInt64Any(pm["mirrors_count"])
		act := toInt64Any(pm["active_mirrors"])
		dead := toInt64Any(pm["dead_mirrors"])
		vip := max(int64(0), tot-act-dead)
		snap.sourcesTotal += tot
		snap.providerDBCounts[prov] = map[string]int64{
			"total":    tot,
			"active":   act,
			"vip_only": vip,
			"dead":     dead,
		}
	}
	// O(1) B-Tree rightmost leaf lookup instead of scanning millions of source_chapters rows (~0.05ms!)
	_ = db.QueryRowContext(qCtx, "SELECT COALESCE(MAX(id), 0) FROM source_chapters").Scan(&snap.tocChaptersTotal)
	_ = db.QueryRowContext(qCtx, "SELECT COUNT(*) FROM external_ranks").Scan(&snap.externalRanks)

	// 3. Compliance & Moderation SLA
	var oldestPending int64
	_ = db.QueryRowContext(qCtx, "SELECT COUNT(*), COALESCE(MIN(created_at), 0) FROM takedown_requests WHERE status IN ('pending','quarantined')").Scan(&snap.takedownPending, &oldestPending)
	if snap.takedownPending > 0 && oldestPending > 0 {
		snap.takedownOldestHr = math.Round((float64(nowMs-oldestPending)/3600000.0)*10) / 10
	}
	_ = db.QueryRowContext(qCtx, "SELECT COUNT(*) FROM user_feedback WHERE status = 'new'").Scan(&snap.feedbackNew)
	if crs, err := db.QueryContext(qCtx, "SELECT metric_key, metric_value FROM compliance_metrics"); err == nil {
		for crs.Next() {
			var k string
			var v int64
			if crs.Scan(&k, &v) == nil {
				snap.compliance[k] = v
			}
		}
		crs.Close()
	}

	// 4. Top curated/popular novels via indexed quality_score (0.1ms via idx_novel_quality, ZERO full-table scan!)
	if isSQLite() {
		if tr, err := rows(qCtx, db, `SELECT id, title, author, genre, best_chapter_count AS chapters, read_count AS reads, source_count AS sources FROM novels WHERE genre != 'Quân sự, lịch sử' ORDER BY quality_score DESC, id DESC LIMIT 12`); err == nil {
			snap.topReadNovelsDB = tr
		}
	} else {
		if tr, err := rows(qCtx, db, `SELECT id, title, author, genre, best_chapter_count AS chapters, read_count AS reads, source_count AS sources FROM novels ORDER BY hot_score DESC, id DESC LIMIT 12`); err == nil {
			snap.topReadNovelsDB = tr
		}
	}

	// 6. Background sync & crawl jobs
	if jrs, err := rows(qCtx, db, "SELECT job_key, state, next_page, inserted, note, updated_at FROM sync_jobs ORDER BY updated_at DESC LIMIT 20"); err == nil {
		snap.crawlJobs = jrs
	}

	e.dbSnapMu.Lock()
	e.dbSnap = snap
	e.dbSnapMu.Unlock()
	return snap
}

func toInt64Any(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case float64:
		return int64(x)
	default:
		n, _ := strconv.ParseInt(fmt.Sprint(v), 10, 64)
		return n
	}
}

// --- Admin Observability APIs ---

func adminObservabilitySummary(ctx context.Context, db *sql.DB, rangeStr string) (object, error) {
	if rangeStr == "" {
		rangeStr = "60m"
	}
	obs.sampleSystemStats(db)
	dbSnap := obs.getDBSnapshot(ctx, db, false)

	nowT := time.Now()
	nowSec := nowT.Unix()

	// Snapshot in-memory state under short RLock
	obs.mu.RLock()

	// 1. Online Presence Breakdown
	onlineNow, online5m, online15m, onlineLoggedIn, bots5m, beaconVerified := 0, 0, 0, 0, 0, 0
	byPage := map[string]int{}
	byDevice := map[string]int{"mobile": 0, "desktop": 0, "tablet": 0}
	byLang := map[string]int{"vi": 0, "en": 0, "zh": 0}
	byCountry := map[string]int{}

	for _, v := range obs.visitors {
		age := nowSec - v.lastSeen
		if age > 900 {
			continue
		}
		if v.isBot {
			if age <= 300 {
				bots5m++
			}
			continue
		}
		online15m++
		if age <= 300 {
			online5m++
			if v.loggedIn {
				onlineLoggedIn++
			}
			if v.beaconed {
				beaconVerified++
			}
			pg := v.pageGroup
			if pg == "" {
				pg = "Trang chủ"
			}
			byPage[pg]++
			if v.device == "mobile" || v.device == "desktop" || v.device == "tablet" {
				byDevice[v.device]++
			} else {
				byDevice["desktop"]++
			}
			if v.lang == "vi" || v.lang == "en" || v.lang == "zh" {
				byLang[v.lang]++
			} else {
				byLang["vi"]++
			}
			c := v.country
			if c == "" {
				c = "—"
			}
			byCountry[c]++
		}
		if age <= 120 {
			onlineNow++
		}
	}

	// 2. Time-series (60m from minuteRing, 24h from hourRing; 7d/30d queried from obs_hourly_stats after unlock)
	type tsPoint struct {
		Ts           int64   `json:"ts"`
		Label        string  `json:"label"`
		Pageviews    uint64  `json:"pageviews"`
		Unique       uint64  `json:"unique"`
		Requests     uint64  `json:"requests"`
		Bots         uint64  `json:"bots"`
		Chapters     uint64  `json:"chapters"`
		BookOpens    uint64  `json:"bookOpens"`
		Searches     uint64  `json:"searches"`
		Translations uint64  `json:"translations"`
		Errors4xx    uint64  `json:"errors4xx"`
		Errors5xx    uint64  `json:"errors5xx"`
		RateLimited  uint64  `json:"rateLimited"`
		BytesOut     uint64  `json:"bytesOut"`
		AvgMs        float64 `json:"avgMs"`
		P95Ms        float64 `json:"p95Ms"`
	}
	var series []tsPoint
	if rangeStr == "60m" {
		baseMin := (nowSec/60 - 59) * 60
		series = make([]tsPoint, 60)
		for i := 0; i < 60; i++ {
			t := baseMin + int64(i)*60
			slot := int((t / 60) % 60)
			if slot < 0 {
				slot += 60
			}
			pt := tsPoint{Ts: t * 1000, Label: time.Unix(t, 0).Format("15:04")}
			if obs.minuteRing[slot].Ts == t {
				b := &obs.minuteRing[slot]
				pt.Pageviews = b.Pageviews
				pt.Requests = b.APIRequests
				pt.Bots = b.BotRequests
				pt.Chapters = b.ChapterReads
				pt.BookOpens = b.BookOpens
				pt.Searches = b.Searches
				pt.Translations = b.Translations
				pt.Errors4xx = b.Errors4xx
				pt.Errors5xx = b.Errors5xx
				pt.RateLimited = b.RateLimited
				pt.BytesOut = b.BytesOut
				pt.AvgMs = b.Hist.avg()
				pt.P95Ms = b.Hist.percentile(95)
			}
			series[i] = pt
		}
	} else if rangeStr == "24h" {
		baseHr := (nowSec/3600 - 23) * 3600
		series = make([]tsPoint, 24)
		for i := 0; i < 24; i++ {
			t := baseHr + int64(i)*3600
			slot := int((t / 3600) % 24)
			if slot < 0 {
				slot += 24
			}
			pt := tsPoint{Ts: t * 1000, Label: time.Unix(t, 0).Format("15:00")}
			if obs.hourRing[slot].Ts == t {
				b := &obs.hourRing[slot]
				uniq := b.UniqueCount
				if uint64(len(b.UniqueSet)) > uniq {
					uniq = uint64(len(b.UniqueSet))
				}
				pt.Pageviews = b.Pageviews
				pt.Unique = uniq
				pt.Requests = b.APIRequests
				pt.Bots = b.BotRequests
				pt.Chapters = b.ChapterReads
				pt.BookOpens = b.BookOpens
				pt.Searches = b.Searches
				pt.Translations = b.Translations
				pt.Errors4xx = b.Errors4xx
				pt.Errors5xx = b.Errors5xx
				pt.RateLimited = b.RateLimited
				pt.BytesOut = b.BytesOut
				pt.AvgMs = b.Hist.avg()
				pt.P95Ms = b.Hist.percentile(95)
			}
			series[i] = pt
		}
	}

	// Recent 5m summary for SLO alerts (independent of selected chart range)
	var req5m, err5xx5m, rateLim5m uint64
	var hist5m obsHistogram
	for i := 0; i < 5; i++ {
		t := (nowSec/60 - int64(i)) * 60
		slot := int((t / 60) % 60)
		if slot < 0 {
			slot += 60
		}
		if obs.minuteRing[slot].Ts == t {
			b := &obs.minuteRing[slot]
			req5m += b.APIRequests
			err5xx5m += b.Errors5xx
			rateLim5m += b.RateLimited
			for bi := range b.Hist.Buckets {
				hist5m.Buckets[bi] += b.Hist.Buckets[bi]
			}
			hist5m.Count += b.Hist.Count
			hist5m.SumMs += b.Hist.SumMs
			if b.Hist.MaxMs > hist5m.MaxMs {
				hist5m.MaxMs = b.Hist.MaxMs
			}
		}
	}

	// 3. Route RED Table
	routesOut := make([]object, 0, len(obs.routes))
	var globalAPIP95, searchP95 float64
	var allAPIHist obsHistogram
	for _, rm := range obs.routes {
		errCnt := rm.Status4xx + rm.Status5xx
		errRate := 0.0
		if rm.Requests > 0 {
			errRate = math.Round((float64(errCnt)/float64(rm.Requests)*100.0)*100) / 100
		}
		apdex := 1.0
		if rm.Requests > 0 {
			apdex = math.Round(((float64(rm.Satisfied)+0.5*float64(rm.Tolerating))/float64(rm.Requests))*100) / 100
		}
		p95 := rm.Hist.percentile(95)
		if rm.Route == "GET /api/library?q=" {
			searchP95 = p95
		}
		if strings.Contains(rm.Route, "/api/") && !strings.Contains(rm.Route, "/api/t") && !strings.Contains(rm.Route, "/api/health") {
			for bi := range rm.Hist.Buckets {
				allAPIHist.Buckets[bi] += rm.Hist.Buckets[bi]
			}
			allAPIHist.Count += rm.Hist.Count
			allAPIHist.SumMs += rm.Hist.SumMs
			if rm.Hist.MaxMs > allAPIHist.MaxMs {
				allAPIHist.MaxMs = rm.Hist.MaxMs
			}
		}
		routesOut = append(routesOut, object{
			"route":     rm.Route,
			"requests":  rm.Requests,
			"s2xx":      rm.Status2xx,
			"s4xx":      rm.Status4xx,
			"s429":      rm.Status429,
			"s451":      rm.Status451,
			"s5xx":      rm.Status5xx,
			"errRate":   errRate,
			"bytesOut":  rm.BytesOut,
			"avgMs":     rm.Hist.avg(),
			"p50Ms":     rm.Hist.percentile(50),
			"p90Ms":     rm.Hist.percentile(90),
			"p95Ms":     p95,
			"p99Ms":     rm.Hist.percentile(99),
			"maxMs":     math.Round(rm.Hist.MaxMs*10) / 10,
			"apdex":     apdex,
			"lastAt":    rm.LastAt,
		})
	}
	globalAPIP95 = allAPIHist.percentile(95)

	// 4. Latency Distribution Histogram (for visual bar chart)
	histBucketsOut := make([]object, 0, 12)
	bucketLabels := []struct {
		label string
		from  int
		to    int
	}{
		{"≤5ms", 0, 2},
		{"5-20ms", 3, 4},
		{"20-50ms", 5, 6},
		{"50-100ms", 7, 8},
		{"100-250ms", 9, 10},
		{"250-600ms", 11, 12},
		{"0.6-1.5s", 13, 14},
		{"1.5-4s", 15, 16},
		{">4s", 17, 23},
	}
	for _, bl := range bucketLabels {
		var c uint64
		for i := bl.from; i <= bl.to && i < len(allAPIHist.Buckets); i++ {
			c += allAPIHist.Buckets[i]
		}
		histBucketsOut = append(histBucketsOut, object{"label": bl.label, "count": c})
	}

	// 5. Real User Web Vitals (RUM)
	packVital := func(h *obsHistogram, div float64) object {
		return object{
			"count": h.Count,
			"p50":   math.Round((h.percentile(50)/div)*1000) / 1000,
			"p75":   math.Round((h.percentile(75)/div)*1000) / 1000,
			"p95":   math.Round((h.percentile(95)/div)*1000) / 1000,
		}
	}
	rumOut := object{
		"mobile": object{
			"lcp":  packVital(&obs.rum.LCPMobile, 1),
			"fcp":  packVital(&obs.rum.FCPMobile, 1),
			"cls":  packVital(&obs.rum.CLSMobile, 1000),
			"ttfb": packVital(&obs.rum.TTFBMobile, 1),
			"inp":  packVital(&obs.rum.INPMobile, 1),
		},
		"desktop": object{
			"lcp":  packVital(&obs.rum.LCPDesktop, 1),
			"fcp":  packVital(&obs.rum.FCPDesktop, 1),
			"cls":  packVital(&obs.rum.CLSDesktop, 1000),
			"ttfb": packVital(&obs.rum.TTFBDesk, 1),
			"inp":  packVital(&obs.rum.INPDesktop, 1),
		},
	}

	// 6. Upstream Provider Telemetry (merged with DB counts)
	provSet := map[string]bool{}
	for p := range obs.providers {
		provSet[p] = true
	}
	for p := range dbSnap.providerDBCounts {
		provSet[p] = true
	}
	providersOut := make([]object, 0, len(provSet))
	var degradedProviders []string
	for p := range provSet {
		pm := obs.providers[p]
		dbc := dbSnap.providerDBCounts[p]
		var reqs, succ, errs, vip, failovers, tocC, chC, metaC, deltaC uint64
		var avgMs, p95Ms, maxMs float64
		var lastErr string
		var lastErrAt, lastOkAt int64
		if pm != nil {
			reqs, succ, errs, vip, failovers = pm.Requests, pm.Success, pm.Errors, pm.VIP, pm.Failovers
			tocC, chC, metaC, deltaC = pm.TOCCalls, pm.ChapterCalls, pm.MetaCalls, pm.DeltaCalls
			avgMs, p95Ms, maxMs = pm.Hist.avg(), pm.Hist.percentile(95), math.Round(pm.Hist.MaxMs*10)/10
			lastErr, lastErrAt, lastOkAt = pm.LastError, pm.LastErrAt, pm.LastOkAt
		}
		succRate := 100.0
		if reqs > 0 {
			succRate = math.Round((float64(succ)/float64(reqs)*100.0)*10) / 10
			if reqs >= 5 && float64(errs)/float64(reqs) > 0.40 {
				degradedProviders = append(degradedProviders, p)
			}
		}
		providersOut = append(providersOut, object{
			"provider":     p,
			"name":         providerDisplayName(p),
			"requests":     reqs,
			"success":      succ,
			"errors":       errs,
			"vip":          vip,
			"failovers":    failovers,
			"successRate":  succRate,
			"avgMs":        avgMs,
			"p95Ms":        p95Ms,
			"maxMs":        maxMs,
			"tocCalls":     tocC,
			"chapterCalls": chC,
			"metaCalls":    metaC,
			"deltaCalls":   deltaC,
			"lastError":    lastErr,
			"lastErrAt":    lastErrAt,
			"lastOkAt":     lastOkAt,
			"dbTotal":      dbc["total"],
			"dbActive":     dbc["active"],
			"dbVip":        dbc["vip_only"],
			"dbDead":       dbc["dead"] + dbc["blocked"],
		})
	}

	// 7. Top Hot Novels (live 24h IDs to hydrate below)
	novelHits := make([]obsNovelHit, 0, len(obs.topNovels))
	for _, nh := range obs.topNovels {
		novelHits = append(novelHits, *nh)
	}

	// 8. Top Search Queries & Zero-Result Queries
	topSearches := make([]obsSearchHit, 0, len(obs.topSearches))
	zeroSearches := make([]obsSearchHit, 0, 16)
	for _, sh := range obs.topSearches {
		topSearches = append(topSearches, *sh)
		if sh.ZeroCount > 0 {
			zeroSearches = append(zeroSearches, *sh)
		}
	}

	// 9. Top Referrers & Client Errors
	type kvCount struct {
		Key   string `json:"key"`
		Count uint64 `json:"count"`
	}
	refs := make([]kvCount, 0, len(obs.topReferrers))
	for k, c := range obs.topReferrers {
		refs = append(refs, kvCount{Key: k, Count: c})
	}
	cErrs := make([]obsClientErr, 0, len(obs.clientErrors))
	for _, ce := range obs.clientErrors {
		cErrs = append(cErrs, *ce)
	}

	// 10. System sparkline ring (ordered chronologically)
	sysSeries := make([]obsSysSample, 0, obs.sysCount)
	if obs.sysCount > 0 {
		start := (obs.sysHead - obs.sysCount + obsSysRingSize) % obsSysRingSize
		for i := 0; i < obs.sysCount; i++ {
			sysSeries = append(sysSeries, obs.sysRing[(start+i)%obsSysRingSize])
		}
	}

	obs.mu.RUnlock()

	// Load 7d / 30d historical series from obs_hourly_stats (daily rollup in <0.5ms!)
	if (rangeStr == "7d" || rangeStr == "30d") && db != nil {
		days := 7
		if rangeStr == "30d" {
			days = 30
		}
		// Flush current hour lazily if reading multi-day view so today's bar is up to date
		flushObservabilityToDB(db)
		startDay := time.Date(nowT.Year(), nowT.Month(), nowT.Day(), 0, 0, 0, 0, nowT.Location()).AddDate(0, 0, -(days - 1))
		byDay := map[string]*tsPoint{}
		series = make([]tsPoint, days)
		for i := 0; i < days; i++ {
			d := startDay.AddDate(0, 0, i)
			key := d.Format("2006-01-02")
			series[i] = tsPoint{Ts: d.UnixMilli(), Label: d.Format("02/01")}
			byDay[key] = &series[i]
		}
		rs, err := db.QueryContext(ctx, `
			SELECT hour_ts, pageviews, unique_visitors, api_requests, bot_requests,
			       chapter_reads, book_opens, searches, translations,
			       errors_4xx, errors_5xx, rate_limited, bytes_out, avg_latency_ms, p95_latency_ms
			FROM obs_hourly_stats WHERE hour_ts >= ? ORDER BY hour_ts ASC`, startDay.Unix())
		if err == nil {
			dayLatWeighted := map[string]float64{}
			dayLatWeight := map[string]uint64{}
			for rs.Next() {
				var hts int64
				var pv, uniq, req, bot, ch, bo, sr, tr, e4, e5, rl, bout uint64
				var avgMs, p95Ms float64
				if rs.Scan(&hts, &pv, &uniq, &req, &bot, &ch, &bo, &sr, &tr, &e4, &e5, &rl, &bout, &avgMs, &p95Ms) != nil {
					continue
				}
				key := time.Unix(hts, 0).Format("2006-01-02")
				pt := byDay[key]
				if pt == nil {
					continue
				}
				pt.Pageviews += pv
				pt.Unique += uniq
				pt.Requests += req
				pt.Bots += bot
				pt.Chapters += ch
				pt.BookOpens += bo
				pt.Searches += sr
				pt.Translations += tr
				pt.Errors4xx += e4
				pt.Errors5xx += e5
				pt.RateLimited += rl
				pt.BytesOut += bout
				if req > 0 {
					dayLatWeighted[key] += avgMs * float64(req)
					dayLatWeight[key] += req
				}
				if p95Ms > pt.P95Ms {
					pt.P95Ms = math.Round(p95Ms*10) / 10
				}
			}
			rs.Close()
			for key, pt := range byDay {
				if w := dayLatWeight[key]; w > 0 {
					pt.AvgMs = math.Round((dayLatWeighted[key]/float64(w))*10) / 10
				}
			}
		}
	}

	// Compute range totals across selected series
	var rangePV, rangeUnique, rangeReqs, rangeBots, rangeChapters, rangeOpens, rangeSearches, rangeTrans, range4xx, range5xx, rangeRL, rangeBytes uint64
	var rangeMaxP95 float64
	for _, pt := range series {
		rangePV += pt.Pageviews
		rangeUnique += pt.Unique
		rangeReqs += pt.Requests
		rangeBots += pt.Bots
		rangeChapters += pt.Chapters
		rangeOpens += pt.BookOpens
		rangeSearches += pt.Searches
		rangeTrans += pt.Translations
		range4xx += pt.Errors4xx
		range5xx += pt.Errors5xx
		rangeRL += pt.RateLimited
		rangeBytes += pt.BytesOut
		if pt.P95Ms > rangeMaxP95 {
			rangeMaxP95 = pt.P95Ms
		}
	}
	if rangeStr == "60m" {
		rangeUnique = uint64(online15m)
	}

	// Sort routes, providers, novels, searches, referrers, client errors
	sort.Slice(routesOut, func(i, j int) bool {
		return routesOut[i]["requests"].(uint64) > routesOut[j]["requests"].(uint64)
	})
	sort.Slice(providersOut, func(i, j int) bool {
		ri, rj := providersOut[i]["requests"].(uint64), providersOut[j]["requests"].(uint64)
		if ri != rj {
			return ri > rj
		}
		return providersOut[i]["dbTotal"].(int64) > providersOut[j]["dbTotal"].(int64)
	})
	sort.Slice(novelHits, func(i, j int) bool {
		si := novelHits[i].ChapterReads*3 + novelHits[i].BookOpens
		sj := novelHits[j].ChapterReads*3 + novelHits[j].BookOpens
		return si > sj
	})
	if len(novelHits) > 12 {
		novelHits = novelHits[:12]
	}
	topNovelsLive := make([]object, 0, len(novelHits))
	if len(novelHits) > 0 && db != nil {
		ph := make([]string, len(novelHits))
		args := make([]any, len(novelHits))
		for i, nh := range novelHits {
			ph[i] = "?"
			args[i] = nh.NovelID
		}
		metaByID := map[int64]map[string]any{}
		if nrs, err := rows(ctx, db, "SELECT id, title, author, genre, best_chapter_count AS chapters, source_count AS sources FROM novels WHERE id IN ("+strings.Join(ph, ",")+")", args...); err == nil {
			for _, r := range nrs {
				metaByID[toInt64Any(r["id"])] = r
			}
		}
		for _, nh := range novelHits {
			m := metaByID[nh.NovelID]
			title := fmt.Sprintf("Truyện #%d", nh.NovelID)
			author, genre := "", ""
			var chapters, sources int64
			if m != nil {
				title = str(m["title"])
				author = str(m["author"])
				genre = str(m["genre"])
				chapters = toInt64Any(m["chapters"])
				sources = toInt64Any(m["sources"])
			}
			topNovelsLive = append(topNovelsLive, object{
				"id":           nh.NovelID,
				"title":        title,
				"author":       author,
				"genre":        genre,
				"chapters":     chapters,
				"sources":      sources,
				"bookOpens":    nh.BookOpens,
				"chapterReads": nh.ChapterReads,
				"lastAt":       nh.LastAt,
			})
		}
	}

	sort.Slice(topSearches, func(i, j int) bool { return topSearches[i].Count > topSearches[j].Count })
	if len(topSearches) > 15 {
		topSearches = topSearches[:15]
	}
	topSearchesOut := make([]object, 0, len(topSearches))
	for _, sh := range topSearches {
		avgTot := 0
		avgMs := 0.0
		if sh.Count > 0 {
			avgTot = int(sh.TotalSum / sh.Count)
			avgMs = math.Round((sh.LatencySum/float64(sh.Count))*10) / 10
		}
		topSearchesOut = append(topSearchesOut, object{
			"query":     sh.Query,
			"count":     sh.Count,
			"zeroCount": sh.ZeroCount,
			"avgTotal":  avgTot,
			"avgMs":     avgMs,
			"lastAt":    sh.LastAt,
		})
	}
	sort.Slice(zeroSearches, func(i, j int) bool { return zeroSearches[i].ZeroCount > zeroSearches[j].ZeroCount })
	if len(zeroSearches) > 10 {
		zeroSearches = zeroSearches[:10]
	}
	zeroSearchesOut := make([]object, 0, len(zeroSearches))
	for _, sh := range zeroSearches {
		zeroSearchesOut = append(zeroSearchesOut, object{
			"query":     sh.Query,
			"zeroCount": sh.ZeroCount,
			"lastAt":    sh.LastAt,
		})
	}
	sort.Slice(refs, func(i, j int) bool { return refs[i].Count > refs[j].Count })
	if len(refs) > 10 {
		refs = refs[:10]
	}
	sort.Slice(cErrs, func(i, j int) bool { return cErrs[i].Count > cErrs[j].Count })
	if len(cErrs) > 10 {
		cErrs = cErrs[:10]
	}

	// Sort active pages & countries
	mapToSortedList := func(m map[string]int, maxItems int) []object {
		type kv struct {
			K string
			V int
		}
		arr := make([]kv, 0, len(m))
		for k, v := range m {
			if v > 0 {
				arr = append(arr, kv{k, v})
			}
		}
		sort.Slice(arr, func(i, j int) bool { return arr[i].V > arr[j].V })
		if len(arr) > maxItems {
			arr = arr[:maxItems]
		}
		out := make([]object, len(arr))
		for i, x := range arr {
			out[i] = object{"name": x.K, "count": x.V}
		}
		return out
	}

	// 11. Runtime, OS, Container, SQLite & Cache Introspection
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	var st syscall.Statfs_t
	var diskTotal, diskFree, diskUsed int64
	if syscall.Statfs(".", &st) == nil {
		diskTotal = int64(st.Blocks) * int64(st.Bsize)
		diskFree = int64(st.Bavail) * int64(st.Bsize)
		diskUsed = (int64(st.Blocks) - int64(st.Bfree)) * int64(st.Bsize)
	}
	var dbMainBytes, dbWalBytes, dbShmBytes int64
	if isSQLite() {
		dbPath := env("SQLITE_PATH", "/app/data/thongtha.db")
		if fi, err := os.Stat(dbPath); err == nil {
			dbMainBytes = fi.Size()
		}
		if fi, err := os.Stat(dbPath + "-wal"); err == nil {
			dbWalBytes = fi.Size()
		}
		if fi, err := os.Stat(dbPath + "-shm"); err == nil {
			dbShmBytes = fi.Size()
		}
	}
	dbStats := object{}
	var dbWaitCnt int64
	if db != nil {
		ds := db.Stats()
		dbWaitCnt = ds.WaitCount
		dbStats = object{
			"maxOpen":    ds.MaxOpenConnections,
			"open":       ds.OpenConnections,
			"inUse":      ds.InUse,
			"idle":       ds.Idle,
			"waitCount":  ds.WaitCount,
			"waitMs":     ds.WaitDuration.Milliseconds(),
			"maxIdle":    ds.MaxIdleClosed,
			"driver":     func() string { if isSQLite() { return "SQLite WAL + FTS5" }; return "MySQL" }(),
			"dbBytes":    dbMainBytes,
			"walBytes":   dbWalBytes,
			"shmBytes":   dbShmBytes,
		}
	}

	obs.cpuSampleMu.Lock()
	cpuPct := obs.lastCPUPct
	procCPU := obs.lastProcCPU
	load1, load5, load15 := obs.load1, obs.load5, obs.load15
	hostMemTotal, hostMemAvail := obs.hostMemTotal, obs.hostMemAvail
	cgUsed, cgCache, cgMax := obs.cgroupMemUsed, obs.cgroupFileCache, obs.cgroupMemMax
	openFDs, maxFDs := obs.openFDs, obs.maxFDs
	obs.cpuSampleMu.Unlock()

	// SearchMeta & RAM caches status
	globalSearchMeta.mu.RLock()
	smLoaded := globalSearchMeta.loaded
	smBlocks := len(globalSearchMeta.blocks)
	globalSearchMeta.mu.RUnlock()
	smRamMB := math.Round((float64(smBlocks*searchMetaBlockSize*20)/(1024*1024))*10) / 10

	ftsCacheMu.RLock()
	ftsEntries := len(ftsCacheMap)
	ftsCacheMu.RUnlock()

	hotTokMu.RLock()
	hotTokCnt := len(hotTokMap)
	hotTokMB := math.Round((float64(hotTokBytes)/(1024*1024))*10) / 10
	hotTokMu.RUnlock()

	tocTitleCacheMu.RLock()
	tocEntries := len(tocTitleCacheMap)
	tocTitleCacheMu.RUnlock()

	homeCacheMu.RLock()
	homeAgeSec := -1
	if !homeCacheAt.IsZero() {
		homeAgeSec = int(time.Since(homeCacheAt).Seconds())
	}
	homeCacheMu.RUnlock()

	featuredCacheMu.RLock()
	booksAgeSec := -1
	if !featuredCacheAt.IsZero() {
		booksAgeSec = int(time.Since(featuredCacheAt).Seconds())
	}
	featuredCacheMu.RUnlock()

	statsCacheMu.RLock()
	statsAgeSec := -1
	if !statsCacheAt.IsZero() {
		statsAgeSec = int(time.Since(statsCacheAt).Seconds())
	}
	statsCacheMu.RUnlock()

	hitRate := func(h, s, m uint64) float64 {
		tot := h + s + m
		if tot == 0 {
			return 100.0
		}
		return math.Round((float64(h+s)/float64(tot)*100.0)*10) / 10
	}

	cachesOut := object{
		"searchMeta": object{
			"loaded":       smLoaded,
			"blocks":       smBlocks,
			"ramMb":        math.Round((smRamMB+hotTokMB)*10) / 10,
			"hanvietIndex": hasHanVietNormIdx.Load(),
			"hotTokens":    hotTokCnt,
			"hotTokensMb":  hotTokMB,
		},
		"ftsCache": object{
			"entries": ftsEntries,
			"max":     ftsCacheMaxEntries,
			"hits":    obs.caches.FTSHits.Load(),
			"misses":  obs.caches.FTSMisses.Load(),
			"hitRate": hitRate(obs.caches.FTSHits.Load(), 0, obs.caches.FTSMisses.Load()),
		},
		"homeCache": object{
			"ageSec":  homeAgeSec,
			"hits":    obs.caches.HomeHits.Load(),
			"stale":   obs.caches.HomeStale.Load(),
			"misses":  obs.caches.HomeMisses.Load(),
			"hitRate": hitRate(obs.caches.HomeHits.Load(), obs.caches.HomeStale.Load(), obs.caches.HomeMisses.Load()),
		},
		"booksCache": object{
			"ageSec":  booksAgeSec,
			"hits":    obs.caches.BooksHits.Load(),
			"stale":   obs.caches.BooksStale.Load(),
			"misses":  obs.caches.BooksMisses.Load(),
			"hitRate": hitRate(obs.caches.BooksHits.Load(), obs.caches.BooksStale.Load(), obs.caches.BooksMisses.Load()),
		},
		"statsCache": object{
			"ageSec":  statsAgeSec,
			"hits":    obs.caches.StatsHits.Load(),
			"stale":   obs.caches.StatsStale.Load(),
			"misses":  obs.caches.StatsMisses.Load(),
			"hitRate": hitRate(obs.caches.StatsHits.Load(), obs.caches.StatsStale.Load(), obs.caches.StatsMisses.Load()),
		},
		"tocTitleCache": object{
			"entries": tocEntries,
			"max":     64,
			"hits":    obs.caches.TOCHits.Load(),
			"misses":  obs.caches.TOCMisses.Load(),
			"hitRate": hitRate(obs.caches.TOCHits.Load(), 0, obs.caches.TOCMisses.Load()),
		},
	}

	// Rate-limiter state
	gate.Lock()
	activeRLBuckets := len(limits)
	gate.Unlock()

	obs.rl.mu.Lock()
	rlHit := obs.rl.totalHit
	rlDenied := obs.rl.totalDenied
	rlByKey := make(map[string]uint64, len(obs.rl.byKey))
	for k, v := range obs.rl.byKey {
		rlByKey[k] = v
	}
	rlTopIPs := make([]kvCount, 0, len(obs.rl.topIPs))
	for k, v := range obs.rl.topIPs {
		rlTopIPs = append(rlTopIPs, kvCount{Key: k, Count: v})
	}
	obs.rl.mu.Unlock()
	sort.Slice(rlTopIPs, func(i, j int) bool { return rlTopIPs[i].Count > rlTopIPs[j].Count })
	if len(rlTopIPs) > 8 {
		rlTopIPs = rlTopIPs[:8]
	}

	// 12. Automatic SLO Health Alerts Engine
	type obsAlert struct {
		Severity string `json:"severity"` // "ok" | "warn" | "crit"
		Code     string `json:"code"`
		Title    string `json:"title"`
		Detail   string `json:"detail"`
	}
	var alerts []obsAlert
	if cgMax > 0 && cgUsed > 0 {
		pct := float64(cgUsed) / float64(cgMax) * 100
		if pct >= 85 {
			alerts = append(alerts, obsAlert{"crit", "ram_high", "RAM Container sắp chạm trần", fmt.Sprintf("Đang dùng %.0f MB / %.0f MB (%.1f%%)", float64(cgUsed)/(1<<20), float64(cgMax)/(1<<20), pct)})
		} else if pct >= 75 {
			alerts = append(alerts, obsAlert{"warn", "ram_warn", "RAM Container ở mức cao", fmt.Sprintf("Đang dùng %.0f MB / %.0f MB (%.1f%%)", float64(cgUsed)/(1<<20), float64(cgMax)/(1<<20), pct)})
		}
	}
	if diskFree > 0 && diskFree < 2*(1<<30) {
		alerts = append(alerts, obsAlert{"crit", "disk_low", "Ổ đĩa EC2 còn dưới 2 GiB", fmt.Sprintf("Chỉ còn %.2f GiB trống", float64(diskFree)/float64(1<<30))})
	}
	if dbWalBytes > 256*(1<<20) {
		alerts = append(alerts, obsAlert{"warn", "wal_large", "Tệp SQLite WAL đang lớn", fmt.Sprintf("WAL = %.1f MB (nên kiểm tra checkpoint)", float64(dbWalBytes)/(1<<20))})
	}
	if req5m >= 10 && float64(err5xx5m)/float64(req5m) > 0.02 {
		alerts = append(alerts, obsAlert{"crit", "err_5xx", "Tỷ lệ lỗi 5xx cao (5 phút qua)", fmt.Sprintf("%d / %d req (%.1f%%)", err5xx5m, req5m, float64(err5xx5m)/float64(req5m)*100)})
	}
	if hist5m.Count >= 10 && hist5m.percentile(95) > 800 {
		alerts = append(alerts, obsAlert{"warn", "lat_p95", "Độ trễ P95 API tăng cao (5 phút qua)", fmt.Sprintf("P95 = %.0f ms (mốc chuẩn ≤ 500ms)", hist5m.percentile(95))})
	}
	if searchP95 > 250 {
		alerts = append(alerts, obsAlert{"warn", "search_p95", "Tìm kiếm FTS5 P95 vượt ngưỡng", fmt.Sprintf("P95 = %.0f ms (mốc chuẩn ≤ 200ms)", searchP95)})
	}
	if runtime.NumGoroutine() > 350 {
		alerts = append(alerts, obsAlert{"warn", "goroutines", "Số lượng Goroutine cao bất thường", fmt.Sprintf("%d goroutines đang hoạt động", runtime.NumGoroutine())})
	}
	if dbSnap.takedownPending > 0 && dbSnap.takedownOldestHr >= 12 {
		alerts = append(alerts, obsAlert{"warn", "takedown_sla", "Yêu cầu gỡ bản quyền sắp chạm SLA 24h", fmt.Sprintf("%d yêu cầu chờ xử lý · lâu nhất %.1f giờ", dbSnap.takedownPending, dbSnap.takedownOldestHr)})
	}
	if len(degradedProviders) > 0 {
		alerts = append(alerts, obsAlert{"warn", "provider_degraded", "Nguồn truyện ngoài có tỷ lệ lỗi cao", strings.Join(degradedProviders, ", ")})
	}
	if rateLim5m >= 20 {
		alerts = append(alerts, obsAlert{"warn", "rate_spike", "Phát hiện lưu lượng chạm giới hạn tốc độ (429)", fmt.Sprintf("%d lượt chặn trong 5 phút qua", rateLim5m)})
	}
	if len(alerts) == 0 {
		alerts = append(alerts, obsAlert{"ok", "nominal", "Toàn bộ hệ thống hoạt động tối ưu", "RAM, Ổ đĩa, SQLite WAL, Tốc độ API, FTS5 Search & SLA bản quyền đều trong ngưỡng xanh."})
	}

	// Calculate last GC pause in ms
	lastGCPauseMs := 0.0
	if mem.NumGC > 0 {
		idx := (mem.NumGC + 255) % 256
		lastGCPauseMs = math.Round((float64(mem.PauseNs[idx])/1e6)*100) / 100
	}

	// DeltaSync live status
	deltaStat := getDeltaSyncStatus(ctx, db)

	return object{
		"generatedAt": nowT.UnixMilli(),
		"range":       rangeStr,
		"uptimeSec":   int64(time.Since(startedAt).Seconds()),
		"alerts":      alerts,
		"online": object{
			"now":            onlineNow,
			"active5m":       online5m,
			"active15m":      online15m,
			"loggedIn":       onlineLoggedIn,
			"bots5m":         bots5m,
			"beaconVerified": beaconVerified,
			"inFlight":       obs.activeInFlight.Load(),
			"peakInFlight":   obs.peakInFlight.Load(),
			"byPage":         mapToSortedList(byPage, 10),
			"byDevice":       byDevice,
			"byLang":         byLang,
			"byCountry":      mapToSortedList(byCountry, 8),
		},
		"totals": object{
			"rangePageviews":    rangePV,
			"rangeUnique":       rangeUnique,
			"rangeRequests":     rangeReqs,
			"rangeBots":         rangeBots,
			"rangeChapters":     rangeChapters,
			"rangeBookOpens":    rangeOpens,
			"rangeSearches":     rangeSearches,
			"rangeTranslations": rangeTrans,
			"rangeErrors4xx":    range4xx,
			"rangeErrors5xx":    range5xx,
			"rangeRateLimited":  rangeRL,
			"rangeBytesOut":     rangeBytes,
			"rangeMaxP95Ms":     rangeMaxP95,
			"globalApiP95Ms":    globalAPIP95,
			"globalApiP50Ms":    allAPIHist.percentile(50),
			"globalApiAvgMs":    allAPIHist.avg(),
			"bootRequests":      obs.totalRequests.Load(),
			"bootPageviews":     obs.totalPageviews.Load(),
			"bootChapters":      obs.totalChapters.Load(),
			"bootSearches":      obs.totalSearches.Load(),
			"bootTranslations":  obs.totalTranslates.Load(),
			"bootErrors5xx":     obs.totalErrors5xx.Load(),
			"bootBytesOut":      obs.totalBytesOut.Load(),
		},
		"series":          series,
		"latencyBuckets":  histBucketsOut,
		"routes":          routesOut,
		"rum":             rumOut,
		"providers":       providersOut,
		"topNovelsLive":   topNovelsLive,
		"topNovelsAll":    dbSnap.topReadNovelsDB,
		"topSearches":     topSearchesOut,
		"zeroSearches":    zeroSearchesOut,
		"topReferrers":    refs,
		"clientErrors":    cErrs,
		"users": object{
			"total":           dbSnap.usersTotal,
			"google":          dbSnap.usersGoogle,
			"email":           max(int64(0), dbSnap.usersTotal-dbSnap.usersGoogle),
			"activeSessions":  dbSnap.sessionsActive,
			"dau":             dbSnap.dauUsers,
			"wau":             dbSnap.wauUsers,
			"mau":             dbSnap.mauUsers,
			"shelfSaved":      dbSnap.shelfSavedTotal,
			"historyEntries":  dbSnap.historyTotal,
			"accountsEnabled": os.Getenv("ACCOUNTS_ENABLED") == "true",
		},
		"catalog": object{
			"novels":        dbSnap.novelsTotal,
			"multiSource":   dbSnap.novelsMultiSrc,
			"completed":     dbSnap.novelsCompleted,
			"sources":       dbSnap.sourcesTotal,
			"tocChapters":   dbSnap.tocChaptersTotal,
			"externalRanks": dbSnap.externalRanks,
		},
		"infra": object{
			"cpuPct":         cpuPct,
			"procCpuPct":     procCPU,
			"cpuCores":       runtime.NumCPU(),
			"load1":          load1,
			"load5":          load5,
			"load15":         load15,
			"hostMemTotal":    hostMemTotal,
			"hostMemAvail":    hostMemAvail,
			"cgroupMemUsed":   cgUsed,
			"cgroupFileCache": cgCache,
			"cgroupMemMax":    cgMax,
			"heapAlloc":      mem.HeapAlloc,
			"heapInuse":      mem.HeapInuse,
			"heapIdle":       mem.HeapIdle,
			"stackInuse":     mem.StackInuse,
			"memSys":         mem.Sys,
			"nextGC":         mem.NextGC,
			"numGC":          mem.NumGC,
			"lastGCPauseMs":  lastGCPauseMs,
			"gcCpuPct":       math.Round(mem.GCCPUFraction*10000) / 100,
			"goroutines":     runtime.NumGoroutine(),
			"openFDs":        openFDs,
			"maxFDs":         maxFDs,
			"goVersion":      runtime.Version(),
			"goos":           runtime.GOOS + "/" + runtime.GOARCH,
			"diskTotal":      diskTotal,
			"diskFree":       diskFree,
			"diskUsed":       diskUsed,
			"db":             dbStats,
			"dbWaitCount":    dbWaitCnt,
			"sysSeries":      sysSeries,
		},
		"caches": cachesOut,
		"security": object{
			"rateLimitChecks": rlHit,
			"rateLimitBlocks": rlDenied,
			"activeBuckets":   activeRLBuckets,
			"blocksByKey":     rlByKey,
			"topBlockedIPs":   rlTopIPs,
			"compliance":      dbSnap.compliance,
			"takedownPending": dbSnap.takedownPending,
			"takedownOldestH": dbSnap.takedownOldestHr,
			"feedbackNew":     dbSnap.feedbackNew,
			"zeroStorage":     true,
			"allowStream":     allowServerStream(),
		},
		"jobs": object{
			"deltaSync": deltaStat,
			"syncJobs":  dbSnap.crawlJobs,
		},
	}, nil
}

func adminObservabilityTraces(filter, query string) object {
	filter = strings.ToLower(strings.TrimSpace(filter))
	q := strings.ToLower(strings.TrimSpace(query))

	obs.mu.RLock()
	out := make([]ObsTrace, 0, min(obs.traceCount, 120))
	for i := 0; i < obs.traceCount; i++ {
		idx := (obs.traceHead - 1 - i + obsTraceRingSize) % obsTraceRingSize
		tr := obs.traces[idx]
		switch filter {
		case "slow":
			if tr.DurationMs < 200 {
				continue
			}
		case "error":
			if tr.Status < 400 {
				continue
			}
		case "chapter":
			if tr.Route != "GET /api/books/:id/:seq" {
				continue
			}
		case "search":
			if tr.Route != "GET /api/library?q=" {
				continue
			}
		case "book":
			if !strings.HasPrefix(tr.Route, "GET /api/books/:id") || tr.Route == "GET /api/books/:id/:seq" {
				continue
			}
		}
		if q != "" {
			if !strings.Contains(strings.ToLower(tr.TraceID), q) &&
				!strings.Contains(strings.ToLower(tr.Path), q) &&
				!strings.Contains(strings.ToLower(tr.Route), q) &&
				!strings.Contains(strings.ToLower(tr.Error), q) {
				continue
			}
		}
		out = append(out, tr)
		if len(out) >= 120 {
			break
		}
	}
	totalStored := obs.traceCount
	obs.mu.RUnlock()

	return object{
		"total": totalStored,
		"items": out,
	}
}

func adminObservabilityLogs(level, source, query string, sinceID uint64) object {
	level = strings.ToUpper(strings.TrimSpace(level))
	source = strings.ToLower(strings.TrimSpace(source))
	q := strings.ToLower(strings.TrimSpace(query))

	obs.mu.RLock()
	out := make([]ObsLog, 0, min(obs.logCount, 200))
	var newestID uint64
	for i := 0; i < obs.logCount; i++ {
		idx := (obs.logHead - 1 - i + obsLogRingSize) % obsLogRingSize
		lg := obs.logs[idx]
		if lg.ID > newestID {
			newestID = lg.ID
		}
		if sinceID > 0 && lg.ID <= sinceID {
			break
		}
		if level != "" && level != "ALL" && lg.Level != level {
			continue
		}
		if source != "" && source != "all" && lg.Source != source {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(lg.Message), q) && !strings.Contains(strings.ToLower(lg.TraceID), q) {
			continue
		}
		out = append(out, lg)
		if len(out) >= 200 {
			break
		}
	}
	totalStored := obs.logCount
	obs.mu.RUnlock()

	return object{
		"total":    totalStored,
		"newestId": newestID,
		"items":    out,
	}
}

// servePrometheusMetrics exposes GET /thanhtung/metrics in standard OpenMetrics / Prometheus text format.
func servePrometheusMetrics(w http.ResponseWriter, db *sql.DB) {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	var b bytes.Buffer

	fmt.Fprintf(&b, "# HELP thongtha_uptime_seconds Backend process uptime in seconds\n# TYPE thongtha_uptime_seconds gauge\nthongtha_uptime_seconds %.0f\n", time.Since(startedAt).Seconds())
	fmt.Fprintf(&b, "# HELP thongtha_http_requests_total Total HTTP requests processed since boot\n# TYPE thongtha_http_requests_total counter\nthongtha_http_requests_total %d\n", obs.totalRequests.Load())
	fmt.Fprintf(&b, "# HELP thongtha_pageviews_total Total browser pageviews recorded\n# TYPE thongtha_pageviews_total counter\nthongtha_pageviews_total %d\n", obs.totalPageviews.Load())
	fmt.Fprintf(&b, "# HELP thongtha_chapter_reads_total Total live chapter reads\n# TYPE thongtha_chapter_reads_total counter\nthongtha_chapter_reads_total %d\n", obs.totalChapters.Load())
	fmt.Fprintf(&b, "# HELP thongtha_searches_total Total FTS5 searches\n# TYPE thongtha_searches_total counter\nthongtha_searches_total %d\n", obs.totalSearches.Load())
	fmt.Fprintf(&b, "# HELP thongtha_http_errors_5xx_total Total HTTP 5xx errors\n# TYPE thongtha_http_errors_5xx_total counter\nthongtha_http_errors_5xx_total %d\n", obs.totalErrors5xx.Load())
	fmt.Fprintf(&b, "# HELP thongtha_inflight_requests Current in-flight HTTP requests\n# TYPE thongtha_inflight_requests gauge\nthongtha_inflight_requests %d\n", obs.activeInFlight.Load())
	fmt.Fprintf(&b, "# HELP thongtha_go_goroutines Current Go goroutines\n# TYPE thongtha_go_goroutines gauge\nthongtha_go_goroutines %d\n", runtime.NumGoroutine())
	fmt.Fprintf(&b, "# HELP thongtha_go_heap_bytes Go HeapAlloc bytes\n# TYPE thongtha_go_heap_bytes gauge\nthongtha_go_heap_bytes %d\n", mem.HeapAlloc)

	nowSec := time.Now().Unix()
	onlineNow := 0
	obs.mu.RLock()
	for _, v := range obs.visitors {
		if !v.isBot && nowSec-v.lastSeen <= 120 {
			onlineNow++
		}
	}
	fmt.Fprintf(&b, "# HELP thongtha_online_users Active human visitors in the last 2 minutes\n# TYPE thongtha_online_users gauge\nthongtha_online_users %d\n", onlineNow)
	fmt.Fprintf(&b, "# HELP thongtha_route_p95_ms Route P95 latency in milliseconds\n# TYPE thongtha_route_p95_ms gauge\n")
	for _, rm := range obs.routes {
		fmt.Fprintf(&b, "thongtha_route_p95_ms{route=%q} %.1f\n", rm.Route, rm.Hist.percentile(95))
	}
	obs.mu.RUnlock()

	if db != nil {
		ds := db.Stats()
		fmt.Fprintf(&b, "# HELP thongtha_db_open_connections Open SQL connections\n# TYPE thongtha_db_open_connections gauge\nthongtha_db_open_connections %d\n", ds.OpenConnections)
	}

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(b.Bytes())
}
