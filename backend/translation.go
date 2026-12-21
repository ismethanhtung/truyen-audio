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
	items, err := rows(ctx, db, "SELECT id, story_id, source_text, target_text, kind, enabled, updated_at FROM dict_overrides"+where(terms)+" ORDER BY updated_at DESC, id DESC LIMIT 300", args...)
	if err != nil {
		return nil, err
	}
	stories, _ := rows(ctx, db, "SELECT id, title, COALESCE(original_title,'') AS original_title FROM stories ORDER BY id DESC LIMIT 200")
	dictOverridesMu.RLock()
	rules := object{
		"luat_nhan":   ruleFlags["luat_nhan"],
		"smart_le":    ruleFlags["smart_le"],
		"smart_de":    ruleFlags["smart_de"],
		"fix_spacing": ruleFlags["fix_spacing"],
	}
	dictOverridesMu.RUnlock()
	return object{
		"items":   items,
		"stories": stories,
		"rules":   rules,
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
	ensureHistoryTable(ctx, db)
	var prevTarget string
	_ = db.QueryRowContext(ctx, "SELECT target_text FROM dict_overrides WHERE story_id=? AND source_text=?", storyID, cut(src, 160)).Scan(&prevTarget)
	ts := now()
	_, err := db.ExecContext(ctx,
		`INSERT INTO dict_overrides(story_id, source_text, target_text, kind, updated_at)
		 VALUES(?,?,?,?,?)
		 ON DUPLICATE KEY UPDATE target_text=VALUES(target_text), kind=VALUES(kind), updated_at=VALUES(updated_at)`,
		storyID, cut(src, 160), cut(dst, 240), kind, ts,
	)
	if err != nil {
		return nil, err
	}
	oldLabel := prevTarget
	if oldLabel == "" {
		oldLabel = "(thêm mới)"
	}
	_, _ = db.ExecContext(ctx,
		"INSERT INTO translation_history(batch_id, scope, item_key, story_id, old_title, new_title, reverted, created_at) VALUES(?,?,?,?,?,?,0,?)",
		ts, "dict", cut(src, 64), storyID, oldLabel, cut(dst, 240), ts,
	)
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

func toggleDictOrRule(ctx context.Context, db *sql.DB, id int, ruleKey string, enabled bool) (object, error) {
	val := 0
	if enabled {
		val = 1
	}
	ts := now()
	if strings.TrimSpace(ruleKey) != "" {
		k := "rule:" + strings.TrimSpace(ruleKey)
		_, err := db.ExecContext(ctx,
			`INSERT INTO dict_overrides(story_id, source_text, target_text, kind, enabled, updated_at)
			 VALUES(-1, ?, 'rule', 'rule', ?, ?)
			 ON DUPLICATE KEY UPDATE enabled=VALUES(enabled), updated_at=VALUES(updated_at)`,
			k, val, ts,
		)
		if err != nil {
			return nil, err
		}
		loadDictOverrides(ctx, db)
		stateTxt := "Đã tắt"
		if enabled {
			stateTxt = "Đã bật"
		}
		return object{"ok": true, "message": fmt.Sprintf("%s quy tắc %s (áp dụng ngay).", stateTxt, ruleKey)}, nil
	}
	if id <= 0 {
		return nil, validation("ID mục từ điển không hợp lệ.")
	}
	if _, err := db.ExecContext(ctx, "UPDATE dict_overrides SET enabled=?, updated_at=? WHERE id=?", val, ts, id); err != nil {
		return nil, err
	}
	loadDictOverrides(ctx, db)
	return object{"ok": true, "enabled": enabled}, nil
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
		oldT    string
		newT    string
		oldD    string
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
			fixes = append(fixes, fixItem{srcID: srcID, storyID: sid, oldT: title, newT: newT, oldD: desc, newD: newD, hasDesc: needsDesc})
		}
	}
	rows.Close()

	if len(fixes) == 0 {
		return object{"updated": 0, "message": "Không có tiêu đề hay mô tả nào cần dịch lại."}, nil
	}

	ensureHistoryTable(ctx, db)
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
			_, _ = tx.ExecContext(ctx,
				"INSERT INTO translation_history(batch_id, scope, item_key, story_id, old_title, new_title, old_desc, new_desc, reverted, created_at) VALUES(?,?,?,?,?,?,?,?,0,?)",
				ts, "catalog", f.srcID, f.storyID, cut(f.oldT, 740), cut(f.newT, 740), f.oldD, f.newD, ts,
			)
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
		"updated":  updated,
		"batch_id": ts,
		"message":  fmt.Sprintf("Đã dịch lại %d truyện (đã lưu lịch sử đợt #%d — có thể hoàn tác bất cứ lúc nào).", updated, ts),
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

func extractSnippet(s string, re *regexp.Regexp) string {
	loc := re.FindStringIndex(s)
	if loc == nil {
		return ""
	}
	runes := []rune(s)
	// Map byte offset to rune index
	bytePos := 0
	runeIdx := 0
	for i, r := range runes {
		if bytePos >= loc[0] {
			runeIdx = i
			break
		}
		bytePos += len(string(r))
	}
	start := max(0, runeIdx-28)
	end := min(len(runes), runeIdx+45)
	snippet := strings.ReplaceAll(string(runes[start:end]), "\n", " ")
	if start > 0 {
		snippet = "…" + snippet
	}
	if end < len(runes) {
		snippet += "…"
	}
	return strings.TrimSpace(snippet)
}

func loadStoryChapterBody(ctx context.Context, storyID int64, seq int, dbBody string) string {
	if dbBody != "" {
		return dbBody
	}
	if r2 != nil {
		if b, err := r2.GetChapter(ctx, storyID, seq); err == nil {
			return b
		}
	}
	return ""
}

func auditStoryChapters(ctx context.Context, db *sql.DB, storyID int) (object, error) {
	if storyID <= 0 {
		return nil, validation("Vui lòng chọn một truyện để kiểm tra nội dung.")
	}
	var storyTitle string
	if err := db.QueryRowContext(ctx, "SELECT title FROM stories WHERE id=?", storyID).Scan(&storyTitle); err != nil {
		return nil, validation("Không tìm thấy truyện.")
	}
	qRows, err := db.QueryContext(ctx, "SELECT seq, COALESCE(title,''), COALESCE(body,'') FROM chapters WHERE story_id=? ORDER BY seq ASC", storyID)
	if err != nil {
		return nil, err
	}
	defer qRows.Close()

	var total, cjkCount, braceCount, spacingCount int
	hanFreq := map[string]int{}
	var samples []object

	for qRows.Next() {
		var seq int
		var title, dbBody string
		if qRows.Scan(&seq, &title, &dbBody) != nil {
			continue
		}
		total++
		body := loadStoryChapterBody(ctx, int64(storyID), seq, dbBody)
		combined := title + "\n" + body
		hasCjk := reHasHan.MatchString(combined)
		hasBrace := reHasBrace.MatchString(combined)
		hasGlue := reGluedDigitWord.MatchString(combined)
		if hasCjk {
			cjkCount++
			for _, tok := range reHanSeq.FindAllString(combined, -1) {
				hanFreq[tok]++
			}
		}
		if hasBrace {
			braceCount++
		}
		if hasGlue {
			spacingCount++
		}
		if (hasCjk || hasBrace || hasGlue) && len(samples) < 30 {
			var issues []string
			var snippet string
			if hasCjk {
				issues = append(issues, "Sót chữ Hán")
				snippet = extractSnippet(combined, reHasHan)
			}
			if hasBrace {
				issues = append(issues, "Lỗi {a:b}")
				if snippet == "" {
					snippet = extractSnippet(combined, reHasBrace)
				}
			}
			if hasGlue {
				issues = append(issues, "Dính số-chữ")
				if snippet == "" {
					snippet = extractSnippet(combined, reGluedDigitWord)
				}
			}
			samples = append(samples, object{
				"sequence": seq,
				"title":    title,
				"issues":   issues,
				"snippet":  snippet,
			})
		}
	}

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
	if len(pairs) > 25 {
		pairs = pairs[:25]
	}
	topMissing := make([]object, 0, len(pairs))
	for _, p := range pairs {
		topMissing = append(topMissing, object{
			"token":     p.token,
			"count":     p.count,
			"suggested": convertWithStory(p.token, storyID),
		})
	}

	return object{
		"story_id":         storyID,
		"story_title":      storyTitle,
		"total_chapters":   total,
		"cjk_chapters":     cjkCount,
		"brace_chapters":   braceCount,
		"spacing_chapters": spacingCount,
		"top_missing":      topMissing,
		"samples":          samples,
	}, nil
}

func cleanVietnameseText(s string, storyID int, findStr, replaceStr string) string {
	out := s
	if reHasBrace.MatchString(out) {
		out = reBraceChoice.ReplaceAllString(out, "$1")
	}
	if reHasHan.MatchString(out) {
		out = reHanSeq.ReplaceAllStringFunc(out, func(tok string) string {
			conv := strings.TrimSpace(convertWithStory(tok, storyID))
			if conv == "" {
				return tok
			}
			return " " + conv + " "
		})
	}
	if reGluedDigitWord.MatchString(out) {
		out = reDigitLetter.ReplaceAllString(out, "$1 $2")
		out = reLetterDigit.ReplaceAllString(out, "$1 $2")
	}
	if findStr != "" {
		out = strings.ReplaceAll(out, findStr, replaceStr)
	}
	if out != s {
		out = spaces.ReplaceAllString(out, " ")
		out = before.ReplaceAllString(after.ReplaceAllString(out, "$1"), "$1")
	}
	return out
}

func fixStoryChapters(ctx context.Context, db *sql.DB, storyID int, findStr, replaceStr string) (object, error) {
	if storyID <= 0 {
		return nil, validation("Vui lòng chọn một truyện để sửa nội dung.")
	}
	qRows, err := db.QueryContext(ctx, "SELECT id, seq, COALESCE(title,''), COALESCE(body,'') FROM chapters WHERE story_id=? ORDER BY seq ASC", storyID)
	if err != nil {
		return nil, err
	}
	type chRow struct {
		id     string
		seq    int
		title  string
		dbBody string
	}
	var all []chRow
	for qRows.Next() {
		var r chRow
		if qRows.Scan(&r.id, &r.seq, &r.title, &r.dbBody) == nil {
			all = append(all, r)
		}
	}
	qRows.Close()

	// Group chapters by 100-chapter R2 bundle so we only rewrite touched bundles
	type bundleEntry struct {
		chapters map[int]string
		dirty    bool
	}
	bundles := map[int]*bundleEntry{}
	var titleFixes []struct {
		id    string
		title string
	}
	fixedChapters := 0

	for _, r := range all {
		body := loadStoryChapterBody(ctx, int64(storyID), r.seq, r.dbBody)
		newTitle := cleanVietnameseText(r.title, storyID, findStr, replaceStr)
		newBody := cleanVietnameseText(body, storyID, findStr, replaceStr)

		bIdx := bundleIndex(r.seq)
		if bundles[bIdx] == nil {
			bundles[bIdx] = &bundleEntry{chapters: map[int]string{}}
		}
		bundles[bIdx].chapters[r.seq] = newBody

		changed := false
		if newTitle != r.title {
			titleFixes = append(titleFixes, struct {
				id    string
				title string
			}{r.id, cut(newTitle, 240)})
			changed = true
		}
		if newBody != body {
			bundles[bIdx].dirty = true
			changed = true
		}
		if changed {
			fixedChapters++
		}
	}

	if fixedChapters == 0 {
		return object{"fixed": 0, "bundles": 0, "message": "Không có chương nào bị lỗi hoặc khớp từ cần thay thế."}, nil
	}

	// Update modified titles in MySQL
	if len(titleFixes) > 0 {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return nil, err
		}
		for _, tf := range titleFixes {
			if _, err := tx.ExecContext(ctx, "UPDATE chapters SET title=? WHERE id=?", tf.title, tf.id); err != nil {
				tx.Rollback()
				return nil, err
			}
		}
		if err := tx.Commit(); err != nil {
			return nil, err
		}
	}

	// Rewrite only dirty bundles to R2 (or MySQL fallback if R2 disabled)
	dirtyChapters := map[int]string{}
	dirtyBundleCount := 0
	for _, b := range bundles {
		if b.dirty {
			dirtyBundleCount++
			for seq, body := range b.chapters {
				dirtyChapters[seq] = body
			}
		}
	}
	if len(dirtyChapters) > 0 {
		if r2 != nil {
			if _, err := r2.PutBookChapters(ctx, int64(storyID), dirtyChapters); err != nil {
				return nil, err
			}
		} else {
			tx, err := db.BeginTx(ctx, nil)
			if err != nil {
				return nil, err
			}
			for seq, body := range dirtyChapters {
				if _, err := tx.ExecContext(ctx, "UPDATE chapters SET body=? WHERE story_id=? AND seq=?", body, storyID, seq); err != nil {
					tx.Rollback()
					return nil, err
				}
			}
			if err := tx.Commit(); err != nil {
				return nil, err
			}
		}
	}

	ensureHistoryTable(ctx, db)
	ts := now()
	oldDesc := "Tự động sửa lỗi R2 (chữ Hán / {a:b} / khoảng trắng)"
	newDesc := fmt.Sprintf("Đã sửa %d chương (%d gói R2)", fixedChapters, dirtyBundleCount)
	if findStr != "" {
		oldDesc = findStr
		newDesc = fmt.Sprintf("%s (%d chương)", replaceStr, fixedChapters)
	}
	_, _ = db.ExecContext(ctx,
		"INSERT INTO translation_history(batch_id, scope, item_key, story_id, old_title, new_title, reverted, created_at) VALUES(?,?,?,?,?,?,0,?)",
		ts, "chapters", fmt.Sprintf("story_%d", storyID), storyID, cut(oldDesc, 740), cut(newDesc, 740), ts,
	)
	return object{
		"fixed":   fixedChapters,
		"bundles": dirtyBundleCount,
		"message": fmt.Sprintf("Đã sửa sạch %d chương (cập nhật %d gói R2).", fixedChapters, dirtyBundleCount),
	}, nil
}

func ensureHistoryTable(ctx context.Context, db *sql.DB) {
	_, _ = db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS translation_history (
		id INT AUTO_INCREMENT PRIMARY KEY,
		batch_id BIGINT NOT NULL,
		scope VARCHAR(24) NOT NULL DEFAULT 'catalog',
		item_key VARCHAR(64) NOT NULL,
		story_id BIGINT NOT NULL DEFAULT 0,
		old_title VARCHAR(760) NOT NULL,
		new_title VARCHAR(760) NOT NULL,
		old_desc TEXT,
		new_desc TEXT,
		reverted TINYINT NOT NULL DEFAULT 0,
		created_at BIGINT NOT NULL,
		KEY idx_hist_batch (batch_id, id),
		KEY idx_hist_created (created_at DESC)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`)
}

func retranslateSelected(ctx context.Context, db *sql.DB, rawKeys string) (object, error) {
	var keys []string
	for _, k := range strings.Split(rawKeys, ",") {
		k = strings.TrimSpace(k)
		if k != "" {
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 {
		return nil, validation("Chưa chọn dòng nào để dịch lại.")
	}
	ensureHistoryTable(ctx, db)
	ts := now()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	updated := 0
	for _, srcID := range keys {
		var title, origTitle, desc, origDesc string
		var storyID sql.NullInt64
		if err := tx.QueryRowContext(ctx, "SELECT title, original_title, COALESCE(description,''), COALESCE(original_description,''), story_id FROM source_catalog WHERE source_id=?", srcID).Scan(&title, &origTitle, &desc, &origDesc, &storyID); err != nil || origTitle == "" {
			continue
		}
		sid := int64(0)
		if storyID.Valid {
			sid = storyID.Int64
		}
		newT := capitalize(convertWithStory(origTitle, int(sid)))
		newD := desc
		if origDesc != "" {
			newD = convertWithStory(cut(origDesc, 1200), int(sid))
		}
		if newT == title && newD == desc {
			continue
		}
		_, _ = tx.ExecContext(ctx,
			"INSERT INTO translation_history(batch_id, scope, item_key, story_id, old_title, new_title, old_desc, new_desc, reverted, created_at) VALUES(?,?,?,?,?,?,?,?,0,?)",
			ts, "catalog", srcID, sid, cut(title, 740), cut(newT, 740), desc, newD, ts,
		)
		if origDesc != "" {
			_, _ = tx.ExecContext(ctx, "UPDATE source_catalog SET title=?, description=?, updated_at=? WHERE source_id=?", cut(newT, 740), newD, ts, srcID)
		} else {
			_, _ = tx.ExecContext(ctx, "UPDATE source_catalog SET title=?, updated_at=? WHERE source_id=?", cut(newT, 740), ts, srcID)
		}
		if sid > 0 {
			_, _ = tx.ExecContext(ctx, "UPDATE stories SET title=?, updated_at=? WHERE id=?", cut(newT, 240), ts, sid)
		}
		updated++
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return object{
		"updated":  updated,
		"batch_id": ts,
		"message":  fmt.Sprintf("Đã áp dụng %d dòng đã chọn (đã lưu lịch sử để có thể hoàn tác).", updated),
	}, nil
}

func listTranslationHistory(ctx context.Context, db *sql.DB, batchID int64) (object, error) {
	ensureHistoryTable(ctx, db)
	batches, err := rows(ctx, db, `SELECT batch_id, MIN(scope) AS scope, COUNT(*) AS total, SUM(reverted=0) AS active, MAX(created_at) AS created_at
		FROM translation_history GROUP BY batch_id ORDER BY batch_id DESC LIMIT 20`)
	if err != nil {
		return nil, err
	}
	var items []object
	if batchID > 0 {
		items, err = rows(ctx, db, `SELECT id, batch_id, scope, item_key, story_id, old_title, new_title, reverted, created_at
			FROM translation_history WHERE batch_id=? ORDER BY id DESC LIMIT 100`, batchID)
	} else {
		items, err = rows(ctx, db, `SELECT id, batch_id, scope, item_key, story_id, old_title, new_title, reverted, created_at
			FROM translation_history ORDER BY id DESC LIMIT 100`)
	}
	if err != nil {
		return nil, err
	}
	recentCatalog, _ := rows(ctx, db, `SELECT source_id, story_id, title, original_title, updated_at
		FROM source_catalog WHERE original_title != '' ORDER BY updated_at DESC LIMIT 60`)
	return object{"batches": batches, "items": items, "recent_catalog": recentCatalog}, nil
}

func undoTranslation(ctx context.Context, db *sql.DB, rowID int, batchStr string) (object, error) {
	ensureHistoryTable(ctx, db)
	var query string
	var arg any
	if rowID > 0 {
		query = "SELECT id, scope, item_key, story_id, old_title, COALESCE(old_desc,'') FROM translation_history WHERE id=? AND reverted=0"
		arg = rowID
	} else if strings.TrimSpace(batchStr) != "" {
		query = "SELECT id, scope, item_key, story_id, old_title, COALESCE(old_desc,'') FROM translation_history WHERE batch_id=? AND reverted=0"
		arg = strings.TrimSpace(batchStr)
	} else {
		return nil, validation("Thiếu mã dòng hoặc mã đợt cần hoàn tác.")
	}
	qRows, err := db.QueryContext(ctx, query, arg)
	if err != nil {
		return nil, err
	}
	type rev struct {
		id      int
		scope   string
		itemKey string
		storyID int64
		oldT    string
		oldD    string
	}
	var list []rev
	for qRows.Next() {
		var r rev
		if qRows.Scan(&r.id, &r.scope, &r.itemKey, &r.storyID, &r.oldT, &r.oldD) == nil {
			list = append(list, r)
		}
	}
	qRows.Close()
	if len(list) == 0 {
		return object{"reverted": 0, "message": "Mục này đã được hoàn tác trước đó hoặc không tồn tại."}, nil
	}
	ts := now()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	reloadDict := false
	for _, r := range list {
		if r.scope == "dict" {
			if r.oldT == "(thêm mới)" || r.oldT == "" {
				_, _ = tx.ExecContext(ctx, "DELETE FROM dict_overrides WHERE story_id=? AND source_text=?", r.storyID, r.itemKey)
			} else {
				_, _ = tx.ExecContext(ctx, "UPDATE dict_overrides SET target_text=?, updated_at=? WHERE story_id=? AND source_text=?", r.oldT, ts, r.storyID, r.itemKey)
			}
			reloadDict = true
		} else if r.scope == "catalog" {
			if r.oldD != "" {
				_, _ = tx.ExecContext(ctx, "UPDATE source_catalog SET title=?, description=?, updated_at=? WHERE source_id=?", r.oldT, r.oldD, ts, r.itemKey)
			} else {
				_, _ = tx.ExecContext(ctx, "UPDATE source_catalog SET title=?, updated_at=? WHERE source_id=?", r.oldT, ts, r.itemKey)
			}
			if r.storyID > 0 {
				_, _ = tx.ExecContext(ctx, "UPDATE stories SET title=?, updated_at=? WHERE id=?", cut(r.oldT, 240), ts, r.storyID)
			}
		}
		_, _ = tx.ExecContext(ctx, "UPDATE translation_history SET reverted=1 WHERE id=?", r.id)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	if reloadDict {
		loadDictOverrides(ctx, db)
	}
	return object{
		"reverted": len(list),
		"message":  fmt.Sprintf("Đã hoàn tác %d mục về trạng thái trước đó.", len(list)),
	}, nil
}
