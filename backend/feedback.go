package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

type feedbackInput struct {
	Topic   string `json:"topic"`
	Name    string `json:"name"`
	Contact string `json:"contact"`
	Message string `json:"message"`
}

func ensureFeedbackSchema(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return nil
	}
	if isSQLite() {
		sqliteWriteMu.Lock()
		defer sqliteWriteMu.Unlock()
		_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS user_feedback (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			topic TEXT NOT NULL DEFAULT '',
			sender_name TEXT NOT NULL DEFAULT '',
			contact TEXT NOT NULL DEFAULT '',
			message TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL DEFAULT 'new',
			created_at INTEGER NOT NULL DEFAULT 0
		)`)
		return err
	}
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS user_feedback (
		id BIGINT AUTO_INCREMENT PRIMARY KEY,
		topic VARCHAR(160) NOT NULL DEFAULT '',
		sender_name VARCHAR(180) NOT NULL DEFAULT '',
		contact VARCHAR(220) NOT NULL DEFAULT '',
		message TEXT NOT NULL,
		status VARCHAR(32) NOT NULL DEFAULT 'new',
		created_at BIGINT NOT NULL DEFAULT 0,
		INDEX idx_feedback_created (created_at)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`)
	return err
}

func handleFeedback(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("CDN-Cache-Control", "no-store")
	if r.Method != "POST" {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if !allowed(r, "feedback", 10, time.Minute) {
		failure(w, http.StatusTooManyRequests, "Bạn gửi góp ý quá nhanh, vui lòng thử lại sau ít phút.")
		return
	}
	var in feedbackInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&in); err != nil {
		failure(w, http.StatusBadRequest, "Dữ liệu biểu mẫu không hợp lệ.")
		return
	}
	in.Topic = clean(in.Topic, 140)
	if in.Topic == "" {
		in.Topic = "Góp ý chung"
	}
	in.Name = clean(in.Name, 160)
	if in.Name == "" {
		in.Name = "Độc giả Thong Thả"
	}
	in.Contact = clean(in.Contact, 200)
	in.Message = clean(in.Message, 3000)
	if strings.TrimSpace(in.Message) == "" {
		failure(w, http.StatusBadRequest, "Vui lòng nhập nội dung góp ý.")
		return
	}

	ts := now()
	var fid int64
	if db != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		_ = ensureFeedbackSchema(ctx, db)
		var res sql.Result
		var err error
		if isSQLite() {
			sqliteWriteMu.Lock()
			res, err = db.ExecContext(ctx, `
				INSERT INTO user_feedback(topic, sender_name, contact, message, status, created_at)
				VALUES(?,?,?,?, 'new', ?)`,
				in.Topic, in.Name, in.Contact, in.Message, ts)
			sqliteWriteMu.Unlock()
		} else {
			res, err = db.ExecContext(ctx, `
				INSERT INTO user_feedback(topic, sender_name, contact, message, status, created_at)
				VALUES(?,?,?,?, 'new', ?)`,
				in.Topic, in.Name, in.Contact, in.Message, ts)
		}
		if err != nil {
			failure(w, http.StatusInternalServerError, "Không thể lưu góp ý lúc này.")
			return
		}
		fid, _ = res.LastInsertId()
	}

	jsonResponse(w, http.StatusOK, object{
		"id":      fid,
		"status":  "new",
		"message": "Đã tiếp nhận góp ý của bạn. Cảm ơn bạn rất nhiều!",
	})
}

func adminListFeedback(ctx context.Context, db *sql.DB) (object, error) {
	if db == nil {
		return object{"items": []object{}}, nil
	}
	_ = ensureFeedbackSchema(ctx, db)
	items, err := rows(ctx, db, `
		SELECT id, topic, sender_name, contact, message, status, created_at
		FROM user_feedback
		ORDER BY id DESC
		LIMIT 300`)
	if err != nil {
		return nil, err
	}
	return object{"items": items}, nil
}

func adminUpdateFeedbackStatus(ctx context.Context, db *sql.DB, id int64, status string) (object, error) {
	if db == nil || id <= 0 {
		return nil, errors.New("ID góp ý không hợp lệ")
	}
	status = strings.TrimSpace(strings.ToLower(status))
	if status != "new" && status != "reviewed" && status != "done" {
		return nil, errors.New("Trạng thái không hợp lệ")
	}
	_ = ensureFeedbackSchema(ctx, db)
	if isSQLite() {
		sqliteWriteMu.Lock()
		_, err := db.ExecContext(ctx, "UPDATE user_feedback SET status=? WHERE id=?", status, id)
		sqliteWriteMu.Unlock()
		if err != nil {
			return nil, err
		}
	} else {
		if _, err := db.ExecContext(ctx, "UPDATE user_feedback SET status=? WHERE id=?", status, id); err != nil {
			return nil, err
		}
	}
	return adminListFeedback(ctx, db)
}

func adminDeleteFeedback(ctx context.Context, db *sql.DB, id int64) (object, error) {
	if db == nil || id <= 0 {
		return nil, errors.New("ID góp ý không hợp lệ")
	}
	_ = ensureFeedbackSchema(ctx, db)
	if isSQLite() {
		sqliteWriteMu.Lock()
		_, err := db.ExecContext(ctx, "DELETE FROM user_feedback WHERE id=?", id)
		sqliteWriteMu.Unlock()
		if err != nil {
			return nil, err
		}
	} else {
		if _, err := db.ExecContext(ctx, "DELETE FROM user_feedback WHERE id=?", id); err != nil {
			return nil, err
		}
	}
	return adminListFeedback(ctx, db)
}
