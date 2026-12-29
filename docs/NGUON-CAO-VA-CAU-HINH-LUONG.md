# Đo tốc độ và đối soát dữ kiện từng nguồn trên EC2

> Tài liệu ghi nhận kết quả kiểm chứng thực tế trên EC2 (`t4g.small` Singapore, SQLite WAL + FTS5) để đối chiếu với nhật ký chạy mới sau mỗi lần nguồn đổi cấu trúc hoặc tốc độ phản hồi.

## 1. Mức đồng thời tham chiếu theo nguồn

| Nguồn | Domain | Số luồng | Lý do cấu hình | Ghi chú tình trạng EC2 |
|---|---|---:|---|---|
| **CZBooks** | `czbooks.net` | **16** | Cloudflare SIN phản hồi `0,25s/trang` · đo tải thực tế trên EC2 đạt đỉnh ở **16 luồng** (`26–27 req/s`, 0 lỗi, bão hòa ở 20); **15 chuyên mục thật** (bổ sung `lishi` lưu kho chặn `junshi`, sửa `wangyou`=Khoa huyễn, bỏ `normal` BXH) + **15 tab `/finish` Hoàn thành** | ~431.000 bộ (5.988 trang chính × 72 + 1.449 trang `/finish` nâng trạng thái ~104k Hoàn thành) |
| **Biquge365** | `www.biquge365.net` | **12** | Cloudflare SIN phản hồi `0,27–0,43s/trang` · đo thực tế chịu tốt 16 luồng (`19,7 req/s`, 0 lỗi), đặt **12 luồng** an toàn; **8 chuyên mục `/sort/1..8/`** (`sort/7` lưu kho chặn `junshi`) + **8 mục Hoàn thành `/full/1..8/`**; chỉ phân tích `ul.gengxin` (loại 31 bộ sidebar trùng) | ~251.300 bộ (`10.472` trang × 24 bộ thật/trang; đủ tên không cắt ngắn, tác giả, số chương, ngày; có `biquge365Provider` & Smart Delta Sync) |
| **Sto55** | `sto55.com` | **8** | Cloudflare SIN cực nhanh (`12/12` trong `0,13s` = `89,8 req/s`); đặt **8 luồng** an toàn; **9 chuyên mục thật `class_1..9`** (`class_4` lưu kho chặn `junshi`) + **`/full_`** (694 trang nâng chuẩn Hoàn thành) | ~65.790 bộ Phồn→Giản (`2.193` + `694` trang × 30 bộ; đủ tác giả, số chữ thật, số chương, `cover_url` theo quy luật; `sto55Provider` lọc sạch watermark emoji & Smart Delta Sync) |
| **Ihuaben** | `www.ihuaben.com` | **6** | Chính chủ 100% miễn phí (không trùng kho Biquge/CZBooks); đo tải `8/8` trong `0,62s` (`12,9 req/s`) → đặt **6 luồng** an toàn; **35 chuyên mục/thẻ sạch + 12 trục `/createtime` Mới nhất** (`maxPages=175`); chặn cứng thẻ `耽美`/`双男主`/`BL`/`官场`, tự đưa thẻ `历史`/`军事` vào `junshi` | ~115.000+ bộ chính chủ miễn phí (đủ tác giả, `cover_url` HD `piccn.ihuaben.com`, `source_views`; `ihuabenProvider` lấy trọn mục lục từ `/list/{id}.html` & lọc số bình luận `i.num` trong `#contentsource`) |
| **Zongheng (Miễn phí)** | `book.zongheng.com` | **4** | Chính chủ miễn phí 100% (`v0 = 免费小说`, Nam `b0` 217 trang + Hoa Ngữ Nữ `b1` 84 trang × 50 bộ/trang); đo EC2 `6/6` trong `1,28s` → 4 luồng quét xong trong ~90 giây; lọc thể loại `junshi`/`guanchang`/`danmei` từng thẻ | ~15.050 bộ miễn phí chính chủ (đủ tác giả, thể loại, trạng thái, ngày, số chương, `cover_url`; `zonghengProvider` đọc miễn phí & chặn cứng VIP `errVIPChapter`) |
| **HJWZW** | `tw.hjwzw.com` | **4** | 12 chuyên mục kinh điển Phồn→Giản (~1.303 trang × 12 bộ; `歷史`/`軍事` lưu kho chặn `junshi`) + `/List/全本` nâng trạng thái Hoàn thành; chỉ đọc `.list-book-name` (bỏ `.list-book-same`); origin nginx `~1,08s/trang` → 4 luồng | ~15.636 bộ kinh điển (~99% hoàn thành; có `hjwzwProvider` Phồn→Giản & Smart Delta Sync) |
| **Shucang** | `www.shucang.cc` | **2** | Cloudflare SIN; 10 luồng dính rate-limit 403 sau ~20 lát → đặt **2 luồng** chạy sạch 0 lỗi; `/library/` khóa trang 1 → dùng **320 lát cắt** (`10` bảng xếp hạng × `16` mục × `2` trạng thái; mục 4 `历史军事` lưu kho chặn `junshi`) | ~4.500–5.500 bộ hot/mới nhất (đủ tác giả, `cover_url`, ngày, số chương; `shucangProvider` bỏ `<dt>` đầu đảo ngược, tự động ghép chương nhiều trang `_2.html` & lọc 3 mẫu quảng cáo) |
| **UUkanshu** | `uukanshu.cc` | **4** | Sửa đủ **10 mục thật `class_1..10`** (`class_4` lưu kho chặn `junshi`, sửa lỗi đảo `5`/`6` & gán sai `7`/`8`, bổ sung `9`/`10`) + `/quanben/` (nâng trạng thái Hoàn thành) | ~27.016 bộ (`25.113` công khai + `1.903` `class_4` lưu kho chặn, 906 + 282 trang) |
| **TRXS** | `www.trxs.cc` | **4** | Hạ từ 10 → 4 luồng an toàn Cloudflare; `/tongren/` (295 trang · 5.887 bộ) + `/tags-150` (55 trang · 1.096 Hoàn thành) | Hoạt động tốt (100% Đồng nhân, đủ tác giả/số chữ/số chương/cover_url) |
| **Tadu** | `www.tadu.com` | **4** | 28 shard thật (Nam `98` + Nữ `122` + ACG `270`, bỏ Xuất bản `79`; tách đúng trạng thái `t`/`f` ở **ô 2** cho 6 mục chạm trần 500 trang; bổ sung `108`/`113` lưu kho chặn `junshi`) | ~120.000–145.000 bộ (`108` + `113` ~4.840 bộ lưu kho chặn) |
| **Shuhaige** | `www.shuhaige.net` | — | **Tạm bỏ qua (nguồn quan trọng ~326k ID):** IP `107.148.95.35` timeout cổng 80/443 từ 25/12/2026 | Chờ server sống lại hoặc tên miền mới |
| **TTShu8** | `www.ttshu8.net` | **2 / 3** | **Pha 1 nâng cấp (189 shard · 30–50 bộ/req):** `/sort/1..10/` (50/trang) + **`/quanben/{Cat}/` (50/trang, không khóa 20 trang)** + **`/type/` 17 trục sạch × 10 mục (30/trang, có `word_count`)** → ~25 phút gom ~70k–85k bộ tinh hoa! **Pha 2:** 120 sitemap XML (**3 luồng + 450ms + tự động phanh**) tự bỏ qua mọi ID đã có trong `crawl_seen` | ~357.334 ID (`ttshu8Provider` đọc chương trực tiếp; Delta Sync đọc Sitemap đuôi + `update_1.xml` trong vài giây!) |
| **Quanben5** | `www.quanben5.com` | **4** | 16 mục thật (`1..15`, `18`; `13` Quân sự & `14` Lịch sử lưu kho chặn `junshi`), nâng `maxPages=5000` (đủ `cat=5` Ngôn tình 4.440 trang), 4 luồng an toàn chống ban IP | ~245.574 bộ Hoàn thành (13.643 trang × 18/trang; đã bổ sung `quanben5Provider` đọc chương trực tiếp!) |
| **PTWXZ** | `www.ptwxz.com` → `www.piaotia.com` | **1** | Gọi thẳng `https://www.piaotia.com` (bỏ 2 vòng 301) · Piaotia giới hạn ~22 req/10s nên 1 luồng + nghỉ 450ms/trang (~1,6 req/s, ~3.000 bản ghi/phút) chạy liên tục không dính limit | ~16.092 bộ (`14.352` công khai + `1.740` `booksort4` Quân sự/Lịch sử lưu kho chặn) |
| **Quanben.io** | `quanben.io` | — | IP EC2 bị drop TCP (`HTTP=000`) sau đợt chạy 10 luồng cũ; đã sửa sẵn 16 mục thật + `CrawlSupported: false` | Thay thế hoàn hảo bằng **Quanben5** (cùng kho ~245k bộ chạy nhanh trên EC2) |
| **QB5.io** | `www.qb5.io` | — | Cùng cụm Linode `45.79.x.x` Toàn Bản với Quanben5 & Quanben.io, bị drop TCP (`HTTP=000`) từ IP EC2 (`CrawlSupported: false`) | Tạm tắt (thay thế hoàn hảo bằng **Quanben5**) |
| **3YWX** | `www.3ywx.com` | **2** | Máy chủ gốc yếu (hay chậm/502) nên giữ 2 luồng; **8 chuyên mục `/list1..8/`** (`list4` lưu kho chặn `junshi`) + **8 mục Hoàn thành `/full/1..8`** (`/full/{cat}_{p}.html`, bỏ `/full/{p}.html` 404 & `/top/` hỗn hợp) | ~90.000 bộ (đủ `cover_url`/trạng thái/ngày/số chương; đã bổ sung `3ywxProvider`) |
| **17K** | `www.17k.com` | **4** | **Chỉ lấy truyện MIỄN PHÍ (`free=1 只看免费`)**, giao diện bảng `style=0` (30 bộ/trang, URL chuẩn 9 ô), **19 shard** (12 chuyên mục Nam+Nữ; tách `status=1/3` cho 7 mục chạm trần 334 trang; `2_22` lưu kho chặn `junshi`; sửa lỗi đảo `2_24`/`2_3` & ID ma `2_8`→`2_23`) | ~90.000–105.000 bộ miễn phí (đủ 8 trường gồm `cover_url`/`word_count`/`chapter_count`/`status`/`date`; đã bổ sung `17kProvider` đọc chương miễn phí & chặn cứng VIP) |
| **Qimao** | `www.qimao.com` | **1** | Aliyun WAF gắt — giữ 1 luồng + nghỉ 450ms/trang; dùng **37 chuyên mục gốc Nam + Nữ** (tách mục con 3 nhóm chạm trần 9.990: `1`, `2`, `203`; bỏ cứng `203-315` 官场; dùng sort hợp lệ `click`) | ~60.000–75.000 bộ gốc (`56` Lịch sử + `60` Quân sự ~5.073 bộ lưu kho chặn) |
| **TWKan** | `twkan.com` | — | Cloudflare 403 chặn cứng danh mục & trang truyện trên cả EC2 lẫn local (`CrawlSupported: false`) | Đánh dấu `blocked` (không vượt anti-bot) |

## 2. Nguyên tắc dữ liệu chuẩn xác (Cấm tuyệt đối ước tính)

- **KHÔNG ước tính số chương từ số chữ** (`word_count / 2500` đã bị xóa hoàn toàn).
- **Số chương (`chapter_count`)** chỉ lấy từ:
  1. Mục lục thật (`toc_fetched_at > 0`) khi mở truyện / làm mới mục lục — luôn được ưu tiên ghi đè lên `novels.best_chapter_count`.
  2. Số chương ghi tường minh trong tiêu đề chương cuối (`第1234章`, `第一千二百二十二章`). Nếu không có → để `0`.
- **Chỉ số từng nguồn (đã xác minh DOM thực tế, không trộn lẫn)**:
  - **Biquge365 (`www.biquge365.net`, Giản thể, Cloudflare SIN)**:
    - **16 shard (12 luồng)**: 8 chuyên mục thật `/sort/1..8/` (`10.472` trang × 24 bộ thật trong `ul.gengxin` ≈ **~251.300 bộ**; `sort/7` 历史军事 lưu kho chặn `junshi`) + 8 mục Hoàn thành `/full/1..8/` (1 trang/mục × ~100 bộ).
    - **Kỹ thuật parser chuẩn xác**: chỉ đọc `ul.gengxin li` (tách sạch 31 bộ sidebar `ul.wanben` + `ul.bangdan` lặp lại ở mọi trang), lấy **tên truyện đầy đủ không bị cắt 12 ký tự** từ thuộc tính `title="《...》文章列表"`, giữ nguyên số `0` đầu mã truyện (vd `070221`), lấy `author` (`.zuo`), `latest_chapter` (`.jie a` → `chapter_count`), `source_date` (`.time`). Đã đăng ký `biquge365Provider` (`ul.info` chứa trọn mục lục 1 trang + `#txt` lọc dòng quảng cáo `一秒记住【笔趣阁】biquge365.net`) và tích hợp **Smart Delta Sync** (8 luồng, Early-Stop).
  - **Sto55 (`sto55.com` / `sto520.com`, Phồn→Giản, Cloudflare SIN)**:
    - **10 shard (8 luồng)**: 9 chuyên mục thật `class_1..9` (`2.193` trang × 30 bộ ≈ **~65.790 bộ**; `class_4` 歷史軍事 lưu kho chặn `junshi`) + `/full_{page}.html` (`694` trang ~20.820 bộ Hoàn thành nâng chuẩn `status` mà không ghi đè thể loại).
    - **Metadata (`.bookbox`)**: `h4.bookname a` (`TradToSimp`), `div.author` (tác giả + **số chữ thật** `字數` không chia 2), `div.cat a` (chương cuối → `chapter_count`), quy luật `cover_url` `https://sto55.com/files/article/image/{id/1000}/{id}/{id}s.jpg`, văn án `.update` quét an toàn RAM rồi bỏ.
    - **Đọc chương sống (`sto55Provider`)**: `FetchTOC` đọc `#allchapter dd a` (tăng dần 1→N, bỏ preview chương cuối ở header); `FetchChapter` đọc `div.readcotent`, bỏ thẻ `div`/`script` quảng cáo `rotator.js`/`loadAdv`, chuyển `TradToSimp`, và lọc sạch cả watermark chèn emoji kiểu `s🌶️to55.co💫m為您呈現最新的小說章節`. Tích hợp **Smart Delta Sync** (4 luồng).
  - **Ihuaben (`www.ihuaben.com`, Chính chủ Miễn phí Giản thể)**:
    - **47 shard (6 luồng, `maxPages=175`)**: 35 chuyên mục & thẻ phổ biến (vượt trần ~166 trang/thẻ để gom **~115.000+ bộ chính chủ miễn phí** hoàn toàn mới) + 12 trục Mới nhất `/category/{cat}/createtime/{page}.html`.
    - **Lọc an toàn theo từng thẻ (`ul.booklist > li`)**: kiểm tra trực tiếp nhãn `标签：` & tiêu đề để **chặn cứng mọi tác phẩm gắn thẻ `耽美`/`双男主`/`BL`/`百合`/`官场`** dù lẫn vào mục chính, đồng thời tự động chuyển thẻ `历史`/`军事` vào `junshi` (lưu kho chặn `HTTP 451`).
    - **Đọc chương sống (`ihuabenProvider`)**: `FetchTOC` tải trọn bộ từ `/list/{id}.html` (đủ 100% chương thay vì bản cắt 49 chương trên `/book/`); `FetchChapter` đọc `#contentsource`, xóa `<i class="num">` (số bình luận cuối mỗi đoạn) để trả văn xuôi sạch 100%. Tích hợp **Smart Delta Sync** qua trục `/createtime` (4 luồng).
  - **Zongheng Miễn phí (`book.zongheng.com`, Chính chủ Miễn phí Giản thể)**:
    - **2 kênh chính chủ miễn phí `v0` (4 luồng, `maxPages=250`)**: `/store/c0/c0/{b0|b1}/u0/p{page}/v0/s9/t0/u0/i1/ALL.html` (Nam `b0` 217 trang + Hoa Ngữ Nữ `b1` 84 trang × 50 bộ/trang = **~15.050 bộ miễn phí**, sắp sẵn theo `u0` mới cập nhật → dùng chung cho Smart Delta Sync).
    - **Metadata (`.bookbox`)**: `original_title`, `original_author`, thẻ thể loại từng truyện qua `mapQimaoCategory` (chặn cứng `官场`/`耽美`, lưu kho chặn `历史`/`军事` thành `junshi`), `status`, `source_date`, `cover_url` (`static.zongheng.com`), `latest_chapter` → `chapter_count`, văn án `.bookintro` quét an toàn RAM rồi bỏ. `zonghengProvider` đọc sạch chương miễn phí và **chặn cứng chương VIP (`errVIPChapter`)**.
  - **HJWZW (`tw.hjwzw.com`, Phồn→Giản, Kinh điển hoàn thành)**:
    - **13 shard (4 luồng)**: 12 chuyên mục thật (`玄幻`, `奇幻`, `武俠`, `仙俠`, `都市`, `言情`, `歷史`/`軍事` lưu kho chặn `junshi`, `游戲`, `競技`, `科幻`, `靈異` — 1.303 trang × 12 bộ ≈ **~15.636 bộ**) + `/List/全本` nâng chuẩn trạng thái `Hoàn thành`.
    - **Kỹ thuật parser chuẩn xác**: chỉ đọc `.list-book-name a` trong `.list-book` (loại sạch 5 link gợi ý `.list-book-same`), chuyển `TradToSimp`, lấy `cover_url` (`/images/id/{id}.jpg`). `hjwzwProvider` đọc mục lục `/Book/Chapter/{id}` & thân chương `/Book/Read/{id},{chID}` (lọc dòng `請記住本站域名: 黃金屋`).
  - **Shucang (`www.shucang.cc`, Giản thể, Cloudflare SIN)**:
    - **320 lát cắt đơn trang (2 luồng an toàn)**: vì `/library/` cố định trang 1, hệ thống quét tổ hợp `10` bảng xếp hạng × `16` chuyên mục (`cat=4` lưu kho chặn `junshi`) × `2` trạng thái (`1`=Đang ra, `2`=Hoàn thành) ở 2 luồng (tránh rate-limit 403 của shucang) để gom **~4.500–5.500 bộ hot/mới nhất** (đủ tác giả, `cover_url`, ngày, số chương).
    - **Đọc chương sống (`shucangProvider`)**: `FetchTOC` trên `{id}_index.html` bỏ qua nhóm `<dt>` đầu tiên đảo ngược 12 chương mới nhất, chỉ đọc nhóm `<dt>` thứ 2 (`章节列表` tăng dần 1→N); `FetchChapter` tự động theo link `下一页` (`_{chID}_2.html`…) ghép đủ chương dài và lọc sạch 3 mẫu quảng cáo (`shucangzw.com`, `本章节未完`, `shucang.cc`). Smart Delta Sync quét 16 mục `0_{cat}_0_1.html` trong ~1 giây.
  - **CZBooks (`czbooks.net`, Phồn→Giản, Cloudflare SIN)**:
    - **30 shard (15 chuyên mục thật + 15 tab `/finish` Hoàn thành, 72 bộ/trang, 16 luồng)**: `xuanhuan` (1.486 trang), `yanqing` (1.553), `xianxia` (641), `lingyi` (586), `erciyuan` (458), **`wangyou` (`科幻未來` → `kehuan`, 438)**, **`lishi` (`軍事歷史` → lưu kho chặn `junshi`, 343)**, `tongren` (245), `fanatsy` (85), `girl` (71), `short` (28), `suspense` (26), `japan` (16), `drama` (6), `classicbook` (6); sau đó chạy 15 tab `/c/{cat}/finish/{page}` (1.449 trang) nâng chuẩn `status = Hoàn thành` cho ~104k bộ mà không ghi đè thể loại và không dính 18+/đam mỹ. Bỏ cứng `danmei`, `baihe`, `herotic`, `blerotic`, `hot`, và BXH hỗn hợp (`normal`, `all`, `favorite`, `finish` tổng).
    - **Metadata trang danh sách (`.novel-item-wrapper`, 72 bộ/trang)**: `external_id`, `original_title`, `original_author`, `cover_url` (`.novel-item-thumbnail img[src]`, bỏ `default_no_thumbnail.jpg`), `latest_chapter` sạch từ `.novel-item-newest-chapter a` → tách `chapter_count`, `source_date` (`.novel-item-date`), `fas fa-bookmark` = `收藏數` (`source_likes`), `fas fa-eye` = `觀看數` (`source_views`). Không có `word_count`.
  - **Qimao (`www.qimao.com`, Nuxt SSR)**:
    - **37 shard chuyên mục thật (Nam `0` + Nữ `1`, 15 truyện/trang, trần 666 trang = 9.990/shard, 1 luồng + nghỉ 450ms/trang, sort hợp lệ `click`)**:
      - Tách mục con cho 3 nhóm chạm trần 9.990: `1` 现代言情 (9 mục con), `2` 古代言情 (7 mục con), `203` 都市 (8 mục con sạch — **bỏ cứng `203-315` 官场**).
      - Các nhóm dưới trần: `202` 玄幻奇幻 (8.637), `4` 幻想言情 (4.260), `205` 武侠仙侠 (2.683), `207` N次元 (2.433), `204` 奇闻异事 (1.657), `64` 科幻 (1.548), `75` 游戏 (652), `307` 现实主义 (507), `206` 体育 (396), `306` 现实题材 (380), `277` 衍生言情 (170), và **`56` 历史 (4.959) + `60` 军事 (114) lưu kho chặn `junshi`**.
      - *(Không cào kênh Xuất bản `2` — sách kỹ năng/xã hội/thiếu nhi.)*
    - **Metadata trang danh sách (`/shuku/...`)**: `external_id`, `original_title`, `original_author`, `cover_url` HD `360×480` (`img.book-cover-src`, lưu DB dự phòng chưa hiển thị), `a.s-category` (thể loại chi tiết), `em.s-status`, `em.s-words-num` (`word_count`), `em.s-update-time` (`source_date`), và **`latest_chapter_title` trong `window.__NUXT__` → tách số chương tường minh `chapter_count` (0 request thừa!)**.
    - **Metadata trang chi tiết (`/shuku/{id}/`)**: `作品目录 N章` (`chapter_count` thật), `latest_chapter_title`, `万字` → `word_count`, `次阅读` → `source_views`, `累计人气值` → `source_popularity`, `评分` → `rating`; mục lục thật tải lười qua `/api/book/chapter-list?book_id={id}`.
  - **PTWXZ (`www.ptwxz.com` → 301 `www.piaotia.com`, `GB18030`)**:
    - **9 chuyên mục thật (`booksort1..9`, 30 truyện/trang, 1 luồng + nghỉ 450ms/trang trên `https://www.piaotia.com`, `maxPages=250`)**:
      - `booksort1` 玄幻魔法 (`xuanhuan`, 141 trang · 4.224)
      - `booksort2` 武侠修真 (`wuxia`, 60 trang · 1.790)
      - `booksort3` 都市言情 (`dushi`, 137 trang · 4.107)
      - `booksort4` 历史军事 (`junshi`, 58 trang · 1.740 — **lưu kho DB + tự động đưa vào `rights_blacklist` `status='blocked'`**)
      - `booksort5` 网游竞技 (`wangyou`, 41 trang · 1.205)
      - `booksort6` 科幻小说 (`kehuan`, 59 trang · 1.743)
      - `booksort7` 恐怖灵异 (`qita`, 9 trang · 250)
      - `booksort8` 同人漫画 (`tongren`, 31 trang · 919)
      - `booksort9` 其他类型 (`qita`, 4 trang · 114)
    - **Metadata trang danh sách (`booksort`)**: `external_id`, `dir`, `original_title`, `latest_chapter` (tách `chapter_count` tường minh nếu có), `original_author`, `td[3]` tính theo **byte** → chia `/2` ra `word_count`, `td[4]` ngày cập nhật, `td[5]` trạng thái (`连载中`/`全本`), và chuỗi `cover_url` (`https://www.piaotia.com/files/article/image/{dir}/{id}/{id}s.jpg`, lưu dự phòng chưa hiển thị).
    - **Metadata trang chi tiết (`bookinfo/{dir}/{id}.html`)**: `类 别：`, `作 者：`, `文章状态：` (fallback `连载状态：`), `全文长度：` (`word_count` thật), `收藏数：` (`source_likes`), `总推荐数：` (`source_popularity`), `cover_url`.
  - **UUkanshu (`uukanshu.cc`, Phồn→Giản)**:
    - **10 chuyên mục thật (`class_1..10`, 30 truyện/trang, 4 luồng, `maxPages=300`) + `/quanben/` (282 trang)**:
      - `class_1` 玄幻奇幻 (`xuanhuan`, 128 trang · 3.814), `class_2` 武俠仙俠 (`wuxia`, 72 trang · 2.157), `class_3` 現代都市 (`dushi`, 169 trang · 5.053), `class_4` 歷史軍事 (`junshi`, 64 trang · 1.903 — **lưu kho chặn**), `class_5` 科幻小說 (`kehuan`, 77 trang · 2.297), `class_6` 遊戲競技 (`wangyou`, 49 trang · 1.447), `class_7` 恐怖靈異 (`qita`, 7 trang · 192), `class_8` 言情小說 (`yanqing`, 195 trang · 5.823), `class_9` 動漫同人 (`tongren`, 114 trang · 3.403), `class_10` 其他類型 (`qita`, 31 trang · 927).
      - Shard #11 `/quanben/{page}.html` (282 trang · ~8.460 bộ Hoàn thành) chạy sau cùng để nâng `status` sang `Hoàn thành` mà không ghi đè thể loại đã gắn.
    - **Metadata trang danh sách (`.bookbox`)**: `h4.bookname a` (ID + tên), 3 thẻ `div.author` (`作者：` → tác giả, `字數：` → `word_count` thật không chia 2, `閱讀量：` → `source_views`), `div.cat a` (chương mới nhất → tách `chapter_count`), và quy luật `cover_url` `https://image.uukanshu.cc/{id/1000}/{id}/{id}s.jpg`.
  - **TTShu8 (`www.ttshu8.net`, Giản thể, 2 tầng thông minh)**:
    - **Pha 1 nâng cấp (189 shard đa truyện/request, 2 luồng + 450ms)**:
      1. `10` mục `/sort/1..10/` (`50` bộ/trang × 20 trang, có sẵn `chapter_count`, `sort/4` lưu kho chặn `junshi`).
      2. `9` mục `/quanben/{Cat}/1..55.html` (`50` bộ Hoàn thành/trang, không khóa trần 20 trang, có `latest_chapter` → `chapter_count`, `LiShi` lưu kho chặn `junshi`).
      3. `170` tổ hợp `/type/{sort}_{cat}_0_{st}_0_{1..20}.html` (`17` trục `sort × status` không trùng × `10` chuyên mục, `30` bộ/trang, có `word_count = 字数/2`, `cat=4` lưu kho chặn `junshi`) → vét thần tốc ~**70.000–85.000 bộ tinh hoa nhất** chỉ trong ~25–30 phút!
    - **Pha 2 (`sitemap/info_1..120.xml` → `/info/{id}.html`, 3 luồng + nghỉ 450ms + tự động phanh về 1 luồng nếu gặp lỗi)**: tự động bỏ qua toàn bộ ~70k–85k ID đã ghi trong `crawl_seen` ở Pha 1, quét nốt phần đuôi dài của ~**357.334 ID** lấy đủ 9 trường metadata + `chapter_count`.
    - **Đọc chương sống (`ttshu8Provider`)**: đã đăng ký vào `liveProviders` (`FetchTOC` bỏ nhóm `<dt>` đầu "最新章节" trong `#list dl` để chỉ lấy đúng chương thật từ 1→N; `FetchChapter` lấy `#content`).
  - **Quanben5 (`www.quanben5.com`, 100% Hoàn thành Giản thể)**:
    - **16 chuyên mục thật (`1..15`, `18`, 18 truyện/trang, `maxPages=5000`, 4 luồng)**: tổng ~**245.574 bộ** trên 13.643 trang (`cat=5` 言情 lớn nhất 4.440 trang · 79.920 bộ; `cat=13` 军事 2.844 bộ + `cat=14` 历史 12.708 bộ = **15.552 bộ lưu kho chặn `junshi`**).
    - **Metadata trang danh sách (`.pic_txt_list`)**: `h3 a` (slug ID + tên), `span.author`, `img[src]` (`cover_url` từ `img.c0m.io`), `status = Hoàn thành`. Không có số chữ/số chương trên trang list; đã đăng ký `quanben5Provider` đọc mục lục `/n/{slug}/xiaoshuo.html` & thân chương `#content`.
  - **TRXS (`www.trxs.cc`, 100% Đồng nhân Giản thể)**:
    - **2 shard (4 luồng)**: `/tongren/` (295 trang · 5.887 bộ) + `/tags-150-{p-1}.html` (55 trang 0-based `0..54` · 1.096 bộ Hoàn thành nâng `status` sang `Hoàn thành`).
    - **Metadata trang danh sách (`.books .bk`)**: `h3` cắt đuôi `(1-163)` để lấy `original_title` sạch + tách `chapter_count = 163`, text `.booknews` trước `<label>` lấy tác giả thật (`作者:`), `label.size` tính theo byte → chia `/2` ra `word_count`, `label.date` → `source_date`, `img[src]` → `cover_url`.
  - **Shuhaige**: cột kích thước/số chữ tính theo **byte** (gấp đôi số chữ thật) → luôn chia `/2`. *(Tạm hoãn chờ server sống lại.)*
  - **17K (`www.17k.com`, Chính chủ Miễn phí Giản thể)**:
    - **URL chuẩn 9 ô**: `/all/book/{ch}_{cat}_{sub}_{words}_{status}_{sort}_{free}_{style}_{page}.html` — dùng **`free=1` (`只看免费`, chỉ lấy truyện miễn phí theo yêu cầu)** và **`style=0`** (bảng 30 bộ/trang, nhanh gấp 3 lần bản card).
    - **19 shard (4 luồng, `maxPages=334`)**: 5 mục dưới trần (`2_22` 历史军事 lưu kho chặn `junshi`, `2_23` 游戏竞技, `2_14` 科幻末世, `2_29` 悬疑推理, `2_30` 轻小说) + 7 mục chạm trần 334 trang tách đôi `status=1` (Đang ra) & `status=3` (Hoàn thành) (`2_21`, `2_24`, `2_3`, `3_17`, `3_5`, `3_18`, `3_20`).
    - **Metadata (8 trường từ `tr` + `#mydiv`)**: `original_title`, `original_author` (`td.td6`), `sub_genre` (`td.td2`), `latest_chapter` (`td.td4` → `chapter_count`), `word_count` thật (`td.td5`), `source_date` (`td.td7`), `status` (`td.td8`), và `cover_url` (`#mydiv img`, nâng cấp `https://cdn.static.17k.com/`). Đã đăng ký `17kProvider` đọc sạch chương miễn phí và **chặn cứng chương VIP (`errVIPChapter`)**.
  - **3YWX (`www.3ywx.com`, Giản thể, máy chủ gốc yếu)**:
    - **16 shard (2 luồng, `maxPages=998`)**: 8 mục `/list1..8/` (`list4` lưu kho chặn `junshi`) + 8 mục Hoàn thành `/full/{1..8}_{page}.html` (bỏ `/full/{p}.html` 404 & `/top/` hỗn hợp).
    - **Metadata (`<dl>`)**: `original_title`, `original_author`, `cover_url` (`dt img`, bỏ `nocover.jpg`), `status` (`状态：`), `source_date` (`更新时间：`), `latest_chapter` → `chapter_count`. Đã đăng ký `3ywxProvider`.
  - **Tadu (`www.tadu.com`)**:
    - **Cấu trúc URL chuẩn**: `/store/{cat}-{status}-{words}-{sort}-{free}-20-p-{page}-{channel}` (ô 2 là trạng thái `a`=tất cả, `t`=Đang ra, `f`=Hoàn thành; ô 4 là thứ tự sắp xếp `0`=mới cập nhật; ô 5 là `a`=tất cả, `f`=miễn phí, `t`=VIP).
    - **28 shard thật (Nam `98` + Nữ `122` + ACG `270`, 20 truyện/trang, trần 500 trang = 10.000/shard, 4 luồng)**: tách đúng `t`/`f` cho 6 mục chạm trần (`99`, `103`, `135`, `104`, `129`, `133`), bổ sung `108` (`历史架空`) & `113` (`军事战争`) lưu kho chặn `junshi`, bỏ Xuất bản `79`.
    - **Metadata trang danh sách**: `a.bookNm` (ID + tên), `a.authorNm`, `img[data-src]` (`cover_url`, lọc bỏ `coverBg.jpg`, chuẩn hóa `//`), `a.classifyLt` (thể loại), `a.updateNew` (chương mới nhất → tách `chapter_count` tường minh), `.condition span` (`word_count`), `.condition a` (`status`). **Không có** lượt xem/lượt thích.


## Đo lại trên EC2 và cách đọc kết quả

Đợt đo đọc danh mục công khai trên EC2 ARM64, mỗi nguồn dùng trang đầu rồi một lô ở trần cấu hình. Đếm ID khác nhau trong lô, trước bộ lọc. Thời gian dưới đây chỉ gồm tải và phân tích HTML, chưa gồm ghi DB.

| Nguồn | Luồng thử | ID khác nhau | Thời gian lô (ms) |
|---|---:|---:|---:|
| PTWXZ | 4 | 120 | 360 |
| Tadu | 6 | 120 | 575 |
| UUkanshu /class_ | 10 | 270 | 528 |
| TRXS | 10 | 200 | 546 |
| CZBooks | 10 | 720 | 444 |
| TTShu8 | 6 | 286 | 567 |
| Quanben5 | 6 | 108 | 547 |
| 3YWX | 2 | 40 | 496 |
| Qimao | 1 | 15 | 746 |
| 17K | 3 | 90 | 1.347 |

Shuhaige, Quanben và QB5.io timeout 20 giây ở cả hai lượt đo đầu. Gutenberg và hai Wikisource dùng phân trang API tuần tự. Tôn trọng trạng thái chặn TWKan. Catalogue thay đổi theo thời gian, các lô thử ngắn chưa xác định được trần tối ưu dài hạn.

- Theo dõi tốc độ bản ghi hợp lệ, tính cả cập nhật. Đối chiếu số truyện duy nhất bằng COUNT(*) trên novels. Trường next_page của bảng điều khiển là số trang đã ghi. Con trỏ tiếp tục thực nằm trong crawl_progress.
- Bản mới quét lại từ đầu các tác vụ cũ chưa có checkpoint an toàn. Sau đó lưu chuyên mục, trang, danh sách trang đã ghi trong lô lỗi và các chuyên mục hoãn. Tiến trình chỉ nhận lại job running khi server khởi động. Job paused cần người vận hành bấm tiếp tục.
- Đối soát crawl_seen theo cặp nhà cung cấp và external_id với novel_sources. accepted=1 nếu ID từng được chấp nhận từ khi bật theo dõi. Với accepted=0, đối chiếu nhật ký lọc. Chi tiết đã từng bị chặn có thể thay đổi giữa các lượt.
- Trạng thái partial áp dụng khi chạm giới hạn trang, lặp danh mục hoặc không còn kết quả theo quy tắc HTML. finished trên API chỉ mô tả danh mục API đã cấu hình. Tỷ lệ trên giao diện dùng ước tính do nguồn cung cấp.
- TTShu8 trên SQLite đối chiếu thêm sitemap/info_*.xml, chỉ nhận đường dẫn giới thiệu cùng host. tt_manifest chứa ID công khai. Các ID thiếu trong crawl_seen cần lấy metadata và qua bộ lọc. Chạy lại kho để kiểm tra sitemap mới sau khi lượt cũ kết thúc.
- Kiểm thử mất kết nối và thoát bất ngờ dùng SQLite tạm. Chạy go test -race ./... từ backend. TestWaveRestart, TestNetworkLossRestart dùng lô 761–770 với trang 764 lỗi. TestAuditRejectsUncommittedID kiểm tra thiếu dòng sau khi ghi. TestDeferredShards kiểm tra phục hồi nhiều chuyên mục. Test17KPublicList và TestTTManifestMetadataOnly kiểm tra HTML.

### Đối soát SQLite trong lúc chạy

Từ thư mục gốc của bản triển khai, chạy `python3 scripts/audit-crawl.py data/thongtha.db > /tmp/crawl-check.csv`. Tập lệnh mở DB chỉ đọc, dùng một giao dịch nhất quán và in tổng novels ra stderr. `missing_accepted` đếm ID đã qua bộ lọc nhưng thiếu liên kết nguồn. `source_rows` có thể nhỉnh hơn `accepted_ids` trong khoảng giữa hai giao dịch ghi và kiểm tra. Nếu chênh lệch kéo dài, cần kiểm tra lại. `sitemap_not_checked` so sánh với phần sitemap đã tải đến lúc đọc. `excluded_ids` là số ID chưa từng vượt qua bộ lọc. Bảng này chưa đo ID nằm ngoài mọi liên kết được khám phá hoặc ID mà parser bỏ qua trước khi chuyển vào bộ lọc.

Bản ghi kiểm thử EC2 có trong [CSV đối soát](doi-soat-ec2.csv). Không cộng số hàng nguồn thành số truyện vì một truyện có thể xuất hiện ở nhiều nguồn. Trên EC2 đã kiểm tra trang 20, 21, 22 cùng trả tiêu đề trang 20 tại TTShu8 /sort/1/. Nguồn 17K sử dụng /all/book/{nhóm}_0_0_0_0_0_1_{trang}.html và .alltextmiddle dt a. Trang giới thiệu TTShu8 chỉ lấy tên, tác giả, chuyên mục rồi áp dụng cùng bộ lọc với trang danh mục.

### Kết quả vận hành thực tế

- Đã sao lưu trước khi chạy trên SQLite trống. Bắt đầu với PTWXZ và 17K. Sau khi restart ứng dụng, quan sát PTWXZ tiếp tục từ trang 21 và 17K tiếp tục sau trang 30. Thử tải đồng thời phát hiện SQLite bận khi ghi đối soát. Đã dùng chung khóa ghi và kiểm tra con trỏ sau khi restart lần nữa.
- go test -race ./... qua toàn bộ backend. Bộ kiểm thử riêng trên ARM64 EC2 qua cả 6 trường hợp trên. Khi trang 764 bị ngắt HTTP, 9 ID khác được ghi và tiến trình thoát với SQLite còn mở. Tiến trình kế tiếp chỉ tải lại 764 và xác minh đủ 10 ID. Đây là test ngắt mạng trên HTTP server thử nghiệm.
- Chỉ mục TTShu8 ghi nhận 357.117 ID duy nhất trong 120 sitemap công khai tại lúc lấy. Hàng đợi xử lý metadata có thể chạy nhiều giờ. Bản ghi lỗi vẫn ở danh sách thiếu. Giới hạn 6 kết nối và giảm tốc khi gặp lỗi.
- TRXS và UUkanshu đã quét lần lượt 295 và 695 trang, trạng thái partial do chưa có chỉ mục độc lập để xác minh rằng không có trang bị bỏ sót. Trên UUkanshu bỏ /shuku/ do trả về 0 mục, dùng /class_/.
- Shuhaige, Quanben, QB5.io chưa đo được tốc độ ghi khi EC2 không hoàn thành kết nối. Dùng bộ đếm tiến độ và trạng thái chờ, tránh đánh dấu xong khi 0 trang.
