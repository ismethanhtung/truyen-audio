package main

import (
	"context"
	"fmt"
	"github.com/PuerkitoBio/goquery"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestWaveRestart(t *testing.T) {
	prev := isSQLite()
	defer usingSQLite.Store(prev)
	path := os.Getenv("CRAWL_TEST_PATH")
	if path == "" {
		path = filepath.Join(t.TempDir(), "jobs.db")
		child := exec.Command(os.Args[0], "-test.run=^TestWaveRestart$")
		child.Env = append(os.Environ(), "CRAWL_TEST_PATH="+path)
		output, err := child.CombinedOutput()
		if e, ok := err.(*exec.ExitError); !ok || e.ExitCode() != 87 {
			t.Fatalf("child %v %s", err, output)
		}
	}
	var recovered atomic.Bool
	var good atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/764" && !recovered.Load() {
			if os.Getenv("TEST_HTTP_OUTAGE") == "yes" {
				panic(http.ErrAbortHandler)
			}
			http.NotFound(w, r)
			return
		}
		if r.URL.Path != "/764" {
			good.Add(1)
		}
		fmt.Fprintf(w, "<b>%s</b>", r.URL.Path[1:])
	}))
	defer srv.Close()
	attempt := 1
	if os.Getenv("CRAWL_TEST_PATH") != "" {
		attempt = 0
	}
	{
		db, err := openSQLiteDB(path)
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		p, err := loadProgress(ctx, db, "crawl:trxs")
		if err != nil {
			t.Fatal(err)
		}
		if attempt == 0 {
			p.Page = 761
		} else if len(p.Done) != 9 || p.Page != 761 {
			t.Fatalf("bad checkpoint %+v", p)
		}
		recovered.Store(attempt == 1)
		crawlShardsParallel(context.WithValue(ctx, crawlKey{}, p), db, "TRXS", []catalogShard{{"a", "tongren", "A"}}, 770, 10, func(_ catalogShard, i int) string { return fmt.Sprintf("%s/%d", srv.URL, i) }, func(d *goquery.Document, _ string) []catalogEntry {
			id := d.Find("b").Text()
			return []catalogEntry{{Provider: "trxs", SourceID: "trxs_" + id, OriginalTitle: "雪山" + id, OriginalAuthor: "李", Section: "tongren", SourceURL: "https://www.trxs.cc/" + id}}
		}, &p.Pages, &p.Written, func(string, string) {})
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM novel_sources").Scan(&count); err != nil {
			t.Fatal(err)
		}
		var verified int
		if err := db.QueryRow("SELECT COUNT(*) FROM crawl_seen WHERE accepted=1").Scan(&verified); err != nil || verified != count {
			t.Fatalf("audit %d %v", verified, err)
		}
		if attempt == 1 {
			db.Close()
		}
		if count != 9+attempt || good.Load() != int32(9*(1-attempt)) || (p.Failure != "") != (attempt == 0) {
			t.Fatalf("count %d good %d %+v", count, good.Load(), p)
		}
		if attempt == 0 {
			os.Exit(87)
		} // Simulate process death with SQLite still open.

	}
}

func Test17KPublicList(t *testing.T) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(`<div class="alltextmiddle"><dt><a href="//www.17k.com/book/3062217.html"><img></a><a href="//www.17k.com/book/3062217.html">金装神仙笑</a></dt><dd><ul><li class="bq"><span class="ls"><a>李子</a></span><span><a href="/all/book/2_21_8.html">东方玄幻</a></span><span><code>15597510</code></span></li></ul></dd></div>`))
	if err != nil {
		t.Fatal(err)
	}
	if got := parse17kCatalogDoc(doc, "xuanhuan"); len(got) != 1 || got[0].OriginalAuthor != "李子" || got[0].WordCount != 15597510 || !strings.Contains(got[0].SourceStatus, "东方玄幻") {
		parsed, ok := ParseNovelURL("https://www.17k.com/book/3062217.html")
		t.Fatalf("%v %+v %d", ok, parsed, len(got))
	}
}

func TestNetworkLossRestart(t *testing.T) {
	t.Setenv("TEST_HTTP_OUTAGE", "yes")
	TestWaveRestart(t)
}

func TestDeferredShards(t *testing.T) {
	p := crawlProgress{Page: 761, Done: map[int]bool{762: true}}
	p.postpone(2)
	if p.Page != 1 || p.Shard != 3 || len(p.Done) != 0 {
		t.Fatalf("new shard inherited state %+v", p)
	}
	p.Page = 23
	p.postpone(3)
	p.revisit()
	if p.Shard != 2 || p.Page != 761 || !p.Done[762] {
		t.Fatalf("lost first gap %+v", p)
	}
	p.postpone(2)
	p.revisit()
	if p.Shard != 3 || p.Page != 23 {
		t.Fatalf("starved second gap %+v", p)
	}
}

func TestAuditRejectsUncommittedID(t *testing.T) {
	prev := isSQLite()
	defer usingSQLite.Store(prev)
	db, err := openSQLiteDB(filepath.Join(t.TempDir(), "verify.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	p, err := loadProgress(ctx, db, "crawl:ptwxz")
	if err != nil {
		t.Fatal(err)
	}
	entries := []catalogEntry{{Provider: "ptwxz", SourceID: "ptw_42", OriginalTitle: "雪山"}}
	if err := auditWave(ctx, db, p, entries, entries); err == nil {
		t.Fatal("missing ID was accepted")
	}
	if err := auditWave(ctx, db, p, entries, nil); err != nil {
		t.Fatal(err)
	}
	var accepted int
	if err := db.QueryRow("SELECT accepted FROM crawl_seen WHERE external_id='42'").Scan(&accepted); err != nil || accepted != 0 {
		t.Fatalf("filter count %d %v", accepted, err)
	}
}

func TestTTManifestMetadataOnly(t *testing.T) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(`<urlset><url><loc>https://www.ttshu8.net/info/449917.html</loc></url><url><loc>https://www.ttshu8.net/book/449917/3.html</loc></url><url><loc>https://other.example/info/451.html</loc></url></urlset>`))
	if err != nil {
		t.Fatal(err)
	}
	ids := ttLocations(doc, "url > loc", ttBookInfo)
	if len(ids) != 1 || ids[0] != "449917" {
		t.Fatal(ids)
	}
	for _, genre := range []string{"其他类型", "历史军事"} {
		doc, err = goquery.NewDocumentFromReader(strings.NewReader(`<h1 class="f21h">春风<em>作者:<a>李子</a></em></h1><div class="intro">private</div><table><tr class="infotop"><td><b>小说分类：</b>` + genre + `</td></tr></table>`))
		if err != nil {
			t.Fatal(err)
		}
		e, err := parseTTInfo(doc, ids[0])
		if err != nil || e.OriginalTitle != "春风" || e.OriginalAuthor != "李子" || e.Description != "" || isSectionBlocked(e.Section, e.SourceStatus) != (genre == "历史军事") {
			t.Fatalf("metadata %v %v", e, err)
		}
	}
}
