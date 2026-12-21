package main

import (
	"os"
	"testing"
)

func TestDatabase(t *testing.T) {
	if os.Getenv("TT_TEST_MYSQL") != "1" {
		t.Skip("requires isolated fixture")
	}
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "33321")
	t.Setenv("DB_NAME", "tt_test")
	t.Setenv("DB_USER", "tt_test")
	t.Setenv("DB_PASSWORD", "local-fixture-only")
	t.Setenv("DB_SERVER_PUBLIC_KEY", "")
	db, err := database()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var charset string
	if err = db.QueryRow("SELECT @@character_set_connection").Scan(&charset); err != nil || charset != "utf8mb4" {
		t.Fatalf("charset=%q err=%v", charset, err)
	}
}
