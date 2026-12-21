package main

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var sourcePath = regexp.MustCompile(`^/api/library/txt\d{1,10}$`)
var sourceNovel = regexp.MustCompile(`^/truyen/txt\d{1,10}$`)

func validID(id string) bool {
	n, e := strconv.ParseUint(id, 10, 53)
	return e == nil && n > 0 && id[0] != '0'
}

func (s Server) view(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/thanhtung" || strings.HasPrefix(path, "/thanhtung/") {
		if path == "/thanhtung" && r.Method == "GET" {
			s.serveSPA(w, r)
			return
		}
		if s.Remote != nil {
			s.Remote.ServeHTTP(w, r)
		} else {
			s.admin(w, r)
		}
		return
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if sourceNovel.MatchString(path) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	}
	if s.DistDir != "" {
		clean := filepath.Clean(strings.TrimPrefix(path, "/"))
		if clean != "." && !strings.HasPrefix(clean, "..") {
			candidate := filepath.Join(s.DistDir, clean)
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				http.ServeFile(w, r, candidate)
				return
			}
		}
	}
	s.serveSPA(w, r)
}

func (s Server) serveSPA(w http.ResponseWriter, r *http.Request) {
	if s.DistDir == "" {
		http.NotFound(w, r)
		return
	}
	index := filepath.Join(s.DistDir, "index.html")
	if _, err := os.Stat(index); err != nil {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, index)
}
