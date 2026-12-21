package httpapi

import (
	"database/sql"
	"net/http"
	"net/http/httputil"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var oldChapter = regexp.MustCompile(`^/test/chapters/(\d+)\.json$`)
var sourcePath = regexp.MustCompile(`^/api/library/txt\d{1,10}$`)
var novel = regexp.MustCompile(`^/truyen/([1-9]\d*)(/chuong/([1-9]\d*))?$`)
var sourceNovel = regexp.MustCompile(`^/truyen/txt\d{1,10}$`)
var legacy = map[string]string{"/fanqie/search.html": "/tim-kiem", "/fanqie/rank.html": "/bang-xep-hang", "/fanqie/library.html": "/thu-vien", "/test/ben-ke": "/test/ben-ke/", "/test/kiem-lai.html": "/truyen/2", "/css/": "/css"}

func validID(id string) bool {
	n, e := strconv.ParseUint(id, 10, 53)
	return e == nil && n > 0 && id[0] != '0'
}
func (s Server) view(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/thanhtung" || strings.HasPrefix(path, "/thanhtung/") {
		if s.Remote != nil {
			s.devAdmin(w, r)
		} else {
			s.admin(w, r)
		}
		return
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		w.WriteHeader(405)
		return
	}
	q := r.URL.Query()
	redirect := func(to string) {
		if r.URL.RawQuery != "" {
			to += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, to, 308)
	}
	if loc := legacy[path]; loc != "" {
		redirect(loc)
		return
	}
	if path == "/test/book.html" && validID(q.Get("id")) {
		http.Redirect(w, r, "/truyen/"+q.Get("id"), 308)
		return
	}
	if path == "/test/read.html" {
		id, n := q.Get("book"), q.Get("c")
		if id == "" {
			id = "2"
		}
		if n == "" {
			n = "1"
		}
		if validID(id) && validID(n) {
			to := "/truyen/" + id + "/chuong/" + n
			query := url.Values{}
			if q.Get("lang") != "vi" {
				query.Set("lang", "zh")
			}
			if validID(q.Get("p")) {
				query.Set("p", q.Get("p"))
			}
			if len(query) > 0 {
				to += "?" + query.Encode()
			}
			http.Redirect(w, r, to, 308)
			return
		}
	}
	clean := strings.TrimSuffix(path, "/")
	if clean != path && clean != "" && (s.Assets[clean] != "" || novel.MatchString(clean) || sourceNovel.MatchString(clean)) {
		redirect(clean)
		return
	}
	if sourceNovel.MatchString(path) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		http.ServeFile(w, r, ".generated/book.html")
		return
	}
	if m := novel.FindStringSubmatch(path); m != nil && validID(m[1]) && (m[3] == "" || validID(m[3])) {
		if s.DB != nil {
			var id int
			err := s.DB.QueryRowContext(r.Context(), "SELECT id FROM stories WHERE id=?", m[1]).Scan(&id)
			if err == sql.ErrNoRows {
				http.NotFound(w, r)
				return
			}
			if err != nil {
				respond(w, nil, err)
				return
			}
		}
		file := "book"
		if m[3] != "" {
			file = "reader"
		}
		http.ServeFile(w, r, ".generated/"+file+".html")
		return
	}
	http.NotFound(w, r)
}
func (s Server) devAdmin(w http.ResponseWriter, r *http.Request) {
	host := r.Host
	addr := r.Context().Value(http.LocalAddrContextKey)
	if addr == nil {
		w.WriteHeader(403)
		return
	}
	port := strings.TrimPrefix(addr.(interface{ String() string }).String(), "127.0.0.1:")
	if (host != "localhost:"+port && host != "127.0.0.1:"+port && host != "[::1]:"+port) || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+host) || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		w.WriteHeader(403)
		return
	}
	target, _ := url.Parse("https://truyen-api.thanhtung.xyz")
	proxy := &httputil.ReverseProxy{ErrorHandler: proxyError, Rewrite: func(p *httputil.ProxyRequest) {
		p.SetURL(target)
		h := http.Header{}
		h.Set("Origin", target.String())
		h.Set("Content-Type", p.In.Header.Get("Content-Type"))
		p.Out.Header = h
		if c, err := r.Cookie("story_admin"); err == nil {
			p.Out.AddCookie(c)
		}
	}}
	if r.Method == "GET" && r.URL.Path == "/thanhtung" {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		if c, e := r.Cookie("story_admin"); e == nil {
			req, _ := http.NewRequestWithContext(r.Context(), "GET", target.String()+"/thanhtung/session", nil)
			req.AddCookie(c)
			resp, e := http.DefaultClient.Do(req)
			if e == nil {
				resp.Body.Close()
				if resp.StatusCode == 200 {
					http.ServeFile(w, r, ".generated/studio.html")
					return
				}
			}
		}
		http.ServeFile(w, r, ".generated/login.html")
		return
	}
	proxy.ServeHTTP(w, r)
}
