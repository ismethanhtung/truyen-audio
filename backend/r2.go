package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// r2Client is a lightweight, zero-dependency S3-compatible client for Cloudflare R2
// using AWS Signature Version 4 and gzip compression for chapter bodies.
type r2Client struct {
	endpoint  string
	bucket    string
	accessKey string
	secretKey string
	http      *http.Client

	mu    sync.RWMutex
	cache map[string]string
	order []string
}

const r2CacheMax = 256

var r2 *r2Client

func initR2FromEnv() *r2Client {
	endpoint := strings.TrimRight(os.Getenv("R2_ENDPOINT"), "/")
	bucket := strings.TrimSpace(os.Getenv("R2_BUCKET"))
	access := strings.TrimSpace(os.Getenv("R2_ACCESS_KEY_ID"))
	secret := strings.TrimSpace(os.Getenv("R2_SECRET_ACCESS_KEY"))
	if endpoint == "" || bucket == "" || access == "" || secret == "" {
		return nil
	}
	return &r2Client{
		endpoint:  endpoint,
		bucket:    bucket,
		accessKey: access,
		secretKey: secret,
		http: &http.Client{
			Transport: &http.Transport{
				MaxIdleConns:        32,
				MaxIdleConnsPerHost: 16,
				IdleConnTimeout:     90 * time.Second,
			},
			Timeout: 30 * time.Second,
		},
		cache: make(map[string]string, r2CacheMax),
	}
}

func chapterKey(storyID int64, seq int) string {
	return fmt.Sprintf("chapters/%d/%d.txt.gz", storyID, seq)
}

func gzipBytes(s string) ([]byte, error) {
	var buf bytes.Buffer
	zw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := zw.Write([]byte(s)); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func gunzipBytes(raw []byte) (string, error) {
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	defer zr.Close()
	out, err := io.ReadAll(zr)
	return string(out), err
}

func hmacSHA256(key []byte, msg string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(msg))
	return h.Sum(nil)
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (c *r2Client) sign(req *http.Request, payload []byte) {
	now := time.Now().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")
	region := "auto"
	service := "s3"
	payloadHash := sha256Hex(payload)

	req.Header.Set("Host", req.URL.Host)
	req.Header.Set("x-amz-date", amzDate)
	req.Header.Set("x-amz-content-sha256", payloadHash)

	canonicalHeaders := fmt.Sprintf("host:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n",
		req.URL.Host, payloadHash, amzDate)
	signedHeaders := "host;x-amz-content-sha256;x-amz-date"
	canonicalRequest := strings.Join([]string{
		req.Method,
		req.URL.EscapedPath(),
		req.URL.RawQuery,
		canonicalHeaders,
		signedHeaders,
		payloadHash,
	}, "\n")

	credentialScope := fmt.Sprintf("%s/%s/%s/aws4_request", dateStamp, region, service)
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		credentialScope,
		sha256Hex([]byte(canonicalRequest)),
	}, "\n")

	kDate := hmacSHA256([]byte("AWS4"+c.secretKey), dateStamp)
	kRegion := hmacSHA256(kDate, region)
	kService := hmacSHA256(kRegion, service)
	kSigning := hmacSHA256(kService, "aws4_request")
	signature := hex.EncodeToString(hmacSHA256(kSigning, stringToSign))

	auth := fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		c.accessKey, credentialScope, signedHeaders, signature)
	req.Header.Set("Authorization", auth)
}

func (c *r2Client) objectURL(key string) string {
	return c.endpoint + "/" + c.bucket + "/" + strings.TrimLeft(key, "/")
}

func (c *r2Client) cacheGet(key string) (string, bool) {
	c.mu.RLock()
	v, ok := c.cache[key]
	c.mu.RUnlock()
	return v, ok
}

func (c *r2Client) cacheSet(key, val string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.cache[key]; !exists {
		if len(c.order) >= r2CacheMax {
			evict := c.order[0]
			c.order = c.order[1:]
			delete(c.cache, evict)
		}
		c.order = append(c.order, key)
	}
	c.cache[key] = val
}

func (c *r2Client) PutChapter(ctx context.Context, storyID int64, seq int, body string) error {
	gz, err := gzipBytes(body)
	if err != nil {
		return err
	}
	key := chapterKey(storyID, seq)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, c.objectURL(key), bytes.NewReader(gz))
	if err != nil {
		return err
	}
	req.ContentLength = int64(len(gz))
	req.Header.Set("Content-Type", "text/plain; charset=utf-8")
	req.Header.Set("Content-Encoding", "gzip")
	c.sign(req, gz)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("R2 PUT %s: HTTP %d: %s", key, resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	c.cacheSet(key, body)
	return nil
}

func (c *r2Client) GetChapter(ctx context.Context, storyID int64, seq int) (string, error) {
	key := chapterKey(storyID, seq)
	if v, ok := c.cacheGet(key); ok {
		return v, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.objectURL(key), nil)
	if err != nil {
		return "", err
	}
	c.sign(req, nil)
	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return "", sql.ErrNoRows
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return "", fmt.Errorf("R2 GET %s: HTTP %d: %s", key, resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	body, err := gunzipBytes(raw)
	if err != nil {
		// Fallback in case object was stored uncompressed or transparently decoded
		body = string(raw)
	}
	c.cacheSet(key, body)
	return body, nil
}

func (c *r2Client) DeleteChapter(ctx context.Context, storyID int64, seq int) error {
	key := chapterKey(storyID, seq)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.objectURL(key), nil)
	if err != nil {
		return err
	}
	c.sign(req, nil)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	c.mu.Lock()
	delete(c.cache, key)
	c.mu.Unlock()
	return nil
}

// migrateChaptersToR2 uploads all existing MySQL chapter bodies to R2 (gzipped)
// in parallel batches and clears chapters.body in MySQL to reclaim disk space.
func migrateChaptersToR2(ctx context.Context, db *sql.DB, client *r2Client) error {
	if client == nil {
		return fmt.Errorf("missing R2 configuration (R2_ENDPOINT, R2_BUCKET, R2_ACCESS_KEY_ID, R2_SECRET_ACCESS_KEY)")
	}
	total := 0
	for {
		rs, err := db.QueryContext(ctx, `SELECT id, story_id, seq, body FROM chapters WHERE body IS NOT NULL AND body != '' LIMIT 100`)
		if err != nil {
			return err
		}
		type item struct {
			id      string
			storyID int64
			seq     int
			body    string
		}
		var batch []item
		for rs.Next() {
			var it item
			if err := rs.Scan(&it.id, &it.storyID, &it.seq, &it.body); err != nil {
				rs.Close()
				return err
			}
			batch = append(batch, it)
		}
		rs.Close()
		if len(batch) == 0 {
			log.Printf("R2 migration complete: %d chapters moved to R2", total)
			return nil
		}
		var wg sync.WaitGroup
		sem := make(chan struct{}, 8)
		errCh := make(chan error, len(batch))
		for _, it := range batch {
			wg.Add(1)
			sem <- struct{}{}
			go func(it item) {
				defer wg.Done()
				defer func() { <-sem }()
				if err := client.PutChapter(ctx, it.storyID, it.seq, it.body); err != nil {
					errCh <- err
					return
				}
				if _, err := db.ExecContext(ctx, "UPDATE chapters SET body=NULL WHERE id=?", it.id); err != nil {
					errCh <- err
				}
			}(it)
		}
		wg.Wait()
		close(errCh)
		for e := range errCh {
			if e != nil {
				return e
			}
		}
		total += len(batch)
		log.Printf("Migrated %d chapters to R2...", total)
	}
}
