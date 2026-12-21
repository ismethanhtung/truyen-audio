package httpapi

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

func byteRange(header string, size int64) (int64, int64, bool) {
	raw, ok := strings.CutPrefix(header, "bytes=")
	a, b, cut := strings.Cut(raw, "-")
	if !ok || !cut || size < 1 {
		return 0, 0, false
	}
	parse := func(v string) (int64, bool) { n, e := strconv.ParseUint(v, 10, 63); return int64(n), e == nil }
	if a == "" {
		n, valid := parse(b)
		return max(size-n, 0), size - 1, valid && n > 0
	}
	start, valid := parse(a)
	end := size - 1
	if b != "" {
		n, parsed := parse(b)
		valid = valid && parsed
		end = min(end, n)
	}
	return start, end, valid && start <= end
}
func audio(ctx context.Context, db *sql.DB, w http.ResponseWriter, r *http.Request, id string) error {
	var hash, mime string
	var size int64
	err := db.QueryRowContext(ctx, "SELECT c.asset,c.mime,a.size FROM chapter_audio c JOIN assets a ON a.hash=c.asset WHERE c.id=?", id).Scan(&hash, &mime, &size)
	if err != nil {
		return err
	}
	if size <= 0 {
		return sql.ErrNoRows
	}
	w.Header().Set("Accept-Ranges", "bytes")
	start, end, status := int64(0), size-1, 200
	if headers := r.Header.Values("Range"); len(headers) > 0 {
		var valid bool
		start, end, valid = byteRange(headers[0], size)
		if !valid || len(headers) != 1 {
			w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", size))
			w.WriteHeader(416)
			return nil
		}
		status = 206
	}
	length := end - start + 1
	var data []byte
	if r.Method != "HEAD" {
		if err := db.QueryRowContext(ctx, "SELECT SUBSTRING(packed,?,?) FROM assets WHERE hash=?", start+1, length, hash).Scan(&data); err != nil {
			return err
		}
		if int64(len(data)) != length {
			return fmt.Errorf("incomplete audio")
		}
	}
	if status == 206 {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, size))
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Length", strconv.FormatInt(length, 10))
	w.WriteHeader(status)
	if len(data) > 0 {
		w.Write(data)
	}
	return nil
}
