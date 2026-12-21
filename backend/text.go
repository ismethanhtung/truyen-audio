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
		scanner := bufio.NewScanner(reader)
		for scanner.Scan() {
			k, v, ok := strings.Cut(strings.TrimSpace(scanner.Text()), "=")
			if !ok || k == "" || strings.HasPrefix(k, "#") {
				continue
			}
			if i := strings.IndexAny(v, "/|"); i > 0 {
				v = v[:i]
			}
			words[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
		if e := scanner.Err(); e != nil {
			return nil, e
		}
	}
	return words, nil
})
var punctuation = map[rune]string{'，': ", ", '。': ". ", '！': "! ", '？': "? ", '：': ": ", '；': "; ", '“': " “", '”': "” ", '‘': " ‘", '’': "’ ", '（': " (", '）': ") ", '《': "《", '》': "》", '、': ", ", '　': " "}
var spaces = regexp.MustCompile(`[ \t]+`)
var before = regexp.MustCompile(` +([,.!?…;:)\]”’》])`)
var after = regexp.MustCompile(`([(\[“‘《]) +`)
var lines = regexp.MustCompile(` *\r?\n *`)

func convert(text string) string {
	if !hasHan(text) && !strings.ContainsAny(text, "：，。“”") {
		return text
	}
	words, e := dictionary()
	if e != nil {
		return text
	}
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
			found := false
			for j := min(i+16, len(runes)); j > i; j-- {
				if v, ok := words[string(runes[i:j])]; ok {
					out.WriteString(v)
					out.WriteByte(' ')
					i = j
					found = true
					break
				}
			}
			if found {
				continue
			}
		}
		out.WriteRune(c)
		i++
	}
	result := lines.ReplaceAllString(spaces.ReplaceAllString(out.String(), " "), "\n")
	result = before.ReplaceAllString(after.ReplaceAllString(result, "$1"), "$1")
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
