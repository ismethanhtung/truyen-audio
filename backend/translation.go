package main

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var (
	reHasHan         = regexp.MustCompile(`[\x{3400}-\x{9FFF}]`)
	reHasBrace       = regexp.MustCompile(`\{[^{}]*:[^{}]*\}`)
	reGluedDigitWord = regexp.MustCompile(`\d[A-Za-zÀ-ỹ]{2,}`)
	reHanSeq         = regexp.MustCompile(`[\x{3400}-\x{9FFF}]+`)
)

func detectIssues(s string) []string {
	var issues []string
	if reHasHan.MatchString(s) {
		issues = append(issues, "Sót chữ Hán")
	}
	if reHasBrace.MatchString(s) {
		issues = append(issues, "Lỗi cú pháp {a:b}")
	}
	if reGluedDigitWord.MatchString(s) {
		issues = append(issues, "Dính số với chữ")
	}
	return issues
}

func auditTranslation(ctx context.Context, db *sql.DB) (object, error) {
	// Ensure base dictionary is loaded so stats are populated
	_, _ = dictionary()
	dictCountsMu.Lock()
	stats := object{
		"phien_am":   dictCounts["ChinesePhienAmWords"],
		"vietphrase": dictCounts["VietPhrase"],
		"names":      dictCounts["Names"],
		"luat_nhan":  dictCounts["luat_nhan"],
	}
	dictCountsMu.Unlock()

	var ovGlobal, ovStory int
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM dict_overrides WHERE story_id=0").Scan(&ovGlobal)
	_ = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM dict_overrides WHERE story_id>0").Scan(&ovStory)

	// Scan catalog titles (fast streaming scan over source_catalog)
	rows, err := db.QueryContext(ctx, "SELECT source_id, story_id, title, original_title FROM source_catalog")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var totalCatalog, cjkCatalog, braceCatalog, spacingCatalog int
	hanFreq := map[string]int{}
	hanSample := map[string]string{}
	var samples []object

	for rows.Next() {
		var srcID, title, origTitle string
		var storyID sql.NullInt64
		if rows.Scan(&srcID, &storyID, &title, &origTitle) != nil {
			continue
		}
		totalCatalog++
		hasCjk := reHasHan.MatchString(title)
		hasBrace := reHasBrace.MatchString(title)
		hasGlue := reGluedDigitWord.MatchString(title)
		if hasCjk {
			cjkCatalog++
			for _, seq := range reHanSeq.FindAllString(title, -1) {
				hanFreq[seq]++
				if hanSample[seq] == "" {
					hanSample[seq] = title
				}
			}
		}
		if hasBrace {
			braceCatalog++
		}
		if hasGlue {
			spacingCatalog++
		}
		if (hasCjk || hasBrace || hasGlue) && len(samples) < 40 {
			var sid any
			if storyID.Valid {
				sid = storyID.Int64
			}
			samples = append(samples, object{
				"source_id":      srcID,
				"story_id":       sid,
				"title":          title,
				"original_title": origTitle,
				"preview_fixed":  capitalize(convert(origTitle)),
				"issues":         detectIssues(title),
			})
		}
	}

	// Scan imported stories too
	var totalStories, cjkStories, braceStories int
	sRows, err := db.QueryContext(ctx, "SELECT id, title, COALESCE(description,'') FROM stories")
	if err == nil {
		defer sRows.Close()
		for sRows.Next() {
			var id int
			var t, d string
			if sRows.Scan(&id, &t, &d) != nil {
				continue
			}
			totalStories++
			if reHasHan.MatchString(t) || reHasHan.MatchString(d) {
				cjkStories++
			}
			if reHasBrace.MatchString(t) || reHasBrace.MatchString(d) {
				braceStories++
			}
		}
	}

	// Build Top 40 missing Chinese tokens sorted by frequency
	type kv struct {
		token string
		count int
	}
	var pairs []kv
	for k, v := range hanFreq {
		pairs = append(pairs, kv{k, v})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].count != pairs[j].count {
			return pairs[i].count > pairs[j].count
		}
		return pairs[i].token < pairs[j].token
	})
	if len(pairs) > 40 {
		pairs = pairs[:40]
	}
	topMissing := make([]object, 0, len(pairs))
	for _, p := range pairs {
		topMissing = append(topMissing, object{
			"token":     p.token,
			"count":     p.count,
			"sample":    hanSample[p.token],
			"suggested": convert(p.token),
		})
	}

	return object{
		"total_catalog":    totalCatalog,
		"cjk_catalog":      cjkCatalog,
		"brace_catalog":    braceCatalog,
		"spacing_catalog":  spacingCatalog,
		"total_stories":    totalStories,
		"cjk_stories":      cjkStories,
		"brace_stories":    braceStories,
		"overrides_global": ovGlobal,
		"overrides_story":  ovStory,
		"dict_stats":       stats,
		"top_missing":      topMissing,
		"samples":          samples,
	}, nil
}

func listDictOverrides(ctx context.Context, db *sql.DB, storyID int, query string) (object, error) {
	terms := []string{"story_id=?"}
	args := []any{storyID}
	if q := strings.TrimSpace(query); q != "" {
		terms = append(terms, "(source_text LIKE ? ESCAPE '!' OR target_text LIKE ? ESCAPE '!')")
		p := like(q)
		args = append(args, p, p)
	}
	items, err := rows(ctx, db, "SELECT id, story_id, source_text, target_text, kind, updated_at FROM dict_overrides"+where(terms)+" ORDER BY updated_at DESC, id DESC LIMIT 300", args...)
	if err != nil {
		return nil, err
	}
	stories, _ := rows(ctx, db, "SELECT id, title, COALESCE(original_title,'') AS original_title FROM stories ORDER BY id DESC LIMIT 200")
	return object{
		"items":   items,
		"stories": stories,
	}, nil
}

func saveDictOverride(ctx context.Context, db *sql.DB, storyID int, sourceText, targetText, kind string) (object, error) {
	src := strings.TrimSpace(sourceText)
	dst := strings.TrimSpace(targetText)
	if src == "" || dst == "" {
		return nil, validation("Cần nhập đủ từ gốc tiếng Trung và nghĩa tiếng Việt.")
	}
	if storyID < 0 {
		storyID = 0
	}
	if kind != "phrase" {
		kind = "name"
	}
	_, err := db.ExecContext(ctx,
		`INSERT INTO dict_overrides(story_id, source_text, target_text, kind, updated_at)
		 VALUES(?,?,?,?,?)
		 ON DUPLICATE KEY UPDATE target_text=VALUES(target_text), kind=VALUES(kind), updated_at=VALUES(updated_at)`,
		storyID, cut(src, 160), cut(dst, 240), kind, now(),
	)
	if err != nil {
		return nil, err
	}
	loadDictOverrides(ctx, db)
	return object{"ok": true, "message": fmt.Sprintf("Đã lưu và áp dụng ngay: %s → %s", src, dst)}, nil
}

func deleteDictOverride(ctx context.Context, db *sql.DB, id int) (object, error) {
	if id <= 0 {
		return nil, validation("ID mục từ điển không hợp lệ.")
	}
	if _, err := db.ExecContext(ctx, "DELETE FROM dict_overrides WHERE id=?", id); err != nil {
		return nil, err
	}
	loadDictOverrides(ctx, db)
	return object{"deleted": id}, nil
}

func testTranslation(text string, storyID int) object {
	src := strings.TrimSpace(text)
	if src == "" {
		return object{"converted": "", "issues": []string{}, "matched": []object{}}
	}
	converted := convertWithStory(src, storyID)
	dictOverridesMu.RLock()
	var matched []object
	if storyID > 0 {
		for k, v := range storyOverrides[storyID] {
			if strings.Contains(src, k) {
				matched = append(matched, object{"source": k, "target": v, "scope": "story"})
			}
		}
	}
	for k, v := range globalOverrides {
		if strings.Contains(src, k) {
			matched = append(matched, object{"source": k, "target": v, "scope": "global"})
		}
	}
	dictOverridesMu.RUnlock()
	return object{
		"converted": converted,
		"issues":    detectIssues(converted),
		"matched":   matched,
	}
}

func retranslateCatalog(ctx context.Context, db *sql.DB, mode string) (object, error) {
	// Stream source_catalog rows and update all rows that have issues (or all rows if mode == "all")
	rows, err := db.QueryContext(ctx, "SELECT source_id, story_id, title, original_title, COALESCE(description,''), COALESCE(original_description,'') FROM source_catalog WHERE original_title != ''")
	if err != nil {
		return nil, err
	}
	type fixItem struct {
		srcID   string
		storyID int64
		newT    string
		newD    string
		hasDesc bool
	}
	var fixes []fixItem
	for rows.Next() {
		var srcID, title, origTitle, desc, origDesc string
		var storyID sql.NullInt64
		if rows.Scan(&srcID, &storyID, &title, &origTitle, &desc, &origDesc) != nil {
			continue
		}
		needsTitle := mode == "all" || reHasHan.MatchString(title) || reHasBrace.MatchString(title) || reGluedDigitWord.MatchString(title)
		needsDesc := origDesc != "" && (mode == "all" || reHasHan.MatchString(desc) || reHasBrace.MatchString(desc))
		if !needsTitle && !needsDesc {
			continue
		}
		sid := int64(0)
		if storyID.Valid {
			sid = storyID.Int64
		}
		newT := title
		if needsTitle {
			newT = capitalize(convertWithStory(origTitle, int(sid)))
		}
		newD := desc
		if needsDesc {
			newD = convertWithStory(cut(origDesc, 1200), int(sid))
		}
		if newT != title || (needsDesc && newD != desc) {
			fixes = append(fixes, fixItem{srcID: srcID, storyID: sid, newT: newT, newD: newD, hasDesc: needsDesc})
		}
	}
	rows.Close()

	if len(fixes) == 0 {
		return object{"updated": 0, "message": "Không có tiêu đề hay mô tả nào cần dịch lại."}, nil
	}

	ts := now()
	updated := 0
	const batchSize = 400
	for start := 0; start < len(fixes); start += batchSize {
		end := min(start+batchSize, len(fixes))
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		for _, f := range fixes[start:end] {
			if f.hasDesc {
				_, err = tx.ExecContext(ctx, "UPDATE source_catalog SET title=?, description=?, updated_at=? WHERE source_id=?", cut(f.newT, 740), f.newD, ts, f.srcID)
			} else {
				_, err = tx.ExecContext(ctx, "UPDATE source_catalog SET title=?, updated_at=? WHERE source_id=?", cut(f.newT, 740), ts, f.srcID)
			}
			if err != nil {
				tx.Rollback()
				return nil, err
			}
			if f.storyID > 0 {
				_, _ = tx.ExecContext(ctx, "UPDATE stories SET title=?, updated_at=? WHERE id=?", cut(f.newT, 240), ts, f.storyID)
			}
			updated++
		}
		if err := tx.Commit(); err != nil {
			return nil, err
		}
	}

	return object{
		"updated": updated,
		"message": fmt.Sprintf("Đã dịch lại thành công %d truyện trong kho nguồn (và đồng bộ tiêu đề sang thư viện).", updated),
	}, nil
}

func retranslateStory(ctx context.Context, db *sql.DB, storyID int) (object, error) {
	if storyID <= 0 {
		return nil, validation("ID truyện không hợp lệ.")
	}
	var origTitle, origDesc string
	err := db.QueryRowContext(ctx, "SELECT COALESCE(original_title,''), COALESCE(original_description,'') FROM source_catalog WHERE story_id=? LIMIT 1", storyID).Scan(&origTitle, &origDesc)
	if err == sql.ErrNoRows {
		err = db.QueryRowContext(ctx, "SELECT COALESCE(original_title,''), '' FROM stories WHERE id=?", storyID).Scan(&origTitle, &origDesc)
	}
	if err != nil || origTitle == "" {
		return nil, validation("Không tìm thấy văn bản gốc tiếng Trung cho truyện này.")
	}
	newTitle := capitalize(convertWithStory(origTitle, storyID))
	ts := now()
	if origDesc != "" {
		newDesc := convertWithStory(cut(origDesc, 10000), storyID)
		_, _ = db.ExecContext(ctx, "UPDATE stories SET title=?, description=?, updated_at=? WHERE id=?", cut(newTitle, 240), newDesc, ts, storyID)
		_, _ = db.ExecContext(ctx, "UPDATE source_catalog SET title=?, description=?, updated_at=? WHERE story_id=?", cut(newTitle, 740), cut(newDesc, 1200), ts, storyID)
	} else {
		_, _ = db.ExecContext(ctx, "UPDATE stories SET title=?, updated_at=? WHERE id=?", cut(newTitle, 240), ts, storyID)
		_, _ = db.ExecContext(ctx, "UPDATE source_catalog SET title=?, updated_at=? WHERE story_id=?", cut(newTitle, 740), ts, storyID)
	}
	return object{
		"title":   newTitle,
		"message": fmt.Sprintf("Đã dịch lại tiêu đề & mô tả theo bộ từ điển riêng: %s", newTitle),
	}, nil
}
