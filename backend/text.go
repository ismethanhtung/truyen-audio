package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	utf "golang.org/x/text/encoding/unicode"
	"golang.org/x/text/unicode/norm"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

func str(v any) string             { s, _ := v.(string); return s }
func cut(s string, n int) string   { r := []rune(s); return string(r[:min(n, len(r))]) }
func clean(s string, n int) string { return cut(norm.NFC.String(strings.TrimSpace(s)), n) }

func decode(b []byte, enc string) (string, string, error) {
	if enc == "" || enc == "auto" {
		switch {
		case bytes.HasPrefix(b, []byte{255, 254}):
			enc = "utf-16le"
		case bytes.HasPrefix(b, []byte{254, 255}):
			enc = "utf-16be"
		case utf8.Valid(b):
			enc = "utf-8"
		default:
			enc = "gb18030"
			best := -1 << 30
			for _, name := range []string{"gb18030", "big5"} {
				text, _, _ := decode(b[:min(65536, len(b))], name)
				score := 0
				for _, c := range text {
					if strings.ContainsRune("的了一是在不有我他这這个個为為人来來说說你她上也就到第章天地中下大小之书書道年时時", c) {
						score++
					} else if c == '\ufffd' || (c >= 0xe000 && c <= 0xf8ff) {
						score -= 5
					}
				}
				if score > best {
					enc = name
					best = score
				}
			}
		}
	}
	var codec encoding.Encoding
	switch enc {
	case "utf-8":
	case "utf-16le":
		codec = utf.UTF16(utf.LittleEndian, utf.UseBOM)
	case "utf-16be":
		codec = utf.UTF16(utf.BigEndian, utf.UseBOM)
	case "gb18030", "gbk":
		codec = simplifiedchinese.GB18030
	case "big5":
		codec = traditionalchinese.Big5
	default:
		return "", "", errors.New("Bảng mã không hợp lệ")
	}
	if codec != nil {
		var err error
		b, err = codec.NewDecoder().Bytes(b)
		if err != nil {
			return "", enc, err
		}
	}
	text := strings.ReplaceAll(strings.TrimPrefix(string(b), "\ufeff"), "\x00", "")
	if !utf8.ValidString(text) || strings.TrimSpace(text) == "" {
		return text, enc, errors.New("Tệp trống hoặc sai bảng mã")
	}
	if bad := strings.Count(text, "\ufffd"); bad > 0 && bad*100 > utf8.RuneCountInString(text) {
		return text, enc, errors.New("Tệp có quá nhiều ký tự lỗi bảng mã")
	}
	return text, enc, nil
}

var dictRoot = "dict"

var (
	reBraceChoice = regexp.MustCompile(`\{([^{}:]+):[^{}]*\}`)
	reBraceWrap   = regexp.MustCompile(`\{([^{}]+)\}`)
)

// dictEntry stores byte offsets into a single contiguous buffer (12 bytes/entry, zero GC pointers).
type dictEntry struct {
	kOff uint32
	vOff uint32
	kLen uint16
	vLen uint16
}

type flatDict struct {
	data      []byte
	entries   []dictEntry
	blacklist []string
	hanviet   map[rune]string
}

func (d *flatDict) Len() int {
	if d == nil {
		return 0
	}
	return len(d.entries)
}

func (d *flatDict) lookupRaw(key string) (string, bool) {
	if d == nil || len(d.entries) == 0 {
		return "", false
	}
	kb := []byte(key)
	n := len(d.entries)
	idx := sort.Search(n, func(i int) bool {
		e := d.entries[i]
		return bytes.Compare(d.data[e.kOff:e.kOff+uint32(e.kLen)], kb) >= 0
	})
	if idx < n {
		e := d.entries[idx]
		if bytes.Equal(d.data[e.kOff:e.kOff+uint32(e.kLen)], kb) {
			if e.vLen == 0 {
				return "", true
			}
			return string(d.data[e.vOff : e.vOff+uint32(e.vLen)]), true
		}
	}
	return "", false
}

func (d *flatDict) Lookup(key string) (string, bool) {
	raw, ok := d.lookupRaw(key)
	if !ok {
		return "", false
	}
	if i := strings.IndexByte(raw, '/'); i >= 0 {
		return raw[:i], true
	}
	return raw, true
}

func (d *flatDict) LookupAll(key string) []string {
	raw, ok := d.lookupRaw(key)
	if !ok || raw == "" {
		return nil
	}
	return strings.Split(raw, "/")
}

func (d *flatDict) HanViet(zh string) (string, string) {
	if d == nil || len(d.hanviet) == 0 {
		return "", ""
	}
	var parts []string
	for _, r := range zh {
		if v, ok := d.hanviet[r]; ok && v != "" {
			parts = append(parts, v)
		}
	}
	lower := strings.Join(parts, " ")
	if lower == "" {
		return "", ""
	}
	return lower, capitalize(lower)
}

var dictionary = sync.OnceValues(func() (*flatDict, error) {
	root := dictRoot
	raw, err := os.ReadFile(root + "/bundle.tsv")
	if err != nil && root == "dict" {
		if altRaw, altErr := os.ReadFile("../dict/bundle.tsv"); altErr == nil {
			root = "../dict"
			raw, err = altRaw, nil
		}
	}
	if err != nil {
		return nil, err
	}
	lineCount := bytes.Count(raw, []byte{'\n'}) + 1
	entries := make([]dictEntry, 0, lineCount)
	pos := 0
	for pos < len(raw) {
		nl := bytes.IndexByte(raw[pos:], '\n')
		var lineEnd int
		if nl < 0 {
			lineEnd = len(raw)
		} else {
			lineEnd = pos + nl
		}
		end := lineEnd
		if end > pos && raw[end-1] == '\r' {
			end--
		}
		if tab := bytes.IndexByte(raw[pos:end], '\t'); tab > 0 {
			kLen := tab
			vStart := pos + tab + 1
			vLen := end - vStart
			if kLen <= 65535 && vLen <= 65535 {
				entries = append(entries, dictEntry{
					kOff: uint32(pos),
					vOff: uint32(vStart),
					kLen: uint16(kLen),
					vLen: uint16(vLen),
				})
			}
		}
		pos = lineEnd + 1
	}

	var bl []string
	if bRaw, bErr := os.ReadFile(root + "/Blacklist.txt"); bErr == nil {
		for _, line := range strings.Split(strings.ReplaceAll(string(bRaw), "\r\n", "\n"), "\n") {
			t := strings.TrimSpace(line)
			if t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, "BLACKLIST") {
				continue
			}
			bl = append(bl, t)
		}
	}
	hv := make(map[rune]string, 17000)
	if hRaw, hErr := os.ReadFile(root + "/HanViet.txt"); hErr == nil {
		for _, line := range strings.Split(strings.ReplaceAll(string(hRaw), "\r\n", "\n"), "\n") {
			k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
			if !ok || k == "" || v == "" {
				continue
			}
			rs := []rune(strings.TrimSpace(k))
			if len(rs) == 1 {
				if idx := strings.IndexAny(v, "/|"); idx > 0 {
					v = v[:idx]
				}
				hv[rs[0]] = strings.TrimSpace(v)
			}
		}
	}
	return &flatDict{data: raw, entries: entries, blacklist: bl, hanviet: hv}, nil
})

var (
	dictOverridesMu sync.RWMutex
	globalOverrides = map[string]string{}
	storyOverrides  = map[int]map[string]string{}
)

func loadDictOverrides(ctx context.Context, db *sql.DB) {
	if db == nil {
		return
	}
	_, _ = db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS dict_overrides (
		id INT AUTO_INCREMENT PRIMARY KEY,
		story_id INT NOT NULL DEFAULT 0,
		source_text VARCHAR(160) NOT NULL,
		target_text VARCHAR(240) NOT NULL,
		kind VARCHAR(16) NOT NULL DEFAULT 'name',
		enabled TINYINT NOT NULL DEFAULT 1,
		updated_at BIGINT NOT NULL,
		UNIQUE KEY idx_dict_story_src (story_id, source_text),
		KEY idx_dict_story (story_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`)
	_, _ = db.ExecContext(ctx, "ALTER TABLE dict_overrides ADD COLUMN enabled TINYINT NOT NULL DEFAULT 1 AFTER kind")

	rows, err := db.QueryContext(ctx, "SELECT story_id, source_text, target_text, enabled FROM dict_overrides WHERE story_id >= 0")
	if err != nil {
		return
	}
	defer rows.Close()
	g := map[string]string{}
	s := map[int]map[string]string{}
	for rows.Next() {
		var sid, enabled int
		var src, dst string
		if rows.Scan(&sid, &src, &dst, &enabled) == nil && enabled != 0 && src != "" && dst != "" {
			if sid == 0 {
				g[src] = dst
			} else if sid > 0 {
				if s[sid] == nil {
					s[sid] = map[string]string{}
				}
				s[sid][src] = dst
			}
		}
	}
	dictOverridesMu.Lock()
	globalOverrides = g
	storyOverrides = s
	dictOverridesMu.Unlock()
}

var punctuation = map[rune]string{'，': ", ", '。': ". ", '！': "! ", '？': "? ", '：': ": ", '；': "; ", '“': " “", '”': "” ", '‘': " ‘", '’': "’ ", '（': " (", '）': ") ", '《': "《", '》': "》", '、': ", ", '　': " "}
var spaces = regexp.MustCompile(`[ \t]+`)
var before = regexp.MustCompile(` +([,.!?…;:)\]”’》])`)
var after = regexp.MustCompile(`([(\[“‘《]) +`)
var lines = regexp.MustCompile(` *\r?\n *`)
var reDigitLetter = regexp.MustCompile(`(\d)([A-Za-zÀ-ỹ])`)
var reLetterDigit = regexp.MustCompile(`([À-ỹ])(\d)`)

func convert(text string) string {
	return convertWithStory(text, 0)
}

// convertAuthor translates Chinese author pen names properly:
// uses custom overrides first, then Hán-Việt Title Case for pure Han pen names (e.g. 耳根 -> Nhĩ Căn),
// falling back to VietPhrase for mixed/long names.
func convertAuthor(raw string, storyID int) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "Đang cập nhật"
	}
	if !hasHan(raw) {
		return raw
	}
	dictOverridesMu.RLock()
	if storyID > 0 && storyOverrides[storyID] != nil {
		if v, ok := storyOverrides[storyID][raw]; ok && v != "" {
			dictOverridesMu.RUnlock()
			return v
		}
	}
	if v, ok := globalOverrides[raw]; ok && v != "" {
		dictOverridesMu.RUnlock()
		return v
	}
	dictOverridesMu.RUnlock()

	runes := []rune(raw)
	allHan := len(runes) >= 2 && len(runes) <= 6
	if allHan {
		for _, r := range runes {
			if !unicode.Is(unicode.Han, r) {
				allHan = false
				break
			}
		}
	}
	if allHan {
		if dict, err := dictionary(); err == nil {
			if _, hvTitle := dict.HanViet(raw); hvTitle != "" {
				return hvTitle
			}
		}
	}
	return capitalize(convertWithStory(raw, storyID))
}

func convertWithStory(text string, storyID int) string {
	if !hasHan(text) && !strings.ContainsAny(text, "：，。“”{") {
		return text
	}
	dict, e := dictionary()
	if e != nil {
		return text
	}
	// Apply Blacklist.txt removals before matching
	for _, b := range dict.blacklist {
		if strings.Contains(text, b) {
			text = strings.ReplaceAll(text, b, "")
		}
	}

	dictOverridesMu.RLock()
	gOv := globalOverrides
	var sOv map[string]string
	if storyID > 0 {
		sOv = storyOverrides[storyID]
	}
	dictOverridesMu.RUnlock()

	runes := []rune(text)
	var out strings.Builder
	for i := 0; i < len(runes); {
		c := runes[i]
		if v, ok := punctuation[c]; ok {
			out.WriteString(v)
			i++
			continue
		}
		if c >= 0x3400 || unicode.IsDigit(c) {
			matched := false
			maxJ := min(i+16, len(runes))

			// 1. Per-story & global custom overrides (highest priority)
			if len(sOv) > 0 {
				for j := maxJ; j > i; j-- {
					if v, ok := sOv[string(runes[i:j])]; ok {
						out.WriteString(v)
						out.WriteByte(' ')
						i = j
						matched = true
						break
					}
				}
			}
			if matched {
				continue
			}
			if len(gOv) > 0 {
				for j := maxJ; j > i; j-- {
					if v, ok := gOv[string(runes[i:j])]; ok {
						out.WriteString(v)
						out.WriteByte(' ')
						i = j
						matched = true
						break
					}
				}
			}
			if matched {
				continue
			}

			// 2. Merged vietphrase.zxc.io.vn dictionary (Names > Pronouns > Chapter > Number > VP1-3 > HanViet)
			// For digits, only match multi-rune entries (e.g. "1000万") so plain numbers stay untouched.
			minJ := i
			if unicode.IsDigit(c) {
				minJ = i + 1
			}
			for j := maxJ; j > minJ; j-- {
				if v, ok := dict.Lookup(string(runes[i:j])); ok {
					if v != "" {
						out.WriteString(v)
						out.WriteByte(' ')
					}
					i = j
					matched = true
					break
				}
			}
			if matched {
				continue
			}
		} else if i > 0 && runes[i-1] >= 0x3400 && (unicode.IsLetter(c) || unicode.IsDigit(c)) {
			out.WriteByte(' ')
		}
		out.WriteRune(c)
		if i+1 < len(runes) && runes[i+1] >= 0x3400 && (unicode.IsLetter(c) || unicode.IsDigit(c)) {
			out.WriteByte(' ')
		}
		i++
	}
	result := lines.ReplaceAllString(spaces.ReplaceAllString(out.String(), " "), "\n")
	result = reBraceChoice.ReplaceAllString(result, "$1")
	result = before.ReplaceAllString(after.ReplaceAllString(result, "$1"), "$1")
	result = reDigitLetter.ReplaceAllString(result, "$1 $2")
	result = reLetterDigit.ReplaceAllString(result, "$1 $2")
	upper := true
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune("\n.!?…“‘", r) {
			upper = true
		} else if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if upper {
				r = unicode.ToUpper(r)
			}
			upper = false
		}
		return r
	}, strings.TrimSpace(result))
}

var numbered = regexp.MustCompile(`^第\s*([0-9零〇一二两兩三四五六七八九十百千万萬]+)\s*[章回节節卷]\s*[:：\-—·.]*\s*(.*)$`)

func parseChapterNum(s string) int {
	if n := number(s); n > 0 {
		return n
	}
	digits := map[rune]int{
		'零': 0, '〇': 0, '一': 1, '二': 2, '两': 2, '兩': 2,
		'三': 3, '四': 4, '五': 5, '六': 6, '七': 7, '八': 8, '九': 9,
	}
	units := map[rune]int{'十': 10, '百': 100, '千': 1000, '万': 10000, '萬': 10000}
	total, section, num := 0, 0, 0
	for _, r := range s {
		if d, ok := digits[r]; ok {
			num = d
		} else if u, ok := units[r]; ok {
			if u == 10000 {
				section = (section + num) * u
				total += section
				section, num = 0, 0
			} else {
				if num == 0 {
					num = 1
				}
				section += num * u
				num = 0
			}
		}
	}
	return total + section + num
}

func titleVI(title string) string {
	return titleVIWithStory(title, 0)
}

func titleVIWithStory(title string, storyID int) string {
	title = strings.TrimSpace(title)
	prefix := ""
	if m := numbered.FindStringSubmatch(title); m != nil {
		if n := parseChapterNum(m[1]); n > 0 {
			prefix = fmt.Sprintf("Chương %d", n)
		} else {
			prefix = "Chương " + m[1]
		}
		title = strings.TrimSpace(m[2])
		if title != "" {
			prefix += ": "
		}
	}
	special := map[string]string{"黄鸟": "Chim hoàng điểu", "背着一座银山": "Cõng cả một núi bạc", "离真死了": "Ly Chân đã chết", "人生梦复梦": "Đời người, mộng nối mộng", "人各梦魂中": "Mỗi người trong một giấc mộng"}
	if v := special[title]; v != "" {
		return prefix + v
	}
	if title == "" {
		return prefix
	}
	return prefix + convertWithStory(title, storyID)
}

func translate(ctx context.Context, db *sql.DB, storyID int, c object) (any, error) {
	// Respect human-edited or AI-polished translations if present in DB;
	// otherwise translate live from raw Chinese (~1ms) so dictionary updates take effect immediately.
	var title, body, engine, version string
	err := db.QueryRowContext(ctx, `SELECT title,body,engine,version FROM translations WHERE chapter_id=? AND source_hash=? AND engine IN ('edited','ai') ORDER BY FIELD(engine,'edited','ai'),created_at DESC,version DESC LIMIT 1`, c["page"], c["source_hash"]).Scan(&title, &body, &engine, &version)
	if err == sql.ErrNoRows {
		dict, e := dictionary()
		if e != nil {
			return nil, e
		}
		title = titleVIWithStory(str(c["title"]), storyID)
		body = convertWithStory(str(c["body"]), storyID)
		engine = "vietphrase"
		version = fmt.Sprintf("live-%d", dict.Len())
		err = nil
	}
	c["title"] = title
	c["body"] = body
	c["engine"] = engine
	c["version"] = version
	return c, err
}

func capFirstRune(s string) string {
	rs := []rune(s)
	for i, r := range rs {
		if unicode.IsLetter(r) {
			rs[i] = unicode.ToUpper(r)
			return string(rs)
		}
	}
	return s
}

// tokenizeWithStory returns aligned [vi, zh] token pairs per paragraph for interactive word lookup.
func tokenizeWithStory(text string, storyID int) [][][2]string {
	dict, e := dictionary()
	if e != nil {
		return nil
	}
	for _, b := range dict.blacklist {
		if strings.Contains(text, b) {
			text = strings.ReplaceAll(text, b, "")
		}
	}
	dictOverridesMu.RLock()
	gOv := globalOverrides
	var sOv map[string]string
	if storyID > 0 {
		sOv = storyOverrides[storyID]
	}
	dictOverridesMu.RUnlock()

	rawParas := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var paragraphs [][][2]string
	for _, p := range rawParas {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		runes := []rune(p)
		var toks [][2]string
		upper := true
		for i := 0; i < len(runes); {
			c := runes[i]
			if v, ok := punctuation[c]; ok {
				toks = append(toks, [2]string{strings.TrimSpace(v), ""})
				if strings.ContainsRune(".!?…“‘", []rune(strings.TrimSpace(v))[0]) {
					upper = true
				}
				i++
				continue
			}
			if c >= 0x3400 || unicode.IsDigit(c) {
				matched := false
				maxJ := min(i+16, len(runes))
				if len(sOv) > 0 {
					for j := maxJ; j > i; j-- {
						src := string(runes[i:j])
						if v, ok := sOv[src]; ok {
							if upper {
								v = capFirstRune(v)
								upper = false
							}
							toks = append(toks, [2]string{v, src})
							i = j
							matched = true
							break
						}
					}
				}
				if matched {
					continue
				}
				if len(gOv) > 0 {
					for j := maxJ; j > i; j-- {
						src := string(runes[i:j])
						if v, ok := gOv[src]; ok {
							if upper {
								v = capFirstRune(v)
								upper = false
							}
							toks = append(toks, [2]string{v, src})
							i = j
							matched = true
							break
						}
					}
				}
				if matched {
					continue
				}
				minJ := i
				if unicode.IsDigit(c) {
					minJ = i + 1
				}
				for j := maxJ; j > minJ; j-- {
					src := string(runes[i:j])
					if v, ok := dict.Lookup(src); ok {
						if v != "" {
							if upper {
								v = capFirstRune(v)
								upper = false
							}
							toks = append(toks, [2]string{v, src})
						}
						i = j
						matched = true
						break
					}
				}
				if matched {
					continue
				}
			}
			// Consume contiguous non-Han ASCII/punctuation chunk
			start := i
			i++
			for i < len(runes) && runes[i] < 0x3400 && punctuation[runes[i]] == "" {
				i++
			}
			chunk := strings.TrimSpace(string(runes[start:i]))
			if chunk != "" {
				if upper {
					chunk = capFirstRune(chunk)
					upper = false
				}
				if strings.ContainsAny(chunk, ".!?…") {
					upper = true
				}
				toks = append(toks, [2]string{chunk, ""})
			}
		}
		if len(toks) > 0 {
			paragraphs = append(paragraphs, toks)
		}
	}
	return paragraphs
}

func lookupWord(zh string, storyID int) object {
	zh = strings.TrimSpace(zh)
	if zh == "" {
		return object{"zh": "", "hv": "", "HV": "", "meanings": []string{}, "override": ""}
	}
	dict, _ := dictionary()
	hv, hvTitle := dict.HanViet(zh)
	meanings := dict.LookupAll(zh)
	if meanings == nil {
		meanings = []string{}
	}
	// Also include live converted phrase if multi-word combination has no single exact entry
	if len(meanings) == 0 {
		if conv := strings.TrimSpace(convertWithStory(zh, storyID)); conv != "" {
			meanings = []string{conv}
		}
	}
	dictOverridesMu.RLock()
	ov := ""
	ovScope := ""
	if storyID > 0 && storyOverrides[storyID] != nil {
		if v, ok := storyOverrides[storyID][zh]; ok {
			ov = v
			ovScope = "story"
		}
	}
	if ov == "" {
		if v, ok := globalOverrides[zh]; ok {
			ov = v
			ovScope = "global"
		}
	}
	dictOverridesMu.RUnlock()
	return object{
		"zh":             zh,
		"hv":             hv,
		"HV":             hvTitle,
		"meanings":       meanings,
		"override":       ov,
		"override_scope": ovScope,
	}
}
