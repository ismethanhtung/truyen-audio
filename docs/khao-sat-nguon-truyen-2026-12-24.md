# Khảo sát 35 nguồn cũ và 11 ứng viên · 24/12/2026

Ưu tiên mở rộng Shuhaige và sửa khâu nhập Qimao. Thử TTShu8, Quanben5 trước. Đối chiếu tên + tác giả + mục lục trước khi ghép ID.

Bảng anh gửi có 185.605 lượt lưu theo nguồn. API /api/library trả 158.263 đầu truyện tại lần đo. Phạm vi và thời điểm có thể khác nhau. Bộ đếm nhanh trong backend/fast_crawl.go tính số mục qua lọc theo đợt, có thể gồm mục đã có. Không dùng chênh lệch để tính trùng.

Kiểm tra bằng HTTP, bộ đọc Go của dự án và đối chiếu chọn lọc trên EC2. Mẫu chỉ chứng minh đọc được phần đã thử. HEAD chỉ kiểm tra tiêu đề, không xác nhận toàn bộ tệp. Không lưu văn bản chương hoặc thay đổi cấu hình. Ô trống nghĩa là chưa có số đáng tin. Quy mô gồm cả mục có thể bị lọc, VIP và bản trùng. Không cộng các kho.

## Nguồn đang có

| Nguồn | Quy mô | Kết quả | Căn cứ |
|---|---:|---|---|
| [www.ptwxz.com](https://www.piaotia.com/booksort0/0/557.html) | 16.705 · Ước tính | Đọc mẫu | 301 sang www.piaotia.com. Dùng booksort0. Trang 557 còn 25, trang 558 rỗng. Hai mẫu 2.604 và 2.901 chữ Hán. |
| [www.qimao.com](https://www.qimao.com/shuku/a-a-a-a-a-a-a-click-1/) | 49.950 · Trần hiển thị | Đọc mẫu | 5 khoảng độ dài × 666 trang × 15. Mỗi trang 666 vẫn đủ 15. Trang đầu lọc còn 13/15. Hai mẫu 2.607 và 1.723 chữ Hán. |
| [www.tadu.com](https://www.tadu.com/store/99-a-0-0-a-20-p-1-98) | 107.397 · Ước tính | Đọc mẫu | 17 nhóm, 20/trang. Sáu nhóm chạm 500 trang. Hai mẫu 7.874 và 2.214 chữ Hán. |
| [www.shuhaige.net](https://www.shuhaige.net/sitemap/index.xml) | 326.776 · ID duy nhất | Đọc mẫu | 109 sitemap, 326.779 dòng, 3 trùng. /all/ trả 1.000 mục, bộ đọc /shuku/ trả 0. Hai mẫu 1.391 và 1.529 chữ Hán. |
| [uukanshu.cc](https://uukanshu.cc/shuku/0/0/0/0/0/0/lastupdate/554.html) | 27.673 · Ước tính | Đọc mẫu | 553 × 50 + 23. Mã 21962 có 6.600 mục và mẫu 3.116 chữ Hán. |
| [twkan.com](https://twkan.com/novels/class/0_7000.html) | 104.995 · Ước tính | Chỉ máy local | 6.999 × 15 + 10. EC2 gặp 403. Liên kết đầu rỗng, chọn liên kết có tên lấy 15/15. Mã 45629 có 36 mục tĩnh, 905 qua AJAX. Mẫu 2.000 chữ Hán. |
| [www.trxs.cc](https://www.trxs.cc/tongren/index_295.html) | 5.887 · Ước tính | Đọc mẫu | 294 × 20 + 7. Trang 296 trả 404. Mã 10207 có 313 phần. Mẫu 2.104 chữ Hán. |
| [quanben.io](https://quanben.io/) | 225.732 · Trần theo trang | Đọc trên EC2 | 18 nhóm × số trang × 12, khoảng 225.534–225.732. Local 403. EC2 thấy 47 liên kết và 4.016 chữ Hán ở chương đầu. |
| [czbooks.net](https://czbooks.net/c/xuanhuan/1475) | 338.933 · Sàn ước tính | Đọc mẫu | 15 nhóm, chỉ tính đến trang sâu nhất kiểm tra đúng số. Trang quá giới hạn có thể trả lại trang 1. Mẫu 2.381 chữ Hán. |
| [www.jjwxc.net](https://www.jjwxc.net/bookbase.php?bs=1&sortType=0&isfinish=0&collectiontypes=&searchkeywords=&m_p=0&page=1) | 4.657.500 · Trần theo trang | Chương đầu | 46.575 trang × 100. Hai trang đầu khác nhau, trang sâu lỗi. Mẫu miễn phí 4.850 chữ Hán. Không suy ra quyền VIP. |
| [book.zongheng.com](https://book.zongheng.com/store.html) | 27.400 · Web công bố | Mục lục | 27.398–27.400 mục, lọc miễn phí 10.784–10.786. Kiếm Lai có 1.231/1.318 chương VIP. Mẫu chuyển sang read.zongheng.com rồi 403. |
| [www.xbanxia.cc](https://www.xbanxia.cc/list/1_1.html) | 432.323 · Ước tính | Giữ tắt | 12 nhóm × 30 mỗi trang, đã đếm trang cuối. Chỉ kiểm tra danh mục do bộ lọc nội dung. |
| [www.txt80.cc](https://www.txt80.cc/xuanhuan/2018/09/txt9205.html) | 63.520 · Web công bố | TXT HEAD | Tổng 10 nhóm khớp trang chủ. Hai máy chủ cùng mẫu trả 200 text/plain attachment. /all/ chỉ hiện 32.000. |
| [www.txt520.com](https://www.txt520.com/sitemap.xml) | 8.315 · ID duy nhất | Đọc mẫu | 20 nhóm trong sitemap. Mã 52760 có 209 phần. Phần đầu 1.616 chữ Hán. HEAD chuyển 302 đến .txt. Ứng dụng vẫn tắt. |
| [www.zxcs.click](https://www.zxcs.click/xuanhuan/) | 1.725 · Web công bố | Tệp ngoài | 12 nhóm. Trang tải chuyển qua zxcs.live và liên kết 116pan, chưa xác minh tệp. |
| www.qidian.com | Chưa rõ | HTTP 202 | Phản hồi 209 byte, không có danh sách để đếm. Chưa kết luận nguồn chết. |
| www.idejian.com | Chưa rõ | HTTP 202 | Phản hồi 209 byte, không có danh sách để đếm. Chưa kết luận nguồn chết. |
| [fanqienovel.com](https://fanqienovel.com/page/6838086444733434884) | 22 · Tối thiểu | Chữ lỗi | Trang chủ có 22 mã khác nhau. /library cần JS. Mẫu có 1.440 liên kết, trang đọc chứa 96 ký tự vùng riêng. |
| [www.69shuba.com](https://www.69shuba.com/all.html) | 5.012 · Tối thiểu | Mục lục | Mã duy nhất trên /all.html. Mã 48273 có 1.431 liên kết nhưng chương trả 403. Mã 51837 không khớp TWKan. |
| [www.69shu.org](https://www.69shu.org/fenlei/1_1/) | 2.400 · Trần hiển thị | Sai mã | 8 nhóm × 10 trang × 30. Trang 11 về trang chủ. /book_67001/ lỗi, /book/67001/ là truyện khác. |
| www.youyoukanshu.com | Chưa rõ | Chưa truy cập | 302 sang ww547 cùng miền, không có bằng chứng chuyển kho. |
| www.mijiashe.com | Chưa rõ | Chưa truy cập | DNS lỗi ở www, miền gốc và m.mijiashe.com. |
| www.uuxs.tw | Chưa rõ | Chưa truy cập | Hết giờ cả www và miền gốc. Chưa xác nhận miền mới. |
| www.yushubo.com | Chưa rõ | Chưa truy cập | Lỗi HTTP/2. Go nhận trang Redirecting rỗng. |
| www.biqubu.com | Chưa rõ | Chưa truy cập | HTTPS hết hạn. HTTP /book_202/ chuyển 301 sang www.biqubu3.com cùng đường dẫn, đích 403. |
| [www.xbiquge.cc](https://xbiquge.cc/shuku/) | 1.500 · Trần hiển thị | Sai mã | 301 về xbiquge.cc. 50 × 30, trang 51 lỗi. ID 13810 đã trỏ sang truyện khác. |
| www.dibaqu123.com | Chưa rõ | Chưa truy cập | 403, chưa thấy chỉ báo chuyển miền. |
| www.xinshuhaige.com | Chưa rõ | Chưa truy cập | Trang /lander. Shuhaige.net là nguồn thay thế, mã 39035 ra truyện khác. |
| www.shubao45.com | Chưa rõ | Chưa truy cập | Trang chủ trả lỗi PHP, đường dẫn 16002 trả 404. |
| www.yikanxiaoshuo.com | Chưa rõ | Chưa truy cập | 502 ở cả hai biến thể tên miền. |
| [www.ixdzs8.com](https://ixdzs8.com/sort/1/) | 657.087 · Web công bố | Mục lục | 301 về ixdzs8.com. Tổng 13 nhóm. Mã 380859 báo 1.752 chương nhưng HTML chỉ có 100, trang đọc dừng ở Loading. |
| www.wanbentxt.com | Chưa rõ | Chưa truy cập | Lỗi HTTP/2. Go nhận trang Redirecting không có liên kết. |
| [www.qishuta.org](https://www.qishuta.org/s/new/index_5878.html) | 176.317 · Ước tính | Cần kiểm tra | 301 sang www.xqishuta.org qua HTTP, HTTPS đích lỗi. Go thấy 5.877 × 30 + 7. Trang chương có 2.872 chữ Hán toàn trang, chưa tách thân bài. |
| [b.faloo.com](https://b.faloo.com/y_0_2.html) | 651.256 · Web công bố | Chương đầu | Bộ lọc miễn phí báo 534.883. Mẫu đầu 1.246 chữ Hán. Trang sâu có thể lặp. Giữ giới hạn VIP. |
| [www.ciweimao.com](https://www.ciweimao.com/book_list/0-0-0-0-0-0/quanbu/7487) | 224.593 · Ước tính | Xác minh người | 7.486 × 30 + 13. Trang chương chuyển 307 đến xác minh người dùng. |

## Nguồn mới

| Nguồn | Quy mô | Kết quả | Căn cứ |
|---|---:|---|---|
| [www.ttshu8.net](https://www.ttshu8.net/sitemap.xml) | 357.020 · ID duy nhất | Đọc mẫu | 120 sitemap, 357020 dòng trước khử trùng. Mã 332220 có 2.740 liên kết và hai mẫu 1.798 và 1.842 chữ Hán. |
| [www.quanben5.com](https://www.quanben5.com/category/1.html) | 245.471 · Ước tính | Đọc mẫu | 16 nhóm × 18 mỗi trang. Hai mục lục 1.302 và 1.068 chương. Chương đầu 4.012 chữ Hán. Có tác phẩm trùng Quanben. |
| [www.qb5.io](https://www.qb5.io/shuku-1.html) | 225.019 · Ước tính | Đọc mẫu | 12 nhóm × 12 mỗi trang. Hai mẫu 2.858 và 3.225 chữ Hán. Mục lục tĩnh chỉ hiện 47 liên kết. |
| [www.17k.com](https://www.17k.com/all) | 3.618.937 · Web công bố | Chương đầu | Danh sách giới hạn 334 trang × 30. Hai mẫu 1.641 và 2.317 chữ Hán. Có VIP. |
| [www.3ywx.com](https://www.3ywx.com/list1/) | 90.240 · Trần theo trang | Đọc mẫu | 8 nhóm × 20 mỗi trang. Trang cuối lỗi, độ tin cậy thấp. Một chương chia trang, hai phần 754 và 822 chữ Hán. |
| [www.qishu77.cc](https://www.qishu77.cc/) | 61.285 · Web công bố | TXT HEAD | 9qishu.com chuyển 301. Hai HEAD trả 200 text/plain attachment. Cùng mã 9205 và tên tệp với TXT80. |
| [www.qikoo.cc](https://www.qikoo.cc/all/) | 59.424 · Web công bố | TXT 302 | HEAD sang down.qishu99.cc. Trang 100 đọc được, 1.000 và cuối lỗi. |
| [www.yakoo.cc](https://www.yakoo.cc/all/) | 57.728 · Web công bố | TXT 302 | HEAD sang d.txt80.la. Trang 100 đọc được, 1.000 và cuối lỗi. |
| [www.gutenberg.org](https://www.gutenberg.org/browse/languages/zh) | 444 · ID duy nhất | TXT HEAD | 444 mã sách tiếng Trung, gồm cả sách khác truyện. Tam Quốc Diễn Nghĩa 23950 trả 200 text/plain, 833.820 byte. |
| [www.easysoso.cn](https://www.easysoso.cn/) | 12.016 · Web công bố | Tệp lỗi | Tệp RAR mẫu trả 404. Chưa nên ưu tiên. |
| [www.biquge.mom](https://www.biquge.mom/categories) | 192.604 · Web công bố | Chỉ danh mục | Trang 4.000 và 8.026 trả lại trang đầu. Chưa tách được nội dung chương. |

## Mẫu kiểm chứng

Số chữ Hán tính trên phần văn bản lấy được ở mỗi lần thử. Mục lục có thể chỉ hiện một phần. Hai mẫu 3ywx là hai trang cùng chương.

| Nguồn | Mã | Mục lục thấy | Chữ Hán | Phép thử |
|---|---|---:|---:|---|
| [ptwxz](https://www.piaotia.com/html/8/8717/index.html) | 8717 | 1298 | 2604 | Go · chương hoặc phần đầu |
| [ptwxz](https://www.piaotia.com/html/15/15390/index.html) | 15390 | 4019 | 2901 | Go · chương hoặc phần đầu |
| [qimao](https://www.qimao.com/shuku/143170/) | 143170 | 1279 | 2607 | Go · chương hoặc phần đầu |
| [qimao](https://www.qimao.com/shuku/1803283/) | 1803283 | 2906 | 1723 | Go · chương hoặc phần đầu |
| [tadu](https://www.tadu.com/book/catalogue/1053026) | 1053026 | 9 | 7874 | Go · chương hoặc phần đầu |
| [tadu](https://www.tadu.com/book/catalogue/658325) | 658325 | 438 | 2214 | Go · chương hoặc phần đầu |
| [shuhaige](https://www.shuhaige.net/242579/) | 242579 | 215 | 1391 | Go · chương hoặc phần đầu |
| [shuhaige](https://www.shuhaige.net/199178/) | 199178 | 1490 | 1529 | Go · chương hoặc phần đầu |
| [uukanshu](https://uukanshu.cc/book/21962/) | 21962 | 6600 | 3116 | Go · chương hoặc phần đầu |
| [trxs](https://www.trxs.cc/tongren/10207.html) | 10207 | 313 | 2104 | Go · chương hoặc phần đầu |
| [czbooks](https://czbooks.net/n/s6kde5) | s6kde5 | 1245 | 2381 | Go · chương hoặc phần đầu |
| [twkan](https://twkan.com/txt/45629/29514280) | 45629 | 905 | 2000 | HTML tại máy cá nhân |
| [quanben](https://quanben.io/n/yishixiejun/1.html) | yishixiejun | 47 | 4016 | HTML trên EC2 |
| [TTShu8](https://www.ttshu8.net/book/332220/183628965.html) | 332220 | 2740 | 1798 | div#content |
| [TTShu8](https://www.ttshu8.net/book/332220/183628966.html) | 332220 | 2740 | 1842 | div#content |
| [quanben5](https://www.quanben5.com/n/yishixiejun/7517.html) | yishixiejun | 1302 | 4012 | div#content |
| [qb5](https://www.qb5.io/xs-3/du-1.html) | 3 | 47 | 3225 | div#content.articlebody |
| [17K](https://www.17k.com/chapter/3377676/45201020.html) | 3377676 | 2908 | 1641 | div.readAreaBox.content |
| [17K](https://www.17k.com/chapter/1741975/24045426.html) | 1741975 | 7147 | 2317 | div.readAreaBox.content |
| [3ywx](https://www.3ywx.com/135/135175/207265.html) | 135175 | 112 | 754 | article.font_max |
| [3ywx](https://www.3ywx.com/135/135175/207265_2.html) | 135175 | 112 | 822 | article.font_max |
| [jjwxc](https://www.jjwxc.net/onebook.php?novelid=3514176&chapterid=1) | 3514176 | 103 | 4850 | div#paragraph_comment_content |
| [faloo](https://b.faloo.com/724903_1.html) | 724903 | 1664 | 1246 | div.noveContent |
| [txt520](https://www.txt520.com/view/2-52760-1.html) | 52760 | 209 | 1616 | div.content |
