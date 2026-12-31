package main

import (
	"compress/gzip"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var gzipWriterPool = sync.Pool{
	New: func() any {
		gw, _ := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)
		return gw
	},
}

type gzipResponseWriter struct {
	http.ResponseWriter
	gw          *gzip.Writer
	wroteHeader bool
	compressing bool
	isHead      bool
}

func (g *gzipResponseWriter) WriteHeader(code int) {
	if g.wroteHeader {
		return
	}
	g.wroteHeader = true
	h := g.Header()
	if !g.isHead && code != http.StatusNoContent && code != http.StatusNotModified && h.Get("Content-Encoding") == "" {
		ct := h.Get("Content-Type")
		if strings.Contains(ct, "application/json") || strings.Contains(ct, "text/") {
			h.Del("Content-Length")
			h.Set("Content-Encoding", "gzip")
			h.Add("Vary", "Accept-Encoding")
			g.compressing = true
		}
	}
	g.ResponseWriter.WriteHeader(code)
}

func (g *gzipResponseWriter) Write(b []byte) (int, error) {
	if !g.wroteHeader {
		g.WriteHeader(http.StatusOK)
	}
	if g.isHead {
		return len(b), nil
	}
	if g.compressing {
		return g.gw.Write(b)
	}
	return g.ResponseWriter.Write(b)
}

func (g *gzipResponseWriter) Flush() {
	if g.compressing && g.gw != nil {
		_ = g.gw.Flush()
	}
	if f, ok := g.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (g *gzipResponseWriter) Close() {
	if g.compressing && g.gw != nil {
		_ = g.gw.Close()
	}
}

// The dev API never receives Studio cookies, local origins or forwarded headers.
func Remote(target *url.URL) http.Handler {
	return &httputil.ReverseProxy{
		ErrorHandler: proxyError,
		Transport:    &http.Transport{ResponseHeaderTimeout: 90 * time.Second, DisableCompression: true, IdleConnTimeout: 90 * time.Second},
		Rewrite: func(p *httputil.ProxyRequest) {
			p.SetURL(target)
			h := http.Header{}
			for _, k := range []string{"Content-Type", "Range", "Authorization"} {
				if v := p.Out.Header.Get(k); v != "" {
					h.Set(k, v)
				}
			}
			p.Out.Header = h
		}, ModifyResponse: func(res *http.Response) error {
			res.Header.Del("Set-Cookie")
			return nil
		}}
}

func proxyError(w http.ResponseWriter, r *http.Request, _ error) {
	if r.Context().Err() != nil {
		return
	}
	jsonResponse(w, http.StatusBadGateway, map[string]string{"error": "Không kết nối được dịch vụ."})
}

type Server struct {
	DB      *sql.DB
	Remote  http.Handler
	DistDir string
}

var audioPath = regexp.MustCompile("^/api/audio/([0-9]+)$")
var coverPath = regexp.MustCompile("^/api/books/([0-9]+)/cover$")
var relatedPath = regexp.MustCompile("^/api/books/([0-9]+)/related$")
var chapterPath = regexp.MustCompile("^/api/books/([0-9]+)/([0-9]+)$")
var bookPath = regexp.MustCompile("^/api/books/([0-9]+)$")
var pagePath = regexp.MustCompile("^/api/pages/([a-z0-9]+)$")

func (s Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	obs.wrapHTTP(w, r, s.serveHTTPInner)
}

func (s Server) serveHTTPInner(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Thongtha-Backend", "go")
	path := r.URL.Path
	if strings.Contains(path, "..") || strings.ContainsAny(path, "\\\x00") || r.URL.RawPath != "" {
		http.NotFound(w, r)
		return
	}
	if !strings.HasPrefix(path, "/api/") {
		s.view(w, r)
		return
	}
	// Pooled gzip compression for all /api/* JSON/text responses (cuts /api/home, /api/library, TOC & chapter wire size by ~85%!).
	// Pre-compressed /api/dict/* endpoints already set Content-Encoding before WriteHeader so gzipResponseWriter skips double-compression.
	if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") && !strings.HasPrefix(path, "/api/dict/") && s.Remote == nil {
		gw := gzipWriterPool.Get().(*gzip.Writer)
		gw.Reset(w)
		grw := &gzipResponseWriter{ResponseWriter: w, gw: gw, isHead: r.Method == http.MethodHead}
		defer func() {
			grw.Close()
			gw.Reset(io.Discard)
			gzipWriterPool.Put(gw)
		}()
		w = grw
	} else if r.Method == http.MethodHead && s.Remote == nil {
		w = &gzipResponseWriter{ResponseWriter: w, isHead: true}
	}
	// Always serve static dictionary assets even when proxying catalog to remote in -dev mode.
	// Proxy /api/policy and /api/moderation to s.Remote in -dev mode so live EC2 counters are shown!
	switch path {
	case "/api/policy":
		if s.Remote == nil {
			w.Header().Set("Cache-Control", "no-store")
			jsonResponse(w, 200, getSystemPolicy(r.Context(), s.DB))
			return
		}
	case "/api/dict/bundle":
		serveDictAsset(w, r, "bundle.tsv", "text/tab-separated-values; charset=utf-8")
		return
	case "/api/dict/hanviet":
		serveDictAsset(w, r, "HanViet.txt", "text/plain; charset=utf-8")
		return
	case "/api/dict/blacklist":
		serveDictAsset(w, r, "Blacklist.txt", "text/plain; charset=utf-8")
		return
	case "/api/dict/overrides":
		if s.Remote != nil {
			w.Header().Set("Cache-Control", "public, max-age=300")
			jsonResponse(w, 200, serveDictOverrides(r.Context(), nil, 0))
			return
		}
	case "/api/takedown":
		if s.Remote != nil {
			handleTakedown(w, r, nil)
			return
		}
	case "/api/feedback":
		if s.Remote != nil {
			handleFeedback(w, r, nil)
			return
		}
	}
	if s.Remote != nil {
		s.Remote.ServeHTTP(w, r)
		return
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	if r.Method == "OPTIONS" {
		w.WriteHeader(204)
		return
	}
	switch path {
	case "/api/me", "/api/me/delete", "/api/login", "/api/logout", "/api/register", "/api/google", "/api/shelf":
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("CDN-Cache-Control", "no-store")
		s.account(w, r)
		return
	case "/api/t":
		handleTelemetryBeacon(w, r)
		return
	case "/api/takedown":
		handleTakedown(w, r, s.DB)
		return
	case "/api/feedback":
		handleFeedback(w, r, s.DB)
		return
	case "/api/embed":
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("CDN-Cache-Control", "no-store")
		failure(w, http.StatusForbidden, "Tính năng nhúng link công khai đã được tắt để tuân thủ Nghị định 147/2024/NĐ-CP và chính sách bản quyền. Bạn có thể sử dụng Trình đọc tệp cục bộ (.TXT) ngay trên máy của mình.")
		return
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		w.WriteHeader(405)
		return
	}
	vi := r.URL.Query().Get("lang") == "vi"
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	var err error
	var result any
	switch {
	case path == "/api/health":
		var status string
		var populated bool
		err = s.DB.QueryRowContext(ctx, "SELECT 'ok', EXISTS(SELECT id FROM stories LIMIT 1)").Scan(&status, &populated)
		if err == nil {
			w.Write([]byte(status))
			return
		}
	case path == "/api/stories":
		setEdgeCache(w, 60, 300, 600)
		result, err = stories(ctx, s.DB)
	case path == "/api/home":
		setEdgeCache(w, 60, 300, 600)
		result, err = GetHomeShelves(ctx, s.DB)
	case path == "/api/books":
		if ids := strings.TrimSpace(r.URL.Query().Get("ids")); ids != "" {
			w.Header().Set("Cache-Control", "private, max-age=30")
			w.Header().Set("CDN-Cache-Control", "no-store")
			result, err = ListBooksByIDs(ctx, s.DB, ids)
		} else {
			setEdgeCache(w, 60, 300, 600)
			result, err = ListFeaturedBooks(ctx, s.DB)
			if err != nil {
				result, err = rows(ctx, s.DB, booksQuery)
			}
		}
	case path == "/api/policy":
		w.Header().Set("Cache-Control", "no-store")
		result = getSystemPolicy(ctx, s.DB)
	case path == "/api/stats":
		setEdgeCache(w, 60, 120, 300)
		result, err = GetLibraryStats(ctx, s.DB)
	case path == "/api/moderation":
		w.Header().Set("Cache-Control", "public, max-age=30")
		var pg int
		fmt.Sscanf(r.URL.Query().Get("page"), "%d", &pg)
		result, err = listPublicModerationLog(ctx, s.DB, r.URL.Query().Get("reason"), r.URL.Query().Get("q"), pg)
	case path == "/api/dict/bundle":
		serveDictAsset(w, r, "bundle.tsv", "text/tab-separated-values; charset=utf-8")
		return
	case path == "/api/dict/hanviet":
		serveDictAsset(w, r, "HanViet.txt", "text/plain; charset=utf-8")
		return
	case path == "/api/dict/blacklist":
		serveDictAsset(w, r, "Blacklist.txt", "text/plain; charset=utf-8")
		return
	case path == "/api/dict/overrides":
		w.Header().Set("Cache-Control", "public, max-age=300")
		var sid int
		fmt.Sscanf(r.URL.Query().Get("story"), "%d", &sid)
		result = serveDictOverrides(ctx, s.DB, sid)
	case path == "/api/dict/lookup":
		w.Header().Set("Cache-Control", "no-store")
		if !allowed(r, "dict-lookup", 120, time.Minute) {
			failure(w, http.StatusTooManyRequests, "Bạn tra từ quá nhanh, vui lòng thử lại sau ít giây.")
			return
		}
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		var sid int
		fmt.Sscanf(r.URL.Query().Get("story"), "%d", &sid)
		result = lookupWord(q, sid)
	case chapterPath.MatchString(path):
		// Layer 5 & 6: Strict zero-cache headers + raw Chinese text only (translation runs client-side).
		w.Header().Set("Cache-Control", "private, no-store, no-cache, must-revalidate")
		w.Header().Set("CDN-Cache-Control", "no-store")
		if !allowed(r, "chapter-read", 60, time.Minute) {
			failure(w, http.StatusTooManyRequests, "Bạn mở chương quá nhanh, vui lòng chậm lại một chút để bảo vệ nguồn đọc.")
			return
		}
		m := chapterPath.FindStringSubmatch(path)
		nid, _ := strconv.ParseInt(m[1], 10, 64)
		sq, _ := strconv.Atoi(m[2])
		prefSrc, _ := strconv.ParseInt(r.URL.Query().Get("source"), 10, 64)
		result, err = GetNovelChapter(ctx, s.DB, nid, sq, prefSrc, false, false)
		if errors.Is(err, errContentBlocked) || errors.Is(err, errRightsBlocked) {
			failure(w, http.StatusUnavailableForLegalReasons, err.Error())
			return
		}
		if err == sql.ErrNoRows {
			result, err = book(ctx, s.DB, path, false, false)
		}
	case relatedPath.MatchString(path):
		setEdgeCache(w, 120, 600, 1800)
		nid, _ := strconv.ParseInt(relatedPath.FindStringSubmatch(path)[1], 10, 64)
		result, err = RelatedNovels(ctx, s.DB, nid)
		if err != nil {
			result, err = relatedBooks(ctx, s.DB, relatedPath.FindStringSubmatch(path)[1])
		}
	case bookPath.MatchString(path):
		w.Header().Set("Cache-Control", "private, no-store, no-cache, must-revalidate")
		w.Header().Set("CDN-Cache-Control", "no-store")
		forceRefresh := r.URL.Query().Get("refresh") == "1"
		if forceRefresh && !allowed(r, "toc-refresh", 10, time.Minute) {
			failure(w, http.StatusTooManyRequests, "Bạn làm mới mục lục quá nhanh, vui lòng thử lại sau ít phút.")
			return
		}
		fastSnapshot := r.URL.Query().Get("fast") == "1" && !forceRefresh
		metaOnly := r.URL.Query().Get("meta") == "1" && !forceRefresh && !fastSnapshot
		nid, _ := strconv.ParseInt(bookPath.FindStringSubmatch(path)[1], 10, 64)
		prefSrc, _ := strconv.ParseInt(r.URL.Query().Get("source"), 10, 64)
		result, err = GetNovelDetailMode(ctx, s.DB, nid, prefSrc, forceRefresh, fastSnapshot, metaOnly)
		if err == sql.ErrNoRows {
			result, err = book(ctx, s.DB, path, vi, false)
		}
	case path == "/api/library", sourcePath.MatchString(path):
		if strings.TrimSpace(r.URL.Query().Get("q")) != "" && !allowed(r, "search", 90, time.Minute) {
			w.Header().Set("Cache-Control", "no-store")
			failure(w, http.StatusTooManyRequests, "Bạn tìm kiếm quá nhanh, vui lòng đợi vài giây rồi thử lại.")
			return
		}
		setEdgeCache(w, 30, 120, 300)
		if path == "/api/library" {
			result, err = ListUnifiedLibrary(ctx, s.DB, r.URL.Query())
			if err != nil {
				result, err = library(ctx, s.DB, r.URL.Query())
			}
		} else {
			key := strings.TrimPrefix(path, "/api/library/")
			var canonicalNovelID int64
			qSQL := `SELECT ns.novel_id FROM novel_sources ns WHERE ns.external_id=? OR CONCAT(ns.provider,'_',ns.external_id)=? LIMIT 1`
			if isSQLite() {
				qSQL = `SELECT ns.novel_id FROM novel_sources ns WHERE ns.external_id=? OR (ns.provider || '_' || ns.external_id)=? LIMIT 1`
			}
			if qerr := s.DB.QueryRowContext(ctx, qSQL, key, key).Scan(&canonicalNovelID); qerr == nil && canonicalNovelID > 0 {
				result = object{"canonicalId": canonicalNovelID}
			} else {
				result, err = sourceBook(ctx, s.DB, key)
			}
		}
	case audioPath.MatchString(path):
		w.Header().Set("Cache-Control", "no-store")
		failure(w, http.StatusGone, "Tính năng âm thanh (Audio) đã được ngừng cung cấp để tuân thủ chính sách bản quyền.")
		return
	case coverPath.MatchString(path):
		w.Header().Set("Cache-Control", "no-store")
		failure(w, http.StatusGone, "Hệ thống sử dụng danh mục thuần chữ và không lưu trữ hay phát ảnh bìa gốc.")
		return
	case pagePath.MatchString(path):
		var chapters []map[string]any
		chapters, err = rows(ctx, s.DB, "SELECT * FROM chapters WHERE id=?", pagePath.FindStringSubmatch(path)[1])
		if err == nil && len(chapters) == 0 {
			jsonResponse(w, 404, struct{}{})
			return
		}
		if err == nil {
			result = chapters[0]
		}
	default:
		http.NotFound(w, r)
		return
	}
	if err == sql.ErrNoRows {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Database unavailable", 500)
		return
	}
	jsonResponse(w, 200, result)
}

func setEdgeCache(w http.ResponseWriter, browserSec, edgeSec, swrSec int) {
	w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%d, s-maxage=%d, stale-while-revalidate=%d", browserSec, edgeSec, swrSec))
	w.Header().Set("CDN-Cache-Control", fmt.Sprintf("public, max-age=%d, stale-while-revalidate=%d", edgeSec, swrSec))
}

func jsonResponse(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}
