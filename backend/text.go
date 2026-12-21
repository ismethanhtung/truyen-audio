package main

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	utf "golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
	"os"
	"regexp"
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
					} else if c == '�' || (c >= 0xe000 && c <= 0xf8ff) {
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

type luatNhanRule struct {
	prefix []rune
	suffix []rune
	target string
}

var (
	reBraceChoice = regexp.MustCompile(`\{([^{}:]+):[^{}]*\}`)
	reBraceWrap   = regexp.MustCompile(`\{([^{}]+)\}`)
)

func cleanDictValue(v string) string {
	v = strings.TrimSpace(v)
	if i := strings.IndexAny(v, "/|"); i > 0 {
		v = v[:i]
	}
	v = reBraceChoice.ReplaceAllString(v, "$1")
	v = reBraceWrap.ReplaceAllString(v, "$1")
	v = strings.ReplaceAll(v, "☼", "")
	return strings.TrimSpace(v)
}

var (
	dictCountsMu sync.Mutex
	dictCounts   = map[string]int{}
)

var luatNhanRules = sync.OnceValue(func() []luatNhanRule {
	file, e := os.Open(dictRoot + "/LuatNhan.txt")
	if e != nil {
		return nil
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	head, _ := reader.Peek(2)
	if bytes.Equal(head, []byte{255, 254}) {
		reader = bufio.NewReader(transform.NewReader(reader, utf.UTF16(utf.LittleEndian, utf.UseBOM).NewDecoder()))
	}
	var rules []luatNhanRule
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok || !strings.Contains(k, "{0}") || !strings.Contains(v, "{0}") {
			continue
		}
		pre, suf, ok := strings.Cut(strings.TrimSpace(k), "{0}")
		if !ok || (pre == "" && suf == "") {
			continue
		}
		tv := strings.TrimSpace(v)
		if i := strings.IndexAny(tv, "/|"); i > 0 {
			tv = strings.TrimSpace(tv[:i])
		}
		if tv == "" || !strings.Contains(tv, "{0}") {
			continue
		}
		rules = append(rules, luatNhanRule{prefix: []rune(pre), suffix: []rune(suf), target: tv})
	}
	dictCountsMu.Lock()
	dictCounts["luat_nhan"] = len(rules)
	dictCountsMu.Unlock()
	return rules
})

var dictionary = sync.OnceValues(func() (map[string]string, error) {
	words := make(map[string]string, 800000)
	for _, name := range []string{"ChinesePhienAmWords", "VietPhrase", "Names"} {
		file, e := os.Open(dictRoot + "/" + name + ".txt")
		if e != nil {
			return nil, e
		}
		defer file.Close()
		reader := bufio.NewReader(file)
		head, _ := reader.Peek(2)
		if bytes.Equal(head, []byte{255, 254}) {
			reader = bufio.NewReader(transform.NewReader(reader, utf.UTF16(utf.LittleEndian, utf.UseBOM).NewDecoder()))
		}
		count := 0
		scanner := bufio.NewScanner(reader)
		for scanner.Scan() {
			k, v, ok := strings.Cut(strings.TrimSpace(scanner.Text()), "=")
			if !ok || k == "" || strings.HasPrefix(k, "#") {
				continue
			}
			k = strings.TrimSpace(k)
			cv := cleanDictValue(v)
			if k == "" || cv == "" {
				continue
			}
			words[k] = cv
			count++
		}
		if e := scanner.Err(); e != nil {
			return nil, e
		}
		dictCountsMu.Lock()
		dictCounts[name] = count
		dictCountsMu.Unlock()
	}
	_ = luatNhanRules()
	return words, nil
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
		updated_at BIGINT NOT NULL,
		UNIQUE KEY idx_dict_story_src (story_id, source_text),
		KEY idx_dict_story (story_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`)
	rows, err := db.QueryContext(ctx, "SELECT story_id, source_text, target_text FROM dict_overrides")
	if err != nil {
		return
	}
	defer rows.Close()
	g := map[string]string{}
	s := map[int]map[string]string{}
	for rows.Next() {
		var sid int
		var src, dst string
		if rows.Scan(&sid, &src, &dst) == nil && src != "" && dst != "" {
			if sid == 0 {
				g[src] = dst
			} else {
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

func matchRunesAt(runes []rune, pos int, pat []rune) bool {
	if len(pat) == 0 || pos+len(pat) > len(runes) {
		return false
	}
	for k, r := range pat {
		if runes[pos+k] != r {
			return false
		}
	}
	return true
}

func convert(text string) string {
	return convertWithStory(text, 0)
}

func convertWithStory(text string, storyID int) string {
	return convertDepth(text, storyID, 0)
}

func convertDepth(text string, storyID, depth int) string {
	if !hasHan(text) && !strings.ContainsAny(text, "：，。“”{") {
		return text
	}
	words, e := dictionary()
	if e != nil {
		return text
	}
	rules := luatNhanRules()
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
		if c >= 0x3400 {
			// 1. Check per-story & global hot-reload overrides first (highest priority)
			matched := false
			maxJ := min(i+16, len(runes))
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

			// 2. Check LuatNhan pattern inversion rules (prefix + {0} + suffix)
			if depth == 0 && len(rules) > 0 {
				for _, r := range rules {
					if len(r.prefix) > 0 && len(r.suffix) > 0 && matchRunesAt(runes, i, r.prefix) {
						startX := i + len(r.prefix)
						for xLen := 1; xLen <= 8 && startX+xLen+len(r.suffix) <= len(runes); xLen++ {
							if runes[startX+xLen-1] < 0x3400 {
								break
							}
							if matchRunesAt(runes, startX+xLen, r.suffix) {
								inner := strings.TrimSpace(convertDepth(string(runes[startX:startX+xLen]), storyID, 1))
								out.WriteString(strings.Replace(r.target, "{0}", inner, 1))
								out.WriteByte(' ')
								i = startX + xLen + len(r.suffix)
								matched = true
								break
							}
						}
						if matched {
							break
						}
					}
				}
			}
			if matched {
				continue
			}

			// 3. Base dictionary (Names + VietPhrase + ChinesePhienAmWords)
			for j := maxJ; j > i; j-- {
				// Smart context rules for 了 and 的 when falling back to single char
				if j == i+1 && (c == '了' || c == '的') {
					atClauseEnd := i+1 >= len(runes) || runes[i+1] < 0x3400 || punctuation[runes[i+1]] != ""
					if c == '了' {
						if atClauseEnd {
							out.WriteString("rồi ")
						}
						i++
						matched = true
						break
					}
					if c == '的' {
						if !atClauseEnd {
							out.WriteString("của ")
						}
						i++
						matched = true
						break
					}
				}
				if v, ok := words[string(runes[i:j])]; ok {
					out.WriteString(v)
					out.WriteByte(' ')
					i = j
					matched = true
					break
				}
			}
			if matched {
				continue
			}
		} else if i > 0 && runes[i-1] >= 0x3400 && (unicode.IsLetter(c) || unicode.IsDigit(c)) {
			// Ensure clean space between translated Chinese and following ASCII/digits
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

var numbered = regexp.MustCompile(`^第(\d+)章\s*(.*)$`)

func titleVI(title string) string {
	prefix := ""
	if m := numbered.FindStringSubmatch(title); m != nil {
		prefix = "Chương " + m[1]
		title = m[2]
		if title != "" {
			prefix += " — "
		}
	}
	special := map[string]string{"黄鸟": "Chim hoàng điểu", "背着一座银山": "Cõng cả một núi bạc", "离真死了": "Ly Chân đã chết", "人生梦复梦": "Đời người, mộng nối mộng", "人各梦魂中": "Mỗi người trong một giấc mộng"}
	if v := special[title]; v != "" {
		return prefix + v
	}
	return prefix + convert(title)
}
func translate(ctx context.Context, db *sql.DB, c object) (any, error) {
	var title, body, engine, version string
	err := db.QueryRowContext(ctx, `SELECT title,body,engine,version FROM translations WHERE chapter_id=? AND source_hash=? AND engine IN ('edited','ai','vietphrase') ORDER BY FIELD(engine,'edited','ai','vietphrase'),created_at DESC,version DESC LIMIT 1`, c["page"], c["source_hash"]).Scan(&title, &body, &engine, &version)
	if err == sql.ErrNoRows {
		words, e := dictionary()
		if e != nil {
			return nil, e
		}
		title = titleVI(str(c["title"]))
		body = convert(str(c["body"]))
		engine = "vietphrase"
		version = fmt.Sprintf("go-1-%d", len(words))
		_, err = db.ExecContext(ctx, "INSERT IGNORE INTO translations VALUES(?,?,?,?,?,?,?)", c["page"], c["source_hash"], engine, version, title, body, now())
	}
	c["title"] = title
	c["body"] = body
	c["engine"] = engine
	c["version"] = version
	return c, err
}
