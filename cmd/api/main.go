package main

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"database/sql"
	"encoding/pem"
	"errors"
	"flag"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-sql-driver/mysql"
	"truyen-audio/internal/httpapi"
)

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func database() (*sql.DB, error) {
	cfg := mysql.NewConfig()
	cfg.User = os.Getenv("DB_USER")
	cfg.Passwd = os.Getenv("DB_PASSWORD")
	cfg.DBName = os.Getenv("DB_NAME")
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(os.Getenv("DB_HOST"), env("DB_PORT", "3306"))
	cfg.Timeout = 8 * time.Second
	cfg.ReadTimeout = 30 * time.Second
	cfg.MaxAllowedPacket = 0
	if cfg.User == "" || cfg.Passwd == "" || cfg.DBName == "" || os.Getenv("DB_HOST") == "" {
		return nil, errors.New("missing MySQL configuration")
	}
	if file := os.Getenv("DB_SERVER_PUBLIC_KEY"); file != "" {
		raw, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		block, _ := pem.Decode(raw)
		if block == nil {
			return nil, errors.New("invalid MySQL public key PEM")
		}
		key, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		public, ok := key.(*rsa.PublicKey)
		if !ok {
			return nil, errors.New("MySQL requires an RSA public key")
		}
		mysql.RegisterServerPubKey("mysql", public)
		cfg.ServerPubKey = "mysql"
	}
	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		return nil, err
	}
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(3 * time.Minute)
	var id int
	if err := db.QueryRow("SELECT EXISTS(SELECT id FROM stories LIMIT 1)").Scan(&id); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func run() error {
	health := flag.Bool("health", false, "probe local API")
	syncMode := flag.String("sync", "", "catalog, legacy, synopsis or backfill")
	dev := flag.Bool("dev", false, "use the remote API on loopback")
	flag.Parse()
	if *health {
		res, err := (&http.Client{Timeout: 4 * time.Second}).Get("http://127.0.0.1:" + env("PORT", "3080") + "/api/health")
		if err != nil {
			return err
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			return errors.New("unhealthy")
		}
		return nil
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	app := httpapi.Server{}
	host, port := env("HOST", "127.0.0.1"), "3080"
	if *dev {
		port = "3090"
	}
	driver := os.Getenv("DB_DRIVER")
	mode := "remote"
	if *syncMode != "" && (*dev || driver != "mysql") {
		return errors.New("sync requires DB_DRIVER=mysql")
	}
	if *dev || driver == "" {
		host = "127.0.0.1"
		target, err := url.Parse("https://truyen-api.thanhtung.xyz")
		if err != nil {
			return err
		}
		app.Remote = httpapi.Remote(target)
	} else if driver == "mysql" {
		mode = "mysql"
		db, err := database()
		if err != nil {
			return err
		}
		defer db.Close()
		app.DB = db
		if *syncMode != "" {
			if *syncMode == "backfill" {
				// Both workers share the immutable dictionary and the upstream rate limiter.
				completed := make(chan error, 2)
				for _, mode := range []string{"legacy", "synopsis"} {
					go func() { completed <- httpapi.Sync(ctx, db, mode) }()
				}
				first := <-completed
				if first != nil {
					stop()
				}
				return errors.Join(first, <-completed)
			}
			return httpapi.Sync(ctx, db, *syncMode)
		}
	} else {
		return errors.New("invalid DB_DRIVER")
	}
	assets, err := httpapi.ReadAssets(".generated/routes.json")
	if err != nil {
		return err
	}
	app.Assets = assets
	listener, err := net.Listen("tcp", net.JoinHostPort(host, env("PORT", port)))
	if err != nil {
		return err
	}
	defer listener.Close()
	srv := http.Server{Handler: app, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 90 * time.Second}
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(listener) }()
	log.Printf("HTTP %s (%s)", listener.Addr(), mode)
	select {
	case err = <-failed:
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err = srv.Shutdown(shutdown)
	}
	return err
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
