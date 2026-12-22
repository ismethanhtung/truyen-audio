package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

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
	case "/api/me", "/api/login", "/api/logout", "/api/register", "/api/google", "/api/shelf":
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("CDN-Cache-Control", "no-store")
		s.account(w, r)
		return
	case "/api/embed":
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("CDN-Cache-Control", "no-store")
		if r.Method != "POST" {
			w.WriteHeader(405)
			return
		}
		if !allowed(r, "embed", 30, time.Minute) {
			failure(w, 429, "Bạn đang nhúng hơi nhanh, vui lòng thử lại sau một phút.")
			return
		}
		var body struct {
			URL string `json:"url"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body) != nil || strings.TrimSpace(body.URL) == "" {
			failure(w, 400, "Vui lòng dán đường link truyện hợp lệ.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
		defer cancel()
		res, err := EmbedURL(ctx, s.DB, body.URL)
		if err != nil {
			var v validation
			if errors.As(err, &v) {
				failure(w, 400, string(v))
				return
			}
			failure(w, 502, err.Error())
			return
		}
		jsonResponse(w, 200, res)
		return
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		w.WriteHeader(405)
		return
	}
	vi := r.URL.Query().Get("lang") == "vi"
	withTokens := r.URL.Query().Get("tokens") == "1"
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
	case path == "/api/books":
		setEdgeCache(w, 60, 300, 600)
		result, err = ListFeaturedBooks(ctx, s.DB)
		if err != nil {
			result, err = rows(ctx, s.DB, booksQuery)
		}
	case path == "/api/dict/lookup":
		w.Header().Set("Cache-Control", "no-store")
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		var sid int
		fmt.Sscanf(r.URL.Query().Get("story"), "%d", &sid)
		result = lookupWord(q, sid)
	case chapterPath.MatchString(path):
		if withTokens {
			w.Header().Set("Cache-Control", "no-store")
		} else {
			setEdgeCache(w, 300, 3600, 86400)
		}
		m := chapterPath.FindStringSubmatch(path)
		nid, _ := strconv.ParseInt(m[1], 10, 64)
		sq, _ := strconv.Atoi(m[2])
		prefSrc, _ := strconv.ParseInt(r.URL.Query().Get("source"), 10, 64)
		result, err = GetNovelChapter(ctx, s.DB, nid, sq, prefSrc, vi, withTokens)
		if err == sql.ErrNoRows {
			result, err = book(ctx, s.DB, path, vi, withTokens)
		}
	case relatedPath.MatchString(path):
		setEdgeCache(w, 120, 600, 1800)
		nid, _ := strconv.ParseInt(relatedPath.FindStringSubmatch(path)[1], 10, 64)
		result, err = RelatedNovels(ctx, s.DB, nid)
		if err != nil {
			result, err = relatedBooks(ctx, s.DB, relatedPath.FindStringSubmatch(path)[1])
		}
	case bookPath.MatchString(path):
		forceRefresh := r.URL.Query().Get("refresh") == "1"
		if forceRefresh {
			w.Header().Set("Cache-Control", "no-store")
		} else {
			setEdgeCache(w, 60, 300, 600)
		}
		nid, _ := strconv.ParseInt(bookPath.FindStringSubmatch(path)[1], 10, 64)
		prefSrc, _ := strconv.ParseInt(r.URL.Query().Get("source"), 10, 64)
		result, err = GetNovelDetail(ctx, s.DB, nid, prefSrc, forceRefresh)
		if err == sql.ErrNoRows {
			result, err = book(ctx, s.DB, path, vi, false)
		}
	case path == "/api/library", sourcePath.MatchString(path):
		setEdgeCache(w, 30, 120, 300)
		if path == "/api/library" {
			result, err = ListUnifiedLibrary(ctx, s.DB, r.URL.Query())
			if err != nil {
				result, err = library(ctx, s.DB, r.URL.Query())
			}
		} else {
			key := strings.TrimPrefix(path, "/api/library/")
			var canonicalNovelID int64
			if qerr := s.DB.QueryRowContext(ctx, `
				SELECT ns.novel_id FROM novel_sources ns
				WHERE ns.external_id=? OR CONCAT(ns.provider,'_',ns.external_id)=?
				LIMIT 1`, key, key).Scan(&canonicalNovelID); qerr == nil && canonicalNovelID > 0 {
				result = object{"canonicalId": canonicalNovelID}
			} else {
				result, err = sourceBook(ctx, s.DB, key)
			}
		}
	case audioPath.MatchString(path):
		setEdgeCache(w, 86400, 604800, 86400)
		err = audio(ctx, s.DB, w, r, audioPath.FindStringSubmatch(path)[1])
		if err == nil {
			return
		}
	case coverPath.MatchString(path):
		setEdgeCache(w, 86400, 604800, 86400)
		err = cover(ctx, s.DB, w, coverPath.FindStringSubmatch(path)[1])
		if err == nil {
			return
		}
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
