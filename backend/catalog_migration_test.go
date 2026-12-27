package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

const catalogProbe = `SELECT EXISTS\(SELECT 1 FROM novels\), EXISTS\(SELECT 1 FROM stories\), EXISTS\(SELECT 1 FROM source_catalog\)`

func TestMigrateEmptyCatalog(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		novels, stories, catalog bool
		migrate                  bool
	}{
		{"empty database", false, false, false, false},
		{"already migrated", true, true, true, false},
		{"novels only", true, false, false, false},
		{"stories only", false, true, false, true},
		{"catalog only", false, false, true, true},
		{"both legacy tables", false, true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			mock.ExpectQuery(catalogProbe).WillReturnRows(
				sqlmock.NewRows([]string{"novels", "stories", "catalog"}).AddRow(tc.novels, tc.stories, tc.catalog))
			var wantErr error
			if tc.migrate {
				// Fail the first migration statement to verify one attempt and no retry loop.
				wantErr = errors.New("schema unavailable")
				mock.ExpectExec("CREATE TABLE IF NOT EXISTS novels").WillReturnError(wantErr)
			}
			if err := migrateEmptyCatalog(context.Background(), db); !errors.Is(err, wantErr) {
				t.Fatalf("startup migration returned %v, want %v", err, wantErr)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestMigrateEmptyCatalogProbeError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	probeErr := errors.New("catalog unavailable")
	mock.ExpectQuery(catalogProbe).WillReturnError(probeErr)
	if err := migrateEmptyCatalog(context.Background(), db); !errors.Is(err, probeErr) {
		t.Fatalf("expected probe error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCatalogMigration(t *testing.T) {
	for _, stage := range []string{"success", "aggregate error", "count error"} {
		t.Run(stage, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			mock.ExpectQuery(catalogProbe).WillReturnRows(
				sqlmock.NewRows([]string{"novels", "stories", "catalog"}).AddRow(false, true, true))
			ok := sqlmock.NewResult(0, 1)
			for _, table := range []string{"novels", "novel_sources", "source_chapters"} {
				mock.ExpectExec("CREATE TABLE IF NOT EXISTS " + table).WillReturnResult(ok)
			}
			mock.ExpectQuery("COLUMN_NAME = 'source_id'").WillReturnRows(sqlmock.NewRows([]string{"len"}).AddRow(64))
			mock.ExpectQuery("COLUMN_NAME = 'source_url'").WillReturnRows(sqlmock.NewRows([]string{"len"}).AddRow(512))
			mock.ExpectBegin()
			mock.ExpectExec("INSERT IGNORE INTO novels .*SELECT sc.description FROM source_catalog sc WHERE sc.story_id=s.id .* FROM stories s").WillReturnResult(ok)
			externalID := regexp.QuoteMeta(strings.Join(strings.Fields(catalogExternalIDSQL), " "))
			mock.ExpectExec("INSERT IGNORE INTO novel_sources .*" + externalID + ".* ON n.legacy_story_id = sc.story_id").WillReturnResult(ok)
			mock.ExpectExec("INSERT IGNORE INTO novel_sources .* LEFT JOIN novel_sources ns ON ns.novel_id = n.id .* AND ns.id IS NULL").WillReturnResult(ok)
			mock.ExpectExec("INSERT IGNORE INTO novels .* FROM source_catalog sc").WillReturnResult(ok)
			mock.ExpectExec("INSERT IGNORE INTO novel_sources .*" + externalID + ".* ON n.original_title =").WillReturnResult(ok)
			aggregate := mock.ExpectExec("UPDATE novels n JOIN .* FROM novel_sources GROUP BY novel_id")
			var wantErr error
			if stage == "aggregate error" {
				wantErr = errors.New("aggregate failed")
				aggregate.WillReturnError(wantErr)
				mock.ExpectRollback()
			} else {
				aggregate.WillReturnResult(ok)
				mock.ExpectCommit()
				// The optional seed can fail without invalidating the imported catalog.
				mock.ExpectQuery("SELECT id FROM novels WHERE original_title='剑来'").WillReturnError(errors.New("seed failed"))
				mock.ExpectQuery(`SELECT COUNT\(\*\) FROM novels`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(4))
				sources := mock.ExpectQuery(`SELECT COUNT\(\*\) FROM novel_sources`)
				if stage == "count error" {
					wantErr = errors.New("source count failed")
					sources.WillReturnError(wantErr)
				} else {
					sources.WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(7))
				}
			}
			if err := migrateEmptyCatalog(context.Background(), db); !errors.Is(err, wantErr) {
				t.Fatalf("startup migration returned %v, want %v", err, wantErr)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestAdminCatalogListCounts(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM novels n WHERE`).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`SELECT COUNT\(\*\) AS n, .* FROM novel_sources\) AS sources, .* AS ready, .* AS synopses FROM novels n$`).
		WillReturnRows(sqlmock.NewRows([]string{"n", "covers", "sources", "ready", "synopses"}).AddRow(3, 2, 0, 1, 2))
	mock.ExpectQuery("SELECT DISTINCT genre FROM novels").WillReturnRows(sqlmock.NewRows([]string{"genre"}))
	mock.ExpectQuery("SELECT n.id, n.title, n.original_title").WillReturnRows(sqlmock.NewRows([]string{"id"}))
	req := httptest.NewRequest(http.MethodPost, "/thanhtung/catalog2/list", strings.NewReader(`{"filter":"twkan"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	Server{DB: db}.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("HTTP %d: %s", rec.Code, rec.Body.String())
	}
	var result struct {
		Total  int            `json:"total"`
		Counts map[string]int `json:"counts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Total != 0 {
		t.Fatalf("unexpected filtered total: %d", result.Total)
	}
	for key, want := range map[string]int{"n": 3, "covers": 2, "sources": 0, "ready": 1, "synopses": 2} {
		if got, exists := result.Counts[key]; !exists || got != want {
			t.Errorf("expected counts.%s=%d, got %v", key, want, result.Counts)
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestUpsertTXT80Page(t *testing.T) {
	for _, fail := range []bool{false, true} {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		const url = "https://www.txt80.cc/xuanhuan/txt123.html"
		items := []object{{"key": "txt123", "originalTitle": "Example", "title": "Example", "author": "Author", "section": "xuanhuan", "url": url}}
		mock.ExpectBegin()
		mock.ExpectExec("INSERT INTO source_catalog").
			WithArgs("txt123", "txt80", 123, "xuanhuan", "Example", "Example", "Author", "", "Hoàn thành", "", "", "legacy", url, "", "", "", "pending", sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()
		lookup := mock.ExpectQuery("SELECT id, cover_source, cover_url FROM novels").WithArgs("Example")
		var wantErr error
		if fail {
			wantErr = errors.New("novels unavailable")
			lookup.WillReturnError(wantErr)
		} else {
			lookup.WillReturnRows(sqlmock.NewRows([]string{"id", "cover_source", "cover_url"}))
			mock.ExpectExec("INSERT INTO novels").WillReturnResult(sqlmock.NewResult(9, 1))
			mock.ExpectExec("INSERT INTO novel_sources").
				WithArgs(9, "txt80", "txt123", url, "", 0, "", "active", "", sqlmock.AnyArg(), sqlmock.AnyArg()).
				WillReturnResult(sqlmock.NewResult(11, 1))
			mock.ExpectQuery("SELECT id FROM novel_sources").WithArgs("txt80", "txt123").
				WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(11))
			mock.ExpectExec("UPDATE novels SET source_count=").WillReturnResult(sqlmock.NewResult(0, 1))
		}
		added, updated, err := upsertTXT80Page(context.Background(), db, items)
		if added != 1 || updated != 0 || !errors.Is(err, wantErr) {
			t.Fatalf("TXT80 scan returned (%d, %d, %v), want (1, 0, %v)", added, updated, err, wantErr)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	}
}
