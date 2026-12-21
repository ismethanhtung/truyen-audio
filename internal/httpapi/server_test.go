package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func mockServer(t *testing.T) (Server, sqlmock.Sqlmock) {
	t.Helper()
	db, m, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := m.ExpectationsWereMet(); err != nil {
			t.Error(err)
		}
		db.Close()
	})
	return Server{DB: db}, m
}

func TestRange(t *testing.T) {
	for _, tt := range []struct {
		raw        string
		start, end int64
		ok         bool
	}{
		{"bytes=0-0", 0, 0, true}, {"bytes=5-", 5, 9, true}, {"bytes=-2", 8, 9, true}, {"bytes=-20", 0, 9, true}, {"bytes=1-90", 1, 9, true},
		{"bytes=-0", 0, 0, false}, {"bytes=10-", 0, 0, false}, {"bytes=0-3,6-7", 0, 0, false}, {"bytes=4-2", 0, 0, false}, {"bytes=-", 0, 0, false}, {"bytes=9223372036854775808-", 0, 0, false},
	} {
		a, b, ok := byteRange(tt.raw, 10)
		if ok != tt.ok || ok && (a != tt.start || b != tt.end) {
			t.Errorf("%s: %d-%d %t", tt.raw, a, b, ok)
		}
	}
}

func TestAudio(t *testing.T) {
	s, m := mockServer(t)
	for _, tt := range []struct {
		method, header     string
		status             int
		body, contentRange string
	}{
		{"GET", "bytes=1-3", 206, "abc", "bytes 1-3/10"}, {"HEAD", "bytes=-2", 206, "", "bytes 8-9/10"}, {"GET", "bytes=10-", 416, "", "bytes */10"},
	} {
		m.ExpectQuery("SELECT c.asset").WithArgs("7").WillReturnRows(sqlmock.NewRows([]string{"asset", "mime", "size"}).AddRow("hash", "audio/wav", 10))
		if tt.body != "" {
			m.ExpectQuery("SELECT SUBSTRING").WithArgs(2, 3, "hash").WillReturnRows(sqlmock.NewRows([]string{"packed"}).AddRow([]byte("abc")))
		}
		r := httptest.NewRequest(tt.method, "/api/audio/7", nil)
		r.Header.Set("Range", tt.header)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != tt.status || w.Body.String() != tt.body || w.Header().Get("Content-Range") != tt.contentRange {
			t.Errorf("%s: %v", tt.header, w)
		}
	}
}

func TestStories(t *testing.T) {
	s, m := mockServer(t)
	m.ExpectQuery("SELECT s.id,s.title").WillReturnRows(sqlmock.NewRows([]string{"id", "title", "author", "page", "chapter", "seq", "audio", "kind"}).
		AddRow(1, "Mưa", "An", "a1", "Một", 1, nil, nil).AddRow(1, "Mưa", "An", "a2", "Hai", 2, 9, "TXT").AddRow(2, "Nắng", "B", nil, nil, nil, nil, nil))
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/api/stories", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"chapters":[]`) || !strings.Contains(w.Body.String(), `"audio":9`) || !strings.Contains(w.Body.String(), `"audio":null`) {
		t.Fatal(w)
	}
}
func TestRoutes(t *testing.T) {
	s, m := mockServer(t)
	m.ExpectQuery("SELECT 'ok'").WillReturnRows(sqlmock.NewRows([]string{"status", "populated"}).AddRow("ok", true))
	m.ExpectQuery("SELECT s.id").WillReturnRows(sqlmock.NewRowsWithColumnDefinition(sqlmock.NewColumn("id").OfType("INT", 0), sqlmock.NewColumn("title").OfType("VARCHAR", ""), sqlmock.NewColumn("chars").OfType("DECIMAL", 0)).AddRow(7, "Sách", "123"))
	m.ExpectQuery("SELECT COALESCE").WithArgs("7").WillReturnRows(sqlmock.NewRows([]string{"cover"}).AddRow([]byte("png")))
	m.ExpectQuery("SELECT \\* FROM pages").WithArgs("abc").WillReturnRows(sqlmock.NewRows([]string{"id"}))
	for _, tt := range []struct {
		url    string
		status int
		body   string
	}{
		{"/api/health", 200, "ok"}, {"/api/books", 200, `[{"chars":123,"id":7,"title":"Sách"}]`}, {"/api/books/7/cover", 200, "png"}, {"/api/pages/abc", 404, "{}"}, {"/api/unknown", 404, "404 page not found"}, {"/api/../.env", 404, "404 page not found"},
	} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", tt.url, nil))
		if w.Code != tt.status || strings.TrimSpace(w.Body.String()) != tt.body {
			t.Errorf("%s: %v", tt.url, w)
		}
	}
}

func TestPublishedChapters(t *testing.T) {
	s, m := mockServer(t)
	for _, tt := range []struct {
		title, quality, lang, body string
		status                     int
	}{
		{"Chương", "ok", "vi", "nội dung", 200}, {"Chương", "placeholder", "vi", "", 200}, {"中文", "ok", "vi", "bản biên tập", 200}, {"中文", "ok", "zh", "nội dung", 200},
	} {
		m.ExpectQuery("SELECT id AS page,seq AS id,.*published=1").WithArgs("7", "2").WillReturnRows(sqlmock.NewRows([]string{"title", "body", "quality"}).AddRow(tt.title, "nội dung", tt.quality))
		if tt.title == "中文" && tt.lang == "vi" {
			m.ExpectQuery("SELECT title,body,engine,version").WillReturnRows(sqlmock.NewRows([]string{"title", "body", "engine", "version"}).AddRow("Tên", "bản biên tập", "edited", "1"))
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", "/api/books/7/2?lang="+tt.lang, nil))
		if w.Code != tt.status || tt.status == 200 && !strings.Contains(w.Body.String(), `"body":"`+tt.body+`"`) {
			t.Fatal(w)
		}
	}
}

func TestBookDetail(t *testing.T) {
	s, m := mockServer(t)
	for _, title := range []string{"Đêm", "中文"} {
		m.ExpectQuery("SELECT s.id.*WHERE s.id=\\? GROUP BY s.id").WithArgs("2").WillReturnRows(sqlmock.NewRows([]string{"title"}).AddRow("Sách"))
		m.ExpectQuery("SELECT seq AS id.*published=1 ORDER BY seq").WithArgs("2").WillReturnRows(sqlmock.NewRows([]string{"title"}).AddRow(title))
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", "/api/books/2", nil))
		if title == "中文" && w.Code != 200 {
			t.Fatal("missing translated detail")
		}
		if title == "Đêm" && (w.Code != 200 || !strings.Contains(w.Body.String(), `"chapters":[{"title":"Đêm"}]`)) {
			t.Fatal(w)
		}
	}
}
