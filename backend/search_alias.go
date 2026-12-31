package main

import (
	"context"
	"database/sql"
	"strings"
	"sync"
	"unicode"
)

// polyphonicHanViet lists common Chinese characters in novel titles & author names
// whose distinct Hán-Việt readings differ even after Vietnamese diacritic stripping.
var polyphonicHanViet = map[rune][]string{
	'重': {"trung", "trong"},
	'行': {"hanh", "hang"},
	'乐': {"lac", "nhac"},
	'降': {"giang", "hang"},
	'朝': {"trieu", "chao"},
	'大': {"dai", "thai"},
	'说': {"thuyet", "duyet"},
	'还': {"hoan", "hai"},
	'邪': {"ta", "gia"},
	'恶': {"ac", "o"},
	'度': {"do", "dac"},
	'宿': {"tuc", "tu"},
	'参': {"tham", "sam"},
	'校': {"hieu", "giao"},
	'强': {"cuong", "mien"},
	'率': {"suat", "luat"},
	'单': {"don", "thien"},
	'番': {"phan", "phien"},
	'乾': {"can", "kien"},
	'奇': {"ky", "co"},
	'盛': {"thinh", "thanh"},
	'叶': {"diep", "hiep"},
	'食': {"thuc", "tu"},
	'辟': {"tich", "pi"},
	'弹': {"dan"},
}

func isASCIIVowel(b byte) bool {
	switch b {
	case 'a', 'e', 'i', 'o', 'u', 'y':
		return true
	}
	return false
}

// viYIVariant returns the Vietnamese y <-> i orthographic alternate for open syllables
// where y/i is the sole nuclear vowel (e.g. ky<->ki, quy<->qui, ly<->li, my<->mi, ty<->ti),
// while strictly preserving diphthongs like lai!=lay, tai!=tay, hai!=hay, thuy!=thui.
func viYIVariant(tok string) string {
	n := len(tok)
	if n == 0 {
		return ""
	}
	last := tok[n-1]
	if last != 'y' && last != 'i' {
		return ""
	}
	prefix := tok[:n-1]
	if prefix == "" {
		if last == 'y' {
			return "i"
		}
		return "y"
	}
	if strings.EqualFold(prefix, "qu") {
		if last == 'y' {
			return prefix + "i"
		}
		return prefix + "y"
	}
	for i := 0; i < len(prefix); i++ {
		c := prefix[i]
		if c < 'a' || c > 'z' || isASCIIVowel(c) {
			return ""
		}
	}
	if last == 'y' {
		return prefix + "i"
	}
	return prefix + "y"
}

// preferYSyllables converts i-ending Vietnamese Hán-Việt syllables (ki->ky, qui->quy, li->ly)
// into the standard y-form used by HanViet.txt & bundle.tsv for exact-match tier ranking.
func preferYSyllables(normPhrase string) string {
	if normPhrase == "" {
		return ""
	}
	parts := strings.Fields(normPhrase)
	changed := false
	for idx, p := range parts {
		if strings.HasSuffix(p, "i") {
			if alt := viYIVariant(p); alt != "" {
				parts[idx] = alt
				changed = true
			}
		}
	}
	if !changed {
		return normPhrase
	}
	return strings.Join(parts, " ")
}

// missingHanVietFallbacks restores standard Hán-Việt readings for particles/characters
// whose values are intentionally blank in HanViet.txt (e.g. 的=đích, 了=liễu) so pen names
// like "爱潜水的乌贼" ("Ái Tiềm Thủy Đích Ô Tặc") & titles with 的/了 match Hán-Việt queries!
var missingHanVietFallbacks = map[rune]string{
	'的': "đích",
	'旳': "đích",
	'了': "liễu",
	'冇': "mão",
	'垩': "ác",
}

// hanVietMixed converts a Chinese (or mixed Chinese + alphanumeric) string into its
// Hán-Việt reading while keeping embedded numbers/Latin words intact (e.g. "斗罗4" -> "đấu la 4").
func hanVietMixed(d *flatDict, raw string) (lower string, titled string) {
	raw = strings.TrimSpace(raw)
	if raw == "" || d == nil || len(d.hanviet) == 0 {
		return "", ""
	}
	simp := TradToSimp(raw)
	var parts []string
	var alnum strings.Builder
	flushAlnum := func() {
		if alnum.Len() > 0 {
			parts = append(parts, alnum.String())
			alnum.Reset()
		}
	}
	for _, r := range simp {
		if hv, ok := d.hanviet[r]; ok && hv != "" {
			flushAlnum()
			parts = append(parts, hv)
		} else if fb, ok := missingHanVietFallbacks[r]; ok {
			flushAlnum()
			parts = append(parts, fb)
		} else if unicode.IsLetter(r) || unicode.IsDigit(r) {
			alnum.WriteRune(unicode.ToLower(r))
		} else {
			flushAlnum()
		}
	}
	flushAlnum()
	if len(parts) == 0 {
		return "", ""
	}
	joined := strings.Join(parts, " ")
	return joined, capitalize(joined)
}

// NovelHanVietTitle returns a clean Title-Case Hán-Việt reading of origTitle
// ONLY when it meaningfully differs from the displayed VietPhrase title (e.g. "剑来": display "Kiếm Tới" -> alt "Kiếm Lai").
func NovelHanVietTitle(origTitle, displayTitle string) string {
	origTitle = strings.TrimSpace(origTitle)
	if origTitle == "" {
		return ""
	}
	dict, err := dictionary()
	if err != nil || dict == nil {
		return ""
	}
	hvLower, hvTitled := hanVietMixed(dict, origTitle)
	if hvLower == "" {
		return ""
	}
	if preferYSyllables(normalizeVI(hvLower)) == preferYSyllables(normalizeVI(displayTitle)) {
		return ""
	}
	return hvTitled
}

// buildNovelSearchFields computes:
//  1. hanvietNorm: pure normalized Hán-Việt reading of original_title (e.g. "剑来" -> "kiem lai", "赤心巡天" -> "xich tam tuan thien")
//  2. searchExtra: compact deduplicated extra tokens covering alternative VietPhrase meanings (LookupAll),
//     polyphonic Hán-Việt readings (trùng/trọng, hành/hàng...), and both Hán-Việt & VietPhrase readings of original_author.
func buildNovelSearchFields(origTitle, origAuthor, title, author string) (hanvietNorm string, searchExtra string) {
	origTitleSimp := TradToSimp(strings.TrimSpace(origTitle))
	origAuthorSimp := TradToSimp(strings.TrimSpace(origAuthor))
	titleNorm := normalizeVI(title)
	authorNorm := normalizeVI(author)

	dict, _ := dictionary()
	if dict != nil && origTitleSimp != "" {
		hvLower, _ := hanVietMixed(dict, origTitleSimp)
		hanvietNorm = normalizeVI(hvLower)
	}
	if hanvietNorm == "" {
		hanvietNorm = titleNorm
	}

	seen := make(map[string]bool, 32)
	markTokens := func(s string) {
		for _, tok := range strings.Fields(s) {
			if tok != "" {
				seen[tok] = true
			}
		}
	}
	markTokens(titleNorm)
	markTokens(hanvietNorm)
	markTokens(authorNorm)

	var extras []string
	extraBytes := 0
	const maxExtraBytes = 260

	addPhrase := func(raw string) {
		if raw == "" || extraBytes >= maxExtraBytes {
			return
		}
		norm := normalizeVI(raw)
		if norm == "" {
			return
		}
		for _, tok := range strings.Fields(norm) {
			if tok == "" || seen[tok] {
				continue
			}
			if extraBytes+len(tok)+1 > maxExtraBytes {
				return
			}
			seen[tok] = true
			extras = append(extras, tok)
			extraBytes += len(tok) + 1
		}
	}

	if dict != nil {
		// 1. Author Hán-Việt + Author VietPhrase (e.g. "烽火戏诸侯" -> "phong hoa hi chu hau" + "khoi lua treu"; "爱潜水的乌贼" -> "ai tiem thuy dich o tac" + "con muc")
		if origAuthorSimp != "" {
			if ahv, _ := hanVietMixed(dict, origAuthorSimp); ahv != "" {
				addPhrase(ahv)
			}
			addPhrase(convertWithStory(origAuthorSimp, 0))
		}

		// 2. Polyphonic Hán-Việt readings in title & author
		for _, r := range origTitleSimp {
			for _, alt := range polyphonicHanViet[r] {
				addPhrase(alt)
			}
		}
		for _, r := range origAuthorSimp {
			for _, alt := range polyphonicHanViet[r] {
				addPhrase(alt)
			}
		}

		// 3. Multi-meaning VietPhrase LookupAll across 4..1-rune spans of original_title
		tRunes := []rune(origTitleSimp)
		if len(tRunes) > 16 {
			tRunes = tRunes[:16]
		}
		for win := 4; win >= 1 && extraBytes < maxExtraBytes; win-- {
			if win > len(tRunes) {
				continue
			}
			maxMeanings := 4
			if win == 1 {
				maxMeanings = 2
			}
			for i := 0; i+win <= len(tRunes) && extraBytes < maxExtraBytes; i++ {
				span := tRunes[i : i+win]
				allHan := true
				for _, r := range span {
					if !unicode.Is(unicode.Han, r) {
						allHan = false
						break
					}
				}
				if !allHan {
					continue
				}
				meanings := dict.LookupAll(string(span))
				for mIdx, m := range meanings {
					if mIdx >= maxMeanings {
						break
					}
					addPhrase(m)
				}
			}
		}

		// 4. Multi-meaning VietPhrase LookupAll across 4..1-rune spans of original_author
		aRunes := []rune(origAuthorSimp)
		if len(aRunes) > 10 {
			aRunes = aRunes[:10]
		}
		for win := 4; win >= 1 && extraBytes < maxExtraBytes; win-- {
			if win > len(aRunes) {
				continue
			}
			for i := 0; i+win <= len(aRunes) && extraBytes < maxExtraBytes; i++ {
				meanings := dict.LookupAll(string(aRunes[i : i+win]))
				for mIdx, m := range meanings {
					if mIdx >= 4 {
						break
					}
					addPhrase(m)
				}
			}
		}
	}

	return cut(hanvietNorm, 295), cut(strings.Join(extras, " "), 295)
}

// cleanSearchTokens splits a raw query (after Traditional->Simplified conversion & accent folding)
// into safe alphanumeric/CJK tokens for FTS5.
func cleanSearchTokens(raw string) []string {
	simp := TradToSimp(strings.TrimSpace(raw))
	normed := normalizeVI(simp)
	if normed == "" {
		return nil
	}
	var tokens []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			tokens = append(tokens, cur.String())
			cur.Reset()
		}
	}
	for _, r := range normed {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			cur.WriteRune(r)
		} else {
			flush()
		}
	}
	flush()
	return tokens
}

func formatFTSTokenWithYI(tok string) string {
	if alt := viYIVariant(tok); alt != "" && alt != tok {
		return `("` + tok + `"* OR "` + alt + `"*)`
	}
	return `"` + tok + `"*`
}

func formatFTSTokenExactWithYI(tok string) string {
	if alt := viYIVariant(tok); alt != "" && alt != tok {
		return `("` + tok + `" OR "` + alt + `")`
	}
	return `"` + tok + `"`
}

// Reverse Hán-Việt <-> VietPhrase phrase synonym index for zero-match rescue
// (also makes "kiếm lai" -> "Kiếm Tới" and "xích tâm tuần thiên" -> "Lòng Son Tuần Tra"
// work on millisecond 0 even before background FTS5 backfill finishes on 1.2M existing rows!).
var (
	synonymOnce sync.Once
	synonymMap  map[string][]string
)

func getSearchSynonymMap() map[string][]string {
	synonymOnce.Do(func() {
		m := make(map[string][]string, 8192)
		dict, err := dictionary()
		if err != nil || dict == nil {
			synonymMap = m
			return
		}
		addSyn := func(src, dst string) {
			if src == "" || dst == "" || src == dst {
				return
			}
			// Only keep clean 1-to-3-word Vietnamese equivalents
			dstFields := strings.Fields(dst)
			if len(dstFields) == 0 || len(dstFields) > 3 {
				return
			}
			for _, tok := range dstFields {
				for i := 0; i < len(tok); i++ {
					c := tok[i]
					if (c < 'a' || c > 'z') && (c < '0' || c > '9') {
						return
					}
				}
			}
			list := m[src]
			if len(list) >= 5 {
				return
			}
			for _, ex := range list {
				if ex == dst {
					return
				}
			}
			m[src] = append(list, dst)
		}

		// 1. Seed single-character Hán-Việt <-> primary VietPhrase (e.g. 来: lai <-> toi)
		for r, hvRaw := range dict.hanviet {
			hv := normalizeVI(hvRaw)
			if hv == "" {
				continue
			}
			meanings := dict.LookupAll(string(r))
			for i, vpRaw := range meanings {
				if i >= 2 {
					break
				}
				vp := normalizeVI(vpRaw)
				addSyn(hv, vp)
				addSyn(vp, hv)
			}
		}

		// 2. Seed 2-character Chinese compounds from bundle.tsv (e.g. 赤心: xich tam <-> long son, 巡天: tuan thien <-> tuan tra, 凡人: pham nhan <-> nguoi binh thuong, 遮天: gia thien <-> che troi)
		for _, e := range dict.entries {
			if e.kLen < 6 || e.kLen > 6 || e.vLen == 0 {
				// Most 2-char UTF-8 Han words are 6 bytes
				continue
			}
			key := string(dict.data[e.kOff : e.kOff+uint32(e.kLen)])
			rs := []rune(key)
			if len(rs) != 2 || !unicode.Is(unicode.Han, rs[0]) || !unicode.Is(unicode.Han, rs[1]) {
				continue
			}
			hv1, ok1 := dict.hanviet[rs[0]]
			hv2, ok2 := dict.hanviet[rs[1]]
			if !ok1 || !ok2 {
				continue
			}
			hv := normalizeVI(hv1 + " " + hv2)
			val := string(dict.data[e.vOff : e.vOff+uint32(e.vLen)])
			first := val
			if sl := strings.IndexByte(val, '/'); sl >= 0 {
				first = val[:sl]
			}
			vp := normalizeVI(first)
			addSyn(hv, vp)
			addSyn(vp, hv)
		}
		synonymMap = m
	})
	return synonymMap
}

func formatFTSPhraseExact(phrase string) string {
	toks := strings.Fields(phrase)
	if len(toks) == 0 {
		return ""
	}
	if len(toks) == 1 {
		return formatFTSTokenExactWithYI(toks[0])
	}
	parts := make([]string, len(toks))
	for i, t := range toks {
		parts[i] = formatFTSTokenExactWithYI(t)
	}
	return "(" + strings.Join(parts, " AND ") + ")"
}

// buildSynonymRescueFTS5Query expands a 1..6-token Vietnamese query with Hán-Việt <-> VietPhrase
// bigram & unigram synonyms when the direct FTS5 query finds 0 rows (or on un-backfilled rows).
func buildSynonymRescueFTS5Query(raw string) string {
	tokens := cleanSearchTokens(raw)
	if len(tokens) == 0 || len(tokens) > 6 {
		return ""
	}
	syns := getSearchSynonymMap()
	if len(syns) == 0 {
		return ""
	}

	var groups []string
	expanded := false
	for i := 0; i < len(tokens); {
		// Prefer 2-syllable compound match first (e.g. "xich tam" -> "long son", "tuan thien" -> "tuan tra", "pham nhan" -> "nguoi binh thuong")
		if i+1 < len(tokens) {
			bi := tokens[i] + " " + tokens[i+1]
			biY := preferYSyllables(bi)
			alts := syns[bi]
			if len(alts) == 0 && biY != bi {
				alts = syns[biY]
			}
			if len(alts) > 0 {
				opts := []string{formatFTSPhraseExact(bi)}
				for _, a := range alts {
					if f := formatFTSPhraseExact(a); f != "" {
						opts = append(opts, f)
					}
				}
				if len(opts) > 1 {
					groups = append(groups, "("+strings.Join(opts, " OR ")+")")
					expanded = true
					i += 2
					continue
				}
			}
		}

		// Single-syllable synonym match (e.g. "lai" -> "toi")
		uni := tokens[i]
		uniY := preferYSyllables(uni)
		alts := syns[uni]
		if len(alts) == 0 && uniY != uni {
			alts = syns[uniY]
		}
		if len(alts) > 0 {
			opts := []string{formatFTSTokenExactWithYI(uni)}
			for _, a := range alts {
				if f := formatFTSPhraseExact(a); f != "" {
					opts = append(opts, f)
				}
			}
			if len(opts) > 1 {
				groups = append(groups, "("+strings.Join(opts, " OR ")+")")
				expanded = true
				i++
				continue
			}
		}

		groups = append(groups, formatFTSTokenExactWithYI(uni))
		i++
	}

	if !expanded {
		return ""
	}
	return strings.Join(groups, " AND ")
}

// buildSearchRelevanceOrderSQL orders FTS5 search results so exact & Hán-Việt title matches
// (e.g. "kiếm lai" -> "剑来", "xích tâm tuần thiên" -> "赤心巡天", "già thiên" -> "遮天")
// always rank #1 ahead of derivative fanfics or partial-token matches.
func buildSearchRelevanceOrderSQL(rawQuery string) (string, []any) {
	qSimp := TradToSimp(strings.TrimSpace(rawQuery))
	qNorm := normalizeVI(qSimp)
	if qNorm == "" {
		return "n.hot_score DESC, n.id DESC", nil
	}
	qNormY := preferYSyllables(qNorm)
	pref1 := prefixLike(qNorm + " ")
	pref2 := prefixLike(qNormY + " ")

	orderSQL := `CASE
		WHEN (n.original_title = ? OR n.title_norm IN (?, ?) OR n.hanviet_norm IN (?, ?)) AND n.best_chapter_count > 0 THEN 0
		WHEN n.original_title = ? OR n.title_norm IN (?, ?) OR n.hanviet_norm IN (?, ?) THEN 1
		WHEN n.title_norm LIKE ? ESCAPE '!' OR n.title_norm LIKE ? ESCAPE '!' OR n.hanviet_norm LIKE ? ESCAPE '!' OR n.hanviet_norm LIKE ? ESCAPE '!' THEN 2
		WHEN n.original_author = ? OR n.author_norm IN (?, ?) THEN 3
		WHEN INSTR(n.title_norm, ?) > 0 OR INSTR(n.title_norm, ?) > 0 OR INSTR(n.hanviet_norm, ?) > 0 OR INSTR(n.hanviet_norm, ?) > 0 OR INSTR(n.original_title, ?) > 0 THEN 4
		ELSE 5
	END ASC,
	CASE WHEN n.best_chapter_count > 0 THEN 0 ELSE 1 END ASC,
	CASE WHEN n.source_count >= 3 THEN 0 ELSE 1 END ASC,
	LENGTH(n.original_title) ASC,
	n.quality_score DESC,
	n.source_count DESC,
	n.id DESC`

	orderArgs := []any{
		qSimp, qNorm, qNormY, qNorm, qNormY,
		qSimp, qNorm, qNormY, qNorm, qNormY,
		pref1, pref2, pref1, pref2,
		qSimp, qNorm, qNormY,
		qNorm, qNormY, qNorm, qNormY, qSimp,
	}
	return orderSQL, orderArgs
}

// resolveSQLiteSearchIDs resolves a bounded candidate set of novel IDs (<= 680 rows)
// in ~2-6ms using B-Tree exact/prefix title lookup + FTS5 BM25 inverted-index ranking.
// This eliminates unbounded 300,000-row random heap reads on short/common Vietnamese syllables (like "đế bá", "kiếm", "ta")!
func resolveSQLiteSearchIDs(ctx context.Context, db *sql.DB, rawQuery string) ([]int64, error) {
	qSimp := TradToSimp(strings.TrimSpace(rawQuery))
	qNorm := normalizeVI(qSimp)
	if qNorm == "" && qSimp == "" {
		return nil, nil
	}
	qNormY := preferYSyllables(qNorm)

	seen := make(map[int64]struct{}, 700)
	ids := make([]int64, 0, 700)
	addID := func(id int64) {
		if id <= 0 {
			return
		}
		if _, dup := seen[id]; !dup {
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}

	// 1. O(1) B-Tree Exact & Title-Prefix Pin (uq_novel_orig_title + idx_novel_title_norm -> ~0.2ms!)
	if qSimp != "" {
		var exactOrigID int64
		if db.QueryRowContext(ctx, "SELECT id FROM novels WHERE original_title = ? LIMIT 1", qSimp).Scan(&exactOrigID) == nil {
			addID(exactOrigID)
		}
	}
	pinByTitleNorm := func(tn string) {
		if tn == "" {
			return
		}
		if rs, err := db.QueryContext(ctx, "SELECT id FROM novels WHERE title_norm = ? LIMIT 25", tn); err == nil {
			for rs.Next() {
				var id int64
				if rs.Scan(&id) == nil {
					addID(id)
				}
			}
			rs.Close()
		}
		// B-Tree range prefix: title_norm >= "de ba " AND title_norm < "de ba!" (' ' is 0x20, '!' is 0x21)
		lo := tn + " "
		hi := tn + "!"
		if rs, err := db.QueryContext(ctx, "SELECT id FROM novels WHERE title_norm >= ? AND title_norm < ? LIMIT 40", lo, hi); err == nil {
			for rs.Next() {
				var id int64
				if rs.Scan(&id) == nil {
					addID(id)
				}
			}
			rs.Close()
		}
	}
	pinByTitleNorm(qNorm)
	if qNormY != qNorm {
		pinByTitleNorm(qNormY)
	}

	// 2. Pure FTS5 Posting-List Scan (NO `ORDER BY rank` so SQLite streams posting lists in <2ms
	// instead of scoring 200k docsize rows, and Stage 2a targets primary title/hanviet/author columns
	// BEFORE falling back to `search_extra` single-character VietPhrase meanings!).
	runFTS := func(matchExpr string, limit int) int {
		if matchExpr == "" || limit <= 0 {
			return 0
		}
		rs, err := db.QueryContext(ctx, "SELECT rowid FROM novels_fts WHERE novels_fts MATCH ? LIMIT ?", matchExpr, limit)
		if err != nil {
			return 0
		}
		added := 0
		for rs.Next() {
			var id int64
			if rs.Scan(&id) == nil && id > 0 {
				addID(id)
				added++
			}
		}
		rs.Close()
		return added
	}

	exactFTS := buildFTS5ExactQuery(rawQuery)
	cnt := 0
	if exactFTS != "" {
		// Stage 2a: Primary columns ONLY (title_norm, hanviet_norm, author_norm, original_title, original_author) -> ~1-3ms!
		cnt = runFTS("{title_norm hanviet_norm author_norm original_title original_author} : ("+exactFTS+")", 450)
		// Stage 2b: Include 6th column `search_extra` (multi-meaning VietPhrase & author aliases) ONLY when primary columns < 24 hits!
		if cnt < 24 {
			cnt += runFTS(exactFTS, 350)
		}
	}

	// 3. Only if exact token match found < 12 novels, expand last >=3-char token with prefix '*'
	if cnt < 12 {
		prefFTS := buildFTS5Query(rawQuery)
		if prefFTS != "" && prefFTS != exactFTS {
			cnt += runFTS("{title_norm hanviet_norm author_norm original_title original_author} : ("+prefFTS+")", 250)
			if cnt < 12 {
				cnt += runFTS(prefFTS, 200)
			}
		}
	}

	// 4. Zero-match Hán-Việt <-> VietPhrase synonym expansion rescue (e.g. legacy 4-col FTS or rare phrasing)
	if len(ids) == 0 {
		if rescueQ := buildSynonymRescueFTS5Query(rawQuery); rescueQ != "" && rescueQ != exactFTS {
			runFTS(rescueQ, 350)
		}
	}

	return ids, nil
}

