package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"regexp"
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
	DB     *sql.DB
	Remote http.Handler
	Assets map[string]string
}

var audioPath = regexp.MustCompile("^/api/audio/([0-9]+)$")
var coverPath = regexp.MustCompile("^/api/books/([0-9]+)/cover$")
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
	if !strings.HasPrefix(path, "/api/") && !strings.HasPrefix(path, "/test/chapters/") {
		if file, ok := s.Assets[path]; ok && (r.Method == "GET" || r.Method == "HEAD") {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			if strings.HasSuffix(path, "/") {
				r.URL.Path = path + "index"
			}
			http.ServeFile(w, r, file)
			return
		}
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
		s.account(w, r)
		return
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		w.WriteHeader(405)
		return
	}
	vi := r.URL.Query().Get("lang") == "vi"
	if path == "/api/convert" {
		seq := r.URL.Query().Get("chapter")
		if !validID(seq) {
			failure(w, 400, "Chương không hợp lệ")
			return
		}
		path = "/api/books/2/" + seq
		vi = true
	}
	if m := oldChapter.FindStringSubmatch(path); m != nil {
		path = "/api/books/2/" + m[1]
	}
	if path == "/test/chapters/index.json" {
		path = "/api/books/2"
	}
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
		result, err = stories(ctx, s.DB)
	case path == "/api/books":
		result, err = rows(ctx, s.DB, booksQuery)
	case bookPath.MatchString(path), chapterPath.MatchString(path):
		result, err = book(ctx, s.DB, path, vi)
	case path == "/api/library", sourcePath.MatchString(path):
		w.Header().Set("Cache-Control", "public, max-age=30, s-maxage=60")
		if path == "/api/library" {
			result, err = library(ctx, s.DB, r.URL.Query())
		} else {
			result, err = sourceBook(ctx, s.DB, strings.TrimPrefix(path, "/api/library/"))
		}
	case audioPath.MatchString(path):
		err = audio(ctx, s.DB, w, r, audioPath.FindStringSubmatch(path)[1])
		if err == nil {
			return
		}
	case coverPath.MatchString(path):
		err = cover(ctx, s.DB, w, coverPath.FindStringSubmatch(path)[1])
		if err == nil {
			return
		}
	case pagePath.MatchString(path):
		var pages []map[string]any
		pages, err = rows(ctx, s.DB, "SELECT * FROM pages WHERE id=?", pagePath.FindStringSubmatch(path)[1])
		if err == nil && len(pages) == 0 {
			jsonResponse(w, 404, struct{}{})
			return
		}
		if err == nil {
			result = pages[0]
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

func jsonResponse(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func ReadAssets(path string) (map[string]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var files map[string]string
	err = json.Unmarshal(b, &files)
	return files, err
}
