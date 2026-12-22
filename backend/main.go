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
	syncMode := flag.String("sync", "", "catalog, legacy, synopsis, covers or backfill")
	migrateR2 := flag.Bool("migrate-r2", false, "move existing MySQL chapter bodies to Cloudflare R2")
	migrateMulti := flag.Bool("migrate-multisource", false, "create & populate 3-tier novels/novel_sources/source_chapters tables + seed Kiếm Lai")
	dev := flag.Bool("dev", false, "use the remote API on loopback")
	flag.Parse()
	r2 = initR2FromEnv()
	if r2 != nil {
		log.Printf("Cloudflare R2 enabled (bucket=%s)", r2.bucket)
	}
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
	app := Server{DistDir: env("DIST_DIR", "dist")}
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
		app.Remote = Remote(target)
	} else if driver == "mysql" {
		mode = "mysql"
		db, err := database()
		if err != nil {
			return err
		}
		defer db.Close()
		app.DB = db
		if serr := ensureMultiSourceSchema(ctx, db); serr != nil {
			log.Printf("ensureMultiSourceSchema warning: %v", serr)
		}
		loadDictOverrides(ctx, db)
		if *migrateMulti {
			res, merr := migrateToMultiSource(ctx, db)
			if merr == nil {
				log.Printf("Multi-source migration done: %v", res["message"])
			}
			return merr
		}
		if *migrateR2 {
			ch, bundles, err := migrateChaptersToR2(ctx, db, r2)
			if err == nil {
				log.Printf("Done: %d chapters -> %d R2 bundles", ch, bundles)
			}
			return err
		}
		if *syncMode != "" {
			if *syncMode == "backfill" {
				modes := []string{"legacy", "synopsis", "covers"}
				completed := make(chan error, len(modes))
				for _, m := range modes {
					go func(m string) { completed <- Sync(ctx, db, m) }(m)
				}
				var errs []error
				for range modes {
					if e := <-completed; e != nil {
						errs = append(errs, e)
					}
				}
				return errors.Join(errs...)
			}
			return Sync(ctx, db, *syncMode)
		}
	} else {
		return errors.New("invalid DB_DRIVER")
	}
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
