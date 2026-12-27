package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// crawlPublicDomainProvider indexes 100% copyright-free (Public Domain / CC-BY-SA) classic literature
// from official open APIs: Project Gutenberg (Gutendex), Chinese Wikisource, and Vietnamese Wikisource.
func crawlPublicDomainProvider(
	ctx context.Context,
	db *sql.DB,
	providerID string,
	totalPages *int,
	totalAdded *int64,
	mark func(state, note string),
) bool {
	switch providerID {
	case "gutenberg":
		crawlGutenbergZH(ctx, db, totalPages, totalAdded, mark)
		return true
	case "zhwikisource":
		crawlWikisource(ctx, db, "zhwikisource", "zh.wikisource.org", []string{
			"Category:中国古典小说",
			"Category:明朝小说",
			"Category:清朝小说",
			"Category:民国小说",
			"Category:章回小说",
			"Category:武侠小说",
			"Category:神魔小说",
		}, false, totalPages, totalAdded, mark)
		return true
	case "viwikisource":
		crawlWikisource(ctx, db, "viwikisource", "vi.wikisource.org", []string{
			"Thể_loại:Tiểu_thuyết",
			"Thể_loại:Truyện_ngắn",
			"Thể_loại:Truyện_thơ_Nôm",
			"Thể_loại:Văn_học_Việt_Nam",
		}, true, totalPages, totalAdded, mark)
		return true
	default:
		return false
	}
}

func fetchJSON(ctx context.Context, rawURL string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "ThongThaPublicDomainIndexer/1.0 (+https://thongtha.vn/ban-quyen)")
	req.Header.Set("Accept", "application/json")
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	return json.Unmarshal(body, dst)
}

func crawlGutenbergZH(ctx context.Context, db *sql.DB, totalPages *int, totalAdded *int64, mark func(state, note string)) {
	type gutAuthor struct {
		Name string `json:"name"`
	}
	type gutBook struct {
		ID            int         `json:"id"`
		Title         string      `json:"title"`
		Authors       []gutAuthor `json:"authors"`
		DownloadCount int64       `json:"download_count"`
	}
	type gutResp struct {
		Next    string    `json:"next"`
		Results []gutBook `json:"results"`
	}

	progress := ctx.Value(crawlKey{}).(*crawlProgress)
	if progress.Shard == 1 {
		return
	}
	nextURL := "https://gutendex.com/books/?languages=zh"
	if progress.Cursor != "" {
		nextURL = progress.Cursor
	}
	for page := progress.Page; nextURL != ""; page++ {
		if ctx.Err() != nil {
			return
		}
		var payload gutResp
		if err := fetchJSON(ctx, nextURL, &payload); err != nil {
			ctx.Value(crawlKey{}).(*crawlProgress).Failure = err.Error()
			return
		}
		if len(payload.Results) == 0 {
			ctx.Value(crawlKey{}).(*crawlProgress).Failure = "Gutendex trả danh sách rỗng"
			return
		}
		entries := make([]catalogEntry, 0, len(payload.Results))
		for _, b := range payload.Results {
			title := TradToSimp(strings.TrimSpace(b.Title))
			if title == "" {
				continue
			}
			author := ""
			if len(b.Authors) > 0 {
				author = TradToSimp(strings.TrimSpace(b.Authors[0].Name))
			}
			entries = append(entries, catalogEntry{
				SourceID:       fmt.Sprintf("gutenberg_%d", b.ID),
				Provider:       "gutenberg",
				Number:         int64(b.ID),
				Section:        "wenxue",
				OriginalTitle:  title,
				OriginalAuthor: author,
				Status:         "Hoàn thành",
				SourceStatus:   "Public Domain",
				SourceURL:      fmt.Sprintf("https://www.gutenberg.org/ebooks/%d", b.ID),
				SourceViews:    b.DownloadCount,
			})
		}
		added, _, err := fastBatchUpsertEntries(ctx, db, entries)
		if err != nil {
			ctx.Value(crawlKey{}).(*crawlProgress).Failure = err.Error()
			return
		}
		*totalPages++
		*totalAdded += added
		mark("running", fmt.Sprintf("Gutenberg (Public Domain) trang %d · +%d tác phẩm kinh điển", page, *totalAdded))
		nextURL = payload.Next
		if nextURL != "" && !strings.HasPrefix(nextURL, "https://gutendex.com/books/") {
			progress.Failure = "URL phân trang Gutendex không hợp lệ"
			return
		}
		progress.Cursor = nextURL
		if nextURL == "" {
			progress.Shard = 1
		}
		progress.Pages, progress.Written, progress.Page = *totalPages, *totalAdded, page+1
		if err := progress.save(ctx, db); err != nil {
			progress.Failure = err.Error()
			return
		}
		if wait(ctx, 400*time.Millisecond) != nil {
			return
		}
	}
}

func crawlWikisource(
	ctx context.Context,
	db *sql.DB,
	providerID, host string,
	categories []string,
	isVietnamese bool,
	totalPages *int,
	totalAdded *int64,
	mark func(state, note string),
) {
	type cmItem struct {
		PageID int64  `json:"pageid"`
		NS     int    `json:"ns"`
		Title  string `json:"title"`
	}
	type mwResp struct {
		Continue struct {
			CMContinue string `json:"cmcontinue"`
		} `json:"continue"`
		Query struct {
			CategoryMembers []cmItem `json:"categorymembers"`
		} `json:"query"`
	}

	seen := map[int64]bool{}
	progress := ctx.Value(crawlKey{}).(*crawlProgress)
	for catIndex, cat := range categories {
		if catIndex < progress.Shard {
			continue
		}
		if ctx.Err() != nil {
			return
		}
		cmContinue := progress.Cursor
		for page := progress.Page; ; page++ {
			if ctx.Err() != nil {
				return
			}
			u := fmt.Sprintf("https://%s/w/api.php?action=query&list=categorymembers&cmtitle=%s&cmnamespace=0&cmlimit=200&format=json",
				host, url.QueryEscape(cat))
			if cmContinue != "" {
				u += "&cmcontinue=" + url.QueryEscape(cmContinue)
			}
			var payload mwResp
			if err := fetchJSON(ctx, u, &payload); err != nil {
				ctx.Value(crawlKey{}).(*crawlProgress).Failure = err.Error()
				return
			}
			if payload.Query.CategoryMembers == nil {
				progress.Failure = host + " API thiếu categorymembers"
				return
			}
			entries := make([]catalogEntry, 0, len(payload.Query.CategoryMembers))
			for _, m := range payload.Query.CategoryMembers {
				if m.NS != 0 || seen[m.PageID] || strings.Contains(m.Title, "/") {
					continue
				}
				seen[m.PageID] = true
				rawTitle := strings.TrimSpace(m.Title)
				if rawTitle == "" {
					continue
				}
				entry := catalogEntry{
					SourceID:       fmt.Sprintf("%s_%d", providerID, m.PageID),
					Provider:       providerID,
					Number:         m.PageID,
					Section:        "wenxue",
					OriginalTitle:  rawTitle,
					OriginalAuthor: "Kinh điển (Public Domain)",
					Status:         "Hoàn thành",
					SourceStatus:   "Public Domain",
					SourceURL:      fmt.Sprintf("https://%s/wiki/%s", host, url.PathEscape(strings.ReplaceAll(rawTitle, " ", "_"))),
				}
				if isVietnamese {
					entry.Title = rawTitle
					entry.Author = "Văn học kinh điển VN"
				} else {
					entry.OriginalTitle = TradToSimp(rawTitle)
				}
				entries = append(entries, entry)
			}
			if len(entries) > 0 {
				added, _, err := fastBatchUpsertEntries(ctx, db, entries)
				if err != nil {
					ctx.Value(crawlKey{}).(*crawlProgress).Failure = err.Error()
					return
				}
				*totalPages++
				*totalAdded += added
				mark("running", fmt.Sprintf("%s [%s] trang %d · +%d tác phẩm miễn bản quyền", host, cat, page, *totalAdded))
			}
			cmContinue = payload.Continue.CMContinue
			progress.Cursor = cmContinue
			progress.Pages, progress.Written, progress.Page = *totalPages, *totalAdded, page+1
			if cmContinue == "" {
				progress.Shard = catIndex + 1
				progress.Page = 1
			}
			if err := progress.save(ctx, db); err != nil {
				progress.Failure = err.Error()
				return
			}
			if cmContinue == "" {
				break
			}
			if wait(ctx, 350*time.Millisecond) != nil {
				return
			}
		}
	}
}
