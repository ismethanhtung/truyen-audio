package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/crypto/scrypt"
)

type object = map[string]any

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }
func secret(n int) string       { b := make([]byte, n); rand.Read(b); return hex.EncodeToString(b) }
func now() int64                { return time.Now().UnixMilli() }
func failure(w http.ResponseWriter, status int, message string) {
	jsonResponse(w, status, object{"error": message})
}
func respond(w http.ResponseWriter, result any, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		jsonResponse(w, 404, object{})
		return
	}
	if err != nil {
		failure(w, 500, "Không thể xử lý dữ liệu.")
		return
	}
	jsonResponse(w, 200, result)
}

type attempt struct {
	n     int
	until time.Time
}

var limits = map[string]attempt{}
var gate sync.Mutex

func allowed(r *http.Request, key string, max int, d time.Duration) bool {
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	key += ip
	gate.Lock()
	defer gate.Unlock()
	for k, v := range limits {
		if time.Now().After(v.until) {
			delete(limits, k)
		}
	}
	a := limits[key]
	if a.n == 0 {
		a.until = time.Now().Add(d)
	}
	if a.n >= max {
		return false
	}
	a.n++
	limits[key] = a
	return true
}

var googleKeys = oidc.NewRemoteKeySet(context.Background(), "https://www.googleapis.com/oauth2/v3/certs")
var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
var passwords = make(chan struct{}, 2)

type credentials struct {
	Email, Password, Credential, Page string
	Story, Paragraph                  int
	Seconds                           float64
	Saved                             *bool
}

func (s Server) account(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	action := strings.TrimPrefix(r.URL.Path, "/api/")
	if os.Getenv("ACCOUNTS_ENABLED") != "true" {
		if action == "me" {
			jsonResponse(w, 200, object{"disabled": true, "items": []any{}})
		} else {
			failure(w, 403, "Chưa mở tài khoản trên máy chủ này.")
		}
		return
	}
	ctx := r.Context()
	db := s.DB
	client := os.Getenv("GOOGLE_CLIENT_ID")
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	hash := digest([]byte(token))
	var uid int
	var email string
	state := func(key string) {
		out := object{"clientId": client, "items": []any{}}
		if uid > 0 {
			items, err := rows(ctx, db, `SELECT s.*,p.seq FROM shelf s LEFT JOIN pages p ON p.id=s.page AND p.published=1 WHERE s.user=? ORDER BY s.updated DESC`, uid)
			if err != nil {
				respond(w, nil, err)
				return
			}
			out["items"] = items
			out["email"] = email
		}
		if key != "" {
			out["token"] = key
		}
		jsonResponse(w, 200, out)
	}
	if action == "me" || action == "shelf" {
		err := db.QueryRowContext(ctx, "SELECT users.id,email FROM sessions JOIN users ON users.id=sessions.user WHERE token=? AND expires>?", hash, now()).Scan(&uid, &email)
		if err != nil && err != sql.ErrNoRows {
			respond(w, nil, err)
			return
		}
		if action == "me" && r.Method == "GET" {
			state("")
			return
		}
	}
	if r.Method != "POST" || action == "me" {
		w.WriteHeader(405)
		return
	}
	var in credentials
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 12000)).Decode(&in) != nil {
		failure(w, 400, "Dữ liệu không hợp lệ.")
		return
	}
	if action == "logout" {
		_, err := db.ExecContext(ctx, "DELETE FROM sessions WHERE token=?", hash)
		if err != nil {
			respond(w, nil, err)
			return
		}
		state("")
		return
	}
	if action == "shelf" {
		if uid == 0 {
			failure(w, 401, "Hãy đăng nhập.")
			return
		}
		err := updateShelf(ctx, db, uid, in)
		if err == sql.ErrNoRows {
			failure(w, 400, "Tiến độ không hợp lệ.")
			return
		}
		if err != nil {
			respond(w, nil, err)
			return
		}
		state("")
		return
	}
	if !allowed(r, "auth", 20, time.Minute) {
		failure(w, 429, "Vui lòng thử lại sau một phút.")
		return
	}
	conflict := func() { failure(w, 409, "Email đã có tài khoản. Hãy dùng cách đăng nhập ban đầu.") }
	if action == "google" {
		if client == "" {
			failure(w, 503, "Google chưa được cấu hình.")
			return
		}
		id, err := oidc.NewVerifier("https://accounts.google.com", googleKeys, &oidc.Config{ClientID: client, SupportedSigningAlgs: []string{"RS256"}}).Verify(ctx, in.Credential)
		var claims struct {
			Email    string
			Verified bool `json:"email_verified"`
		}
		if err != nil || id.Subject == "" || id.IssuedAt.IsZero() || id.Claims(&claims) != nil || !claims.Verified || claims.Email == "" {
			failure(w, 401, "Google chưa xác minh được đăng nhập.")
			return
		}
		_, err = db.ExecContext(ctx, "INSERT IGNORE INTO users(email,google) VALUES(?,?)", strings.ToLower(claims.Email), id.Subject)
		if err == nil {
			err = db.QueryRowContext(ctx, "SELECT id,email FROM users WHERE google=?", id.Subject).Scan(&uid, &email)
		}
		if err == sql.ErrNoRows {
			conflict()
			return
		}
		if err != nil {
			respond(w, nil, err)
			return
		}
	} else {
		email = strings.ToLower(strings.TrimSpace(in.Email))
		n := utf8.RuneCountInString(in.Password)
		if len(email) > 254 || !emailPattern.MatchString(email) || n < 10 || n > 128 {
			failure(w, 400, "Kiểm tra email và mật khẩu (10–128 ký tự).")
			return
		}
		var old sql.NullString
		err := db.QueryRowContext(ctx, "SELECT id,hash FROM users WHERE email=?", email).Scan(&uid, &old)
		if err != nil && err != sql.ErrNoRows {
			respond(w, nil, err)
			return
		}
		salt, expected, ok := strings.Cut(old.String, ":")
		if !ok {
			salt = secret(16)
		}
		select {
		case passwords <- struct{}{}:
		case <-ctx.Done():
			return
		}
		key, err := scrypt.Key([]byte(in.Password), []byte(salt), 32768, 8, 3, 64)
		<-passwords
		if err != nil {
			respond(w, nil, err)
			return
		}
		derived := hex.EncodeToString(key)
		if action == "register" {
			res, err := db.ExecContext(ctx, "INSERT IGNORE INTO users(email,hash) VALUES(?,?)", email, salt+":"+derived)
			if err != nil {
				respond(w, nil, err)
				return
			}
			id, _ := res.LastInsertId()
			if id == 0 {
				conflict()
				return
			}
			uid = int(id)
		} else if !ok || subtle.ConstantTimeCompare([]byte(derived), []byte(expected)) != 1 {
			failure(w, 401, "Email hoặc mật khẩu không đúng.")
			return
		}
	}
	key := secret(32)
	_, err := db.ExecContext(ctx, "DELETE FROM sessions WHERE expires<=?", now())
	if err == nil {
		_, err = db.ExecContext(ctx, "INSERT INTO sessions(token,user,expires) VALUES(?,?,?)", digest([]byte(key)), uid, now()+7*86400000)
	}
	if err != nil {
		respond(w, nil, err)
		return
	}
	state(key)
}

func updateShelf(ctx context.Context, db *sql.DB, user int, in credentials) error {
	if in.Story < 1 || in.Seconds < 0 || in.Seconds > 86400 || in.Paragraph < 0 || in.Paragraph > 1000000 {
		return sql.ErrNoRows
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id int
	if err = tx.QueryRowContext(ctx, "SELECT id FROM users WHERE id=? FOR UPDATE", user).Scan(&id); err != nil {
		return err
	}
	t := now()
	if in.Saved != nil {
		if err = tx.QueryRowContext(ctx, "SELECT id FROM stories WHERE id=?", in.Story).Scan(&id); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO shelf(user,story,saved,updated) VALUES(?,?,?,?) ON DUPLICATE KEY UPDATE saved=VALUES(saved),updated=VALUES(updated)`, user, in.Story, *in.Saved, t)
	} else {
		var audio sql.NullInt64
		if err = tx.QueryRowContext(ctx, "SELECT active_audio FROM pages WHERE id=? AND story=? AND published=1 AND quality='ok'", in.Page, in.Story).Scan(&audio); err != nil {
			return err
		}
		if !audio.Valid && in.Seconds > 0 {
			return sql.ErrNoRows
		}
		var sec float64
		err = tx.QueryRowContext(ctx, "SELECT seconds FROM reading_history WHERE user=? AND page=?", user, in.Page).Scan(&sec)
		fresh := err == sql.ErrNoRows
		if err != nil && !fresh {
			return err
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO reading_history(user,page,updated,paragraph,seconds) VALUES(?,?,?,?,?) ON DUPLICATE KEY UPDATE updated=VALUES(updated),paragraph=VALUES(paragraph),seconds=VALUES(seconds)`, user, in.Page, t, in.Paragraph, in.Seconds)
		if err == nil {
			_, err = tx.ExecContext(ctx, `INSERT INTO shelf(user,story,page,seconds,updated,paragraph) VALUES(?,?,?,?,?,?) ON DUPLICATE KEY UPDATE page=VALUES(page),seconds=VALUES(seconds),updated=VALUES(updated),paragraph=VALUES(paragraph)`, user, in.Story, in.Page, in.Seconds, t, in.Paragraph)
		}
		if err == nil {
			_, err = tx.ExecContext(ctx, `INSERT INTO book_stats(story,read_count,listens) VALUES(?,?,?) ON DUPLICATE KEY UPDATE read_count=read_count+VALUES(read_count),listens=listens+VALUES(listens)`, in.Story, fresh, in.Seconds > 0 && sec == 0)
		}
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}
