package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// r2Client stores chapters in 100-chapter gzipped JSON bundles on Cloudflare R2
// (books/<story_id>/c<chunk>.json.gz), reducing R2 Class A/B operations by ~100x
// compared to 1 object per chapter while keeping RAM usage tiny.
type r2Client struct {
	endpoint  string
	bucket    string
	accessKey string
	secretKey string
	http      *http.Client

	mu    sync.RWMutex
	cache map[string]map[int]string
	order []string

	lazyMu    sync.RWMutex
	lazyCache map[string]string
	lazyOrder []string
}

const (
	r2BundleSize  = 100
	r2CacheMax    = 24  // 24 bundles = up to 2,400 hot chapters in RAM
	r2LazyMax     = 512 // 512 hot Pull-on-Read single chapters (~4 MB RAM)
)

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
			Timeout: 45 * time.Second,
		},
		cache:     make(map[string]map[int]string, r2CacheMax),
		lazyCache: make(map[string]string, r2LazyMax),
	}
}

func bundleIndex(seq int) int {
	if seq <= 1 {
		return 0
	}
	return (seq - 1) / r2BundleSize
}

func bundleKey(storyID int64, chunk int) string {
	return fmt.Sprintf("books/%d/c%d.json.gz", storyID, chunk)
}

func legacyChapterKey(storyID int64, seq int) string {
	return fmt.Sprintf("chapters/%d/%d.txt.gz", storyID, seq)
}

func lazyChapterKey(provider, extID string, seq int) string {
	return fmt.Sprintf("lazy/%s/%s/%d.txt.gz", provider, extID, seq)
}

func (c *r2Client) lazyCacheGet(key string) (string, bool) {
	c.lazyMu.RLock()
	v, ok := c.lazyCache[key]
	c.lazyMu.RUnlock()
	return v, ok
}

func (c *r2Client) lazyCacheSet(key, val string) {
	c.lazyMu.Lock()
	defer c.lazyMu.Unlock()
	if _, exists := c.lazyCache[key]; !exists {
		if len(c.lazyOrder) >= r2LazyMax {
			evict := c.lazyOrder[0]
			c.lazyOrder = c.lazyOrder[1:]
			delete(c.lazyCache, evict)
		}
		c.lazyOrder = append(c.lazyOrder, key)
	}
	c.lazyCache[key] = val
}

// GetLazyChapter checks RAM LRU then Cloudflare R2 for a Pull-on-Read chapter.
func (c *r2Client) GetLazyChapter(ctx context.Context, provider, extID string, seq int) (string, error) {
	key := lazyChapterKey(provider, extID, seq)
	if body, ok := c.lazyCacheGet(key); ok {
		return body, nil
	}
	raw, err := c.getRaw(ctx, key)
	if err != nil {
		return "", err
	}
	decoded, derr := gunzipData(raw)
	if derr != nil {
		decoded = raw
	}
	text := string(decoded)
	c.lazyCacheSet(key, text)
	return text, nil
}

// PutLazyChapter gzips and stores a single Pull-on-Read chapter on Cloudflare R2 + RAM LRU.
func (c *r2Client) PutLazyChapter(ctx context.Context, provider, extID string, seq int, rawBody string) error {
	key := lazyChapterKey(provider, extID, seq)
	c.lazyCacheSet(key, rawBody)
	gz, err := gzipData([]byte(rawBody))
	if err != nil {
		return err
	}
	return c.putRaw(ctx, key, gz, "text/plain; charset=utf-8")
}

func gzipData(raw []byte) ([]byte, error) {
	var buf bytes.Buffer
	zw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := zw.Write(raw); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func gunzipData(raw []byte) ([]byte, error) {
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	return io.ReadAll(zr)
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

func (c *r2Client) cacheGet(key string) (map[int]string, bool) {
	c.mu.RLock()
	v, ok := c.cache[key]
	c.mu.RUnlock()
	return v, ok
}

func (c *r2Client) cacheSet(key string, val map[int]string) {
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

func (c *r2Client) putRaw(ctx context.Context, key string, gz []byte, contentType string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, c.objectURL(key), bytes.NewReader(gz))
	if err != nil {
		return err
	}
	req.ContentLength = int64(len(gz))
	req.Header.Set("Content-Type", contentType)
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
	return nil
}

func (c *r2Client) getRaw(ctx context.Context, key string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.objectURL(key), nil)
	if err != nil {
		return nil, err
	}
	c.sign(req, nil)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, sql.ErrNoRows
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("R2 GET %s: HTTP %d: %s", key, resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return io.ReadAll(resp.Body)
}

func (c *r2Client) deleteKey(ctx context.Context, key string) error {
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

// PutBookChapters groups chapters into 100-chapter gzipped JSON bundles (1 PUT per 100 chapters).
func (c *r2Client) PutBookChapters(ctx context.Context, storyID int64, chapters map[int]string) (int, error) {
	grouped := map[int]map[int]string{}
	for seq, body := range chapters {
		idx := bundleIndex(seq)
		if grouped[idx] == nil {
			grouped[idx] = map[int]string{}
		}
		grouped[idx][seq] = body
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	errCh := make(chan error, len(grouped))
	for idx, chunkMap := range grouped {
		wg.Add(1)
		sem <- struct{}{}
		go func(idx int, m map[int]string) {
			defer wg.Done()
			defer func() { <-sem }()
			raw, err := json.Marshal(m)
			if err != nil {
				errCh <- err
				return
			}
			gz, err := gzipData(raw)
			if err != nil {
				errCh <- err
				return
			}
			key := bundleKey(storyID, idx)
			if err := c.putRaw(ctx, key, gz, "application/json"); err != nil {
				errCh <- err
				return
			}
			c.cacheSet(key, m)
		}(idx, chunkMap)
	}
	wg.Wait()
	close(errCh)
	for e := range errCh {
		if e != nil {
			return 0, e
		}
	}
	return len(grouped), nil
}

// GetChapter reads from the cached 100-chapter bundle (falling back to legacy per-chapter key if present).
func (c *r2Client) GetChapter(ctx context.Context, storyID int64, seq int) (string, error) {
	key := bundleKey(storyID, bundleIndex(seq))
	if m, ok := c.cacheGet(key); ok {
		if body, exists := m[seq]; exists {
			return body, nil
		}
	}
	raw, err := c.getRaw(ctx, key)
	if err == nil {
		decoded, derr := gunzipData(raw)
		if derr != nil {
			decoded = raw
		}
		var m map[int]string
		if json.Unmarshal(decoded, &m) == nil {
			c.cacheSet(key, m)
			if body, exists := m[seq]; exists {
				return body, nil
			}
		}
	}
	// Backwards-compatible fallback for chapters uploaded in legacy 1-file-per-chapter format
	legacyRaw, lerr := c.getRaw(ctx, legacyChapterKey(storyID, seq))
	if lerr != nil {
		return "", lerr
	}
	decoded, derr := gunzipData(legacyRaw)
	if derr != nil {
		return string(legacyRaw), nil
	}
	return string(decoded), nil
}

// DeleteBook deletes all 100-chapter bundles for a story (plus any legacy per-chapter objects if maxSeq provided).
func (c *r2Client) DeleteBook(ctx context.Context, storyID int64, maxSeq int) {
	chunks := bundleIndex(maxSeq) + 1
	for i := 0; i < chunks; i++ {
		_ = c.deleteKey(ctx, bundleKey(storyID, i))
	}
}

// migrateChaptersToR2 packs all MySQL chapters into 100-chapter bundles on R2 and clears chapters.body.
func migrateChaptersToR2(ctx context.Context, db *sql.DB, client *r2Client) (int, int, error) {
	if client == nil {
		return 0, 0, fmt.Errorf("chưa cấu hình R2 (R2_ENDPOINT, R2_BUCKET, R2_ACCESS_KEY_ID, R2_SECRET_ACCESS_KEY)")
	}
	rs, err := db.QueryContext(ctx, `SELECT DISTINCT story_id FROM chapters WHERE body IS NOT NULL AND body != '' ORDER BY story_id`)
	if err != nil {
		return 0, 0, err
	}
	var storyIDs []int64
	for rs.Next() {
		var id int64
		if rs.Scan(&id) == nil {
			storyIDs = append(storyIDs, id)
		}
	}
	rs.Close()

	totalChapters, totalBundles := 0, 0
	for _, sid := range storyIDs {
		crs, err := db.QueryContext(ctx, `SELECT seq, body FROM chapters WHERE story_id=? AND body IS NOT NULL AND body != ''`, sid)
		if err != nil {
			return totalChapters, totalBundles, err
		}
		batch := map[int]string{}
		for crs.Next() {
			var seq int
			var body string
			if crs.Scan(&seq, &body) == nil {
				batch[seq] = body
			}
		}
		crs.Close()
		if len(batch) == 0 {
			continue
		}
		bundles, err := client.PutBookChapters(ctx, sid, batch)
		if err != nil {
			return totalChapters, totalBundles, err
		}
		if _, err := db.ExecContext(ctx, "UPDATE chapters SET body=NULL WHERE story_id=?", sid); err != nil {
			return totalChapters, totalBundles, err
		}
		totalChapters += len(batch)
		totalBundles += bundles
		log.Printf("Migrated story %d: %d chapters -> %d R2 bundles", sid, len(batch), bundles)
	}
	return totalChapters, totalBundles, nil
}
