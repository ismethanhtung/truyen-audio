package httpapi

import (
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"golang.org/x/crypto/scrypt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestMySQL(t *testing.T) {
	if os.Getenv("TT_TEST_MYSQL") != "1" {
		t.Skip("requires isolated local tt_test database")
	}
	db, e := sql.Open("mysql", "tt_test:local-fixture-only@tcp(127.0.0.1:33321)/tt_test?charset=utf8mb4")
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	t.Setenv("ACCOUNTS_ENABLED", "true")
	t.Setenv("ADMIN_PASSWORD", "fixture-only")
	s := Server{DB: db}
	var token, cookie string
	req := func(path, body string, expected int) string {
		method := "GET"
		if body != "" {
			method = "POST"
		}
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Cookie", cookie)
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != expected {
			t.Fatalf("%s %d: %.150s", path, w.Code, w.Body.String())
		}
		if c := w.Header().Get("Set-Cookie"); c != "" {
			cookie = strings.Split(c, ";")[0]
		}
		return w.Body.String()
	}
	req("/thanhtung/books", "{}", 401)
	req("/thanhtung/login", `{"password":"fixture-only"}`, 200)
	stamp := fmt.Sprint(time.Now().UnixNano())
	book := `{"title":"Đêm ` + stamp + `","author":"An","text":"Chương 1\nThử\nChương 2\nMưa"}`
	req("/thanhtung/preview", book, 200)
	req("/thanhtung/save", book, 201)
	req("/thanhtung/save", book, 400)
	var id int
	if e = db.QueryRow("SELECT id FROM stories WHERE title=?", "Đêm "+stamp).Scan(&id); e != nil {
		t.Fatal(e)
	}
	req("/api/books", "", 200)
	req(fmt.Sprintf("/api/books/%d", id), "", 200)
	req("/api/library?q=%25", "", 200)
	req("/thanhtung/catalog2/list", "{}", 200)
	req("/thanhtung/import/status", "{}", 200)
	req("/thanhtung/import/start", `{"links":"http://127.0.0.1","rights":true}`, 400)
	pass := "a secure fixture"
	salt := "0123456789abcdef0123456789abcdef"
	derived, _ := scrypt.Key([]byte(pass), []byte(salt), 32768, 8, 3, 64)
	_, e = db.Exec("INSERT INTO users(email,hash) VALUES(?,?)", stamp+"@example.org", salt+":"+hex.EncodeToString(derived))
	if e != nil {
		t.Fatal(e)
	}
	login := func(mode, name string) {
		var u struct {
			Token string
			Items []object
		}
		e = json.Unmarshal([]byte(req("/api/"+mode, fmt.Sprintf(`{"email":"%s@example.org","password":"%s"}`, name, pass), 200)), &u)
		if e != nil || u.Token == "" || len(u.Items) != 0 {
			t.Fatal("identity isolation")
		}
		token = u.Token
	}
	login("login", stamp)
	req("/api/shelf", fmt.Sprintf(`{"story":%d,"saved":true}`, id), 200)
	req("/api/shelf", fmt.Sprintf(`{"story":%d,"page":"s%dc2","paragraph":4}`, id, id), 200)
	if !strings.Contains(req("/api/me", "", 200), `"paragraph":4`) {
		t.Fatal("missing progress")
	}
	req("/api/logout", "{}", 200)
	req("/api/shelf", "{}", 401)
	login("register", "other"+stamp)
}
func TestSourceRules(t *testing.T) {
	for _, bad := range []string{"http://localhost/wuxia/txt1.html", "https://www.txt80.cc@evil.invalid/qita/txt1.html", "https://www.txt80.cc:80/qita/txt1.html", "https://www.txt80.cc/fake/txt1.html"} {
		if _, ok := link(bad); ok {
			t.Fatal(bad)
		}
	}
	if b, ok := link("/wuxia/2020/08/txt12.html"); !ok || b.Key != "txt12" {
		t.Fatal(b)
	}
	if p, e := split("第六十一章 现在我强的可怕\n第63章 现在我强的可怕\n正文"); e != nil || len(p) != 1 {
		t.Fatal(p, e)
	}
	if _, e := split("第1章 初入\n第2章 李家\n正文"); e == nil {
		t.Fatal("missing chapter accepted")
	}
	for raw, want := range map[string]string{"b5dad2bbd5c2": "第一章", "b2c4a440b3b9": "第一章"} {
		b, _ := hex.DecodeString(raw)
		got, _, e := decode(b, "auto")
		if e != nil || got != want {
			t.Fatal(got, e)
		}
	}
}

func TestMain(m *testing.M) { dictRoot = "../../dict"; os.Exit(m.Run()) }
func TestDictionary(t *testing.T) {
	if got := titleVI("第12章 小巷"); got != "Chương 12 — Hẻm nhỏ" {
		t.Fatal(got)
	}
	if got := convert("hắn nói：“吴爷爷！”\n　　陈平安。hắn nhìn 宁姚。"); got != "Hắn nói: “Ông Ngô!”\nTrần Bình An. Hắn nhìn Ninh Diêu." {
		t.Fatal(got)
	}
}
