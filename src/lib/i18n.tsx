import {
  createContext,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";

export type Locale = "vi" | "en" | "zh";

export const LOCALES: { code: Locale; short: string; label: string }[] = [
  { code: "vi", short: "VI", label: "Tiếng Việt" },
  { code: "en", short: "EN", label: "English" },
  { code: "zh", short: "中文", label: "简体中文" },
];

const VI = {
  // Brand & Topbar
  "brand.name": "Thong Thả",
  "brand.tagline": "Danh Mục Thuần Chữ & Dịch Cục Bộ",
  "nav.home": "Trang chủ",
  "nav.library": "Thư viện",
  "nav.allBooks": "Tất cả truyện",
  "nav.rank": "Bảng xếp hạng",
  "nav.completed": "Hoàn thành",
  "nav.donate": "Donate",
  "nav.feedback": "Góp ý",
  "nav.copyright": "Bản quyền",
  "nav.search": "Tìm kiếm",
  "nav.quickSearch": "Tìm nhanh",
  "nav.shelf": "Tủ truyện",
  "nav.categories": "Phân loại tác phẩm",
  "nav.login": "Đăng nhập",
  "nav.register": "Đăng ký",
  "nav.myAccount": "Tài khoản của tôi",
  "search.placeholder": "Tìm tên truyện hoặc tác giả trong danh mục...",
  "search.aria": "Tìm truyện",
  "theme.toDark": "Chuyển sang giao diện tối",
  "theme.toLight": "Chuyển sang giao diện sáng",
  "theme.dark": "Tối",
  "theme.light": "Sáng",

  // UserMenu
  "menu.profile": "Thông tin cá nhân",
  "menu.settings": "Cài đặt",
  "menu.bookmarks": "Truyện đánh dấu",
  "menu.history": "Truyện đã đọc",
  "menu.localTxt": "Đọc tệp .TXT cục bộ",
  "menu.rights": "Bản quyền & Báo cáo",
  "menu.logout": "Đăng xuất",
  "menu.deleteAccount": "Xóa tài khoản",
  "menu.deleteConfirm": "Xóa vĩnh viễn tài khoản và toàn bộ tủ truyện của bạn?",
  "menu.cancel": "Hủy",
  "menu.confirmDelete": "Xác nhận xóa",

  // InfoNav
  "info.about": "Về Thong Thả",
  "info.localGuide": "Hướng dẫn dịch",
  "info.copyright": "Chính sách bản quyền",
  "info.contact": "Liên hệ và báo cáo",
  "info.donate": "Ủng hộ Thong Thả",
  "info.feedback": "Góp ý",
  "info.moderation": "Nhật ký kiểm duyệt",

  // Footer
  "footer.explore": "Khám phá Thong Thả",
  "footer.library": "Thư viện truyện",
  "footer.account": "Tài khoản",
  "footer.tagline": "© 2026 Thong Thả · Thư viện truyện chữ đa nguồn",
  "footer.sub": "Trình đọc dịch văn bản ngay trên thiết bị của bạn.",
  "footer.notice1":
    "Chúng tôi tiếp nhận phản ánh về bản quyền, nội dung 18+ và nội dung vi phạm chủ quyền Việt Nam.",
  "footer.notice2":
    "Khi gửi báo cáo, vui lòng kèm đường dẫn tác phẩm và mô tả vấn đề để chúng tôi kiểm tra.",
  "footer.takedown": "Yêu cầu gỡ bỏ",

  // Auth
  "auth.loginTitle": "Đăng nhập",
  "auth.registerTitle": "Tạo tài khoản",
  "auth.accountTitle": "Tài khoản",
  "auth.subtitle": "Đọc tiếp từ chương đang dở và lưu truyện.",
  "auth.emailPlaceholder": "Địa chỉ email",
  "auth.passwordPlaceholder": "Mật khẩu",
  "auth.confirmPlaceholder": "Nhập lại mật khẩu",
  "auth.passwordHint": "Tạo mật khẩu từ 10 đến 128 ký tự.",
  "auth.busy": "Đang xử lý…",
  "auth.or": "hoặc",
  "auth.guest": "Tiếp tục đọc không cần tài khoản",
  "auth.signedInAs": "Bạn đang đăng nhập bằng",
  "auth.openShelf": "Mở tủ truyện",
  "auth.mismatch": "Hai mật khẩu chưa khớp.",

  // Landing
  "home.featured": "Đề cử nổi bật",
  "home.trending": "Đang đọc nhiều",
  "home.newUpdated": "Mới cập nhật",
  "home.completed": "Đã hoàn thành",
  "home.topAuthors": "Tác giả tiêu biểu",
  "home.viewAll": "Xem tất cả",
  "home.allGenres": "Tất cả",
  "home.reportTitle": "Báo cáo & Yêu cầu gỡ",
  "home.reportDesc":
    "Phát hiện tác phẩm vi phạm bản quyền, 18+ hoặc nội dung không phù hợp? Gửi yêu cầu để đội ngũ kiểm tra và gỡ bỏ nhanh.",
  "home.reportSubmit": "Gửi yêu cầu gỡ",
  "home.rightsBannerTitle": "Thong Thả tôn trọng bản quyền",
  "home.rightsBannerDesc":
    "Chúng tôi lọc nội dung 18+ và nội dung vi phạm chủ quyền Việt Nam. Nếu phát hiện tác phẩm vi phạm, bạn có thể gửi báo cáo và yêu cầu gỡ bỏ.",
  "home.filterQuestion": "Chưa tìm thấy truyện ưng ý?",
  "home.findBtn": "Tìm truyện",
  "home.suggest": "Gợi ý",
  "home.suggest1": "Huyền huyễn · Trên 100 chương",
  "home.suggest2": "Đô thị · Đọc ngay",
  "home.namePlaceholder": "Tên truyện, tác giả",
  "home.backToTop": "Lên đầu",

  // Catalog / Search / Library
  "catalog.genre": "Thể loại",
  "catalog.status": "Trạng thái",
  "catalog.chapters": "Số chương",
  "catalog.format": "Hình thức",
  "catalog.sort": "Sắp xếp",
  "catalog.all": "Tất cả",
  "catalog.ongoing": "Đang ra",
  "catalog.finished": "Hoàn thành",
  "catalog.readNow": "Đọc ngay",
  "catalog.textOnly": "Chỉ đọc chữ",
  "catalog.sortPick": "Đề cử",
  "catalog.sortChapters": "Nhiều chương",
  "catalog.sortReads": "Lượt đọc",
  "catalog.sortTitle": "Tên A–Z",
  "catalog.booksCount": "{count} truyện",
  "catalog.searchBtn": "Tìm kiếm",
  "catalog.recent": "Tìm gần đây:",
  "catalog.clear": "Xóa",
  "catalog.prev": "Trước",
  "catalog.next": "Sau",
  "catalog.empty": "Không tìm thấy truyện phù hợp.",

  // BookView
  "book.author": "Tác giả:",
  "book.origTitle": "Tên gốc:",
  "book.chapters": "Chương",
  "book.reads": "Lượt đọc",
  "book.sources": "Nguồn",
  "book.readNow": "Đọc ngay",
  "book.localTxt": "Tệp .TXT",
  "book.addShelf": "Thêm tủ truyện",
  "book.inShelf": "Đã lưu tủ",
  "book.report": "Báo cáo",
  "book.synopsis": "Giới thiệu tác phẩm",
  "book.translateSynopsis": "Dịch văn án trên thiết bị",
  "book.rawSynopsis": "Xem văn án gốc",
  "book.sourcesTitle": "Nguồn truyện",
  "book.toc": "Mục lục",
  "book.refreshToc": "Làm mới mục lục",
  "book.sameAuthor": "Truyện cùng tác giả",

  // ReaderView
  "reader.prev": "‹ Chương trước",
  "reader.toc": "Mục lục",
  "reader.next": "Chương sau ›",
  "reader.translate": "Dịch trên thiết bị",
  "reader.translating": "Đang dịch trên máy bạn…",
  "reader.showRaw": "Xem nguyên văn gốc",
  "reader.report": "Báo cáo bản quyền",
  "reader.save": "Lưu truyện",
  "reader.saved": "Đã lưu",
  "reader.settings": "Cỡ chữ",
  "reader.share": "Chia sẻ",
  "reader.settingsTitle": "Cài đặt hiển thị",
  "reader.bgColor": "Màu nền:",
  "reader.textColor": "Màu chữ:",
  "reader.shadow": "Bóng:",
  "reader.reset": "Đặt lại mặc định",
  "reader.themeLight": "Ban ngày",
  "reader.themeSepia": "Vàng kem",
  "reader.themeDark": "Ban đêm",

  // ShelfView
  "shelf.title": "Tủ truyện của tôi",
  "shelf.bookmarksTab": "Truyện đánh dấu",
  "shelf.historyTab": "Truyện đã đọc",
  "shelf.emptyBookmarks": "Bạn chưa đánh dấu truyện nào.",
  "shelf.emptyHistory": "Bạn chưa đọc truyện nào gần đây.",
  "shelf.continue": "Đọc tiếp",

  // DonateView
  "donate.kicker": "THONG THẢ / 05",
  "donate.h1": "Giữ một ngọn đèn nhỏ cho góc đọc yên tĩnh",
  "donate.lead":
    "Cảm ơn bạn đã chọn dừng chân ở Thong Thả giữa những ngày bận rộn. Chỉ cần bạn mở một chương truyện, mỉm cười trước một câu chữ đẹp và cảm thấy lòng nhẹ đi đôi chút — thế là đủ để chúng mình thấy mọi công sức đều thật xứng đáng.",
  "donate.quote":
    "“Một trang sách sạch sẽ, không tiếng ồn, để ai ghé qua cũng có thể đọc chậm rãi và thong thả như chính cái tên của nó.”",
  "donate.quoteBy": "— Góc nhỏ Thong Thả",
  "donate.teaTitle": "Mời chúng mình một tách trà ấm",
  "donate.teaBody":
    "Thong Thả được nuôi dưỡng với mong muốn trở thành một thư viện thuần chữ thật nhẹ, sạch và miễn phí. Mọi sự đóng góp đều hoàn toàn tùy tâm — không có mức cố định, cũng không phân biệt ít nhiều. Một tấm lòng nhỏ của bạn cũng đủ tiếp thêm hơi ấm để chúng mình duy trì máy chủ, chăm chút bộ từ điển và hoàn thiện trình đọc mỗi ngày.",
  "donate.qrCaption": "Quét mã bằng ứng dụng ngân hàng hoặc ví điện tử",
  "donate.bankTitle": "Thông tin chuyển khoản",
  "donate.bankSub": "Cảm ơn bạn rất nhiều!",
  "donate.copy": "Chép",
  "donate.copied": "Đã chép",
  "donate.useTitle": "Tấm lòng của bạn được dùng để làm gì?",
  "donate.use1":
    "Duy trì máy chủ danh mục và tốc độ tìm kiếm ổn định vào giờ cao điểm mỗi tối.",
  "donate.use2":
    "Nâng cấp bộ từ điển và trình đọc dịch cục bộ để chữ nghĩa ngày càng mượt mà trên thiết bị của bạn.",
  "donate.use3":
    "Giữ cho Thong Thả luôn gọn gàng, tĩnh lặng và tôn trọng trải nghiệm của người đọc.",
  "donate.closingTitle": "Và nếu hôm nay bạn chỉ ghé đọc thôi…",
  "donate.closingBody":
    "Cũng chẳng sao cả! Bạn cứ thoải mái chọn một cuốn truyện hay, pha một ly nước ấm và tận hưởng khoảng thời gian của riêng mình. Nếu thấy Thong Thả dễ chịu, chỉ cần giới thiệu cho một người bạn cùng mê truyện chữ — đó đã là sự ủng hộ ngọt ngào nhất rồi.",
  "donate.backLibrary": "Quay lại thư viện truyện →",

  // FeedbackView
  "feedback.kicker": "THONG THẢ / 06",
  "feedback.h1": "Góp ý cho Thong Thả",
  "feedback.lead":
    "Mỗi góp ý nhỏ từ bạn — dù là một nút bấm chưa thuận tay, một lỗi hiển thị hay một ý tưởng hay cho trình đọc — đều giúp góc đọc này trở nên dễ chịu hơn mỗi ngày.",
  "feedback.cardTitle": "Gửi lời nhắn tới đội ngũ",
  "feedback.cardNote":
    "Biểu mẫu này gửi riêng tư trực tiếp đến quản trị viên (không hiển thị công khai). Nếu cần báo cáo vi phạm bản quyền hoặc nội dung cần gỡ bỏ, bạn vui lòng dùng mục",
  "feedback.cardNoteTail": "để được xử lý ưu tiên.",
  "feedback.topicLabel": "Chủ đề góp ý",
  "feedback.nameLabel": "Tên của bạn (không bắt buộc)",
  "feedback.namePlaceholder": "Ví dụ: Minh, Bạn đọc quen…",
  "feedback.contactLabel": "Email / Telegram phản hồi (không bắt buộc)",
  "feedback.contactPlaceholder": "Để chúng mình nhắn lại khi đã sửa xong",
  "feedback.msgLabel": "Nội dung góp ý *",
  "feedback.msgPlaceholder":
    "Bạn thấy chỗ nào chưa ổn hoặc muốn Thong Thả cải thiện thêm điều gì?",
  "feedback.submit": "Gửi góp ý",
  "feedback.submitting": "Đang gửi…",
  "feedback.orDirect": "Hoặc nhắn trực tiếp qua",
  "feedback.emptyErr": "Vui lòng nhập nội dung góp ý của bạn.",
  "feedback.sentOk":
    "Cảm ơn bạn rất nhiều! Góp ý của bạn đã được lưu và gửi tới đội ngũ Thong Thả.",
} as const;

export type TranslationKey = keyof typeof VI;

const EN: Record<TranslationKey, string> = {
  "brand.name": "Thong Thả",
  "brand.tagline": "Text-Only Catalog & Local Reader",
  "nav.home": "Home",
  "nav.library": "Library",
  "nav.allBooks": "All Books",
  "nav.rank": "Rankings",
  "nav.completed": "Completed",
  "nav.donate": "Donate",
  "nav.feedback": "Feedback",
  "nav.copyright": "Copyright",
  "nav.search": "Search",
  "nav.quickSearch": "Quick Search",
  "nav.shelf": "Bookshelf",
  "nav.categories": "Categories",
  "nav.login": "Sign in",
  "nav.register": "Sign up",
  "nav.myAccount": "My Account",
  "search.placeholder": "Search title or author in catalog...",
  "search.aria": "Search books",
  "theme.toDark": "Switch to dark mode",
  "theme.toLight": "Switch to light mode",
  "theme.dark": "Dark",
  "theme.light": "Light",

  "menu.profile": "Profile",
  "menu.settings": "Settings",
  "menu.bookmarks": "Bookmarks",
  "menu.history": "Reading History",
  "menu.localTxt": "Local .TXT Reader",
  "menu.rights": "Copyright & Reports",
  "menu.logout": "Sign out",
  "menu.deleteAccount": "Delete account",
  "menu.deleteConfirm": "Permanently delete your account and entire bookshelf?",
  "menu.cancel": "Cancel",
  "menu.confirmDelete": "Confirm delete",

  "info.about": "About Thong Thả",
  "info.localGuide": "Translation Guide",
  "info.copyright": "Copyright Policy",
  "info.contact": "Contact & Reports",
  "info.donate": "Support Thong Thả",
  "info.feedback": "Feedback",
  "info.moderation": "Moderation Log",

  "footer.explore": "Explore Thong Thả",
  "footer.library": "Book Library",
  "footer.account": "Account",
  "footer.tagline": "© 2026 Thong Thả · Multi-Source Text Novel Catalog",
  "footer.sub": "Client-side text translation running directly on your device.",
  "footer.notice1":
    "We accept copyright, adult content (18+), and Vietnamese sovereignty violation reports.",
  "footer.notice2":
    "Please include the book URL and a brief description so our team can review promptly.",
  "footer.takedown": "Request Takedown",

  "auth.loginTitle": "Sign in",
  "auth.registerTitle": "Create account",
  "auth.accountTitle": "Account",
  "auth.subtitle": "Resume where you left off and save your favorite books.",
  "auth.emailPlaceholder": "Email address",
  "auth.passwordPlaceholder": "Password",
  "auth.confirmPlaceholder": "Confirm password",
  "auth.passwordHint": "Choose a password between 10 and 128 characters.",
  "auth.busy": "Processing…",
  "auth.or": "or",
  "auth.guest": "Continue reading without an account",
  "auth.signedInAs": "Signed in as",
  "auth.openShelf": "Open bookshelf",
  "auth.mismatch": "Passwords do not match.",

  "home.featured": "Featured Picks",
  "home.trending": "Trending Now",
  "home.newUpdated": "Recently Updated",
  "home.completed": "Completed Works",
  "home.topAuthors": "Featured Authors",
  "home.viewAll": "View all",
  "home.allGenres": "All",
  "home.reportTitle": "Report & Takedown",
  "home.reportDesc":
    "Spot a copyright issue, 18+ content, or inappropriate work? Submit a request for fast review and removal.",
  "home.reportSubmit": "Submit takedown",
  "home.rightsBannerTitle": "Thong Thả respects copyright",
  "home.rightsBannerDesc":
    "We filter 18+ content and content violating Vietnamese sovereignty. If you find a violating title, please submit a takedown report.",
  "home.filterQuestion": "Haven't found a book yet?",
  "home.findBtn": "Find books",
  "home.suggest": "Suggested",
  "home.suggest1": "Fantasy · 100+ chapters",
  "home.suggest2": "Urban · Readable",
  "home.namePlaceholder": "Title or author",
  "home.backToTop": "Top",

  "catalog.genre": "Genre",
  "catalog.status": "Status",
  "catalog.chapters": "Chapters",
  "catalog.format": "Format",
  "catalog.sort": "Sort",
  "catalog.all": "All",
  "catalog.ongoing": "Ongoing",
  "catalog.finished": "Completed",
  "catalog.readNow": "Readable",
  "catalog.textOnly": "Text only",
  "catalog.sortPick": "Featured",
  "catalog.sortChapters": "Most chapters",
  "catalog.sortReads": "Most read",
  "catalog.sortTitle": "Title A–Z",
  "catalog.booksCount": "{count} books",
  "catalog.searchBtn": "Search",
  "catalog.recent": "Recent:",
  "catalog.clear": "Clear",
  "catalog.prev": "Prev",
  "catalog.next": "Next",
  "catalog.empty": "No matching books found.",

  "book.author": "Author:",
  "book.origTitle": "Original:",
  "book.chapters": "Chapters",
  "book.reads": "Reads",
  "book.sources": "Sources",
  "book.readNow": "Read now",
  "book.localTxt": "Local .TXT",
  "book.addShelf": "Bookmark",
  "book.inShelf": "Bookmarked",
  "book.report": "Report",
  "book.synopsis": "Synopsis",
  "book.translateSynopsis": "Translate on device",
  "book.rawSynopsis": "Show original",
  "book.sourcesTitle": "Mirror Sources",
  "book.toc": "Table of Contents",
  "book.refreshToc": "Refresh TOC",
  "book.sameAuthor": "More by this author",

  "reader.prev": "‹ Previous",
  "reader.toc": "Contents",
  "reader.next": "Next ›",
  "reader.translate": "Translate on device",
  "reader.translating": "Translating locally…",
  "reader.showRaw": "Show original text",
  "reader.report": "Report copyright",
  "reader.save": "Bookmark",
  "reader.saved": "Saved",
  "reader.settings": "Display",
  "reader.share": "Share",
  "reader.settingsTitle": "Display Settings",
  "reader.bgColor": "Background:",
  "reader.textColor": "Text color:",
  "reader.shadow": "Shadow:",
  "reader.reset": "Reset defaults",
  "reader.themeLight": "Day",
  "reader.themeSepia": "Sepia",
  "reader.themeDark": "Night",

  "shelf.title": "My Bookshelf",
  "shelf.bookmarksTab": "Bookmarked",
  "shelf.historyTab": "Reading History",
  "shelf.emptyBookmarks": "You haven't bookmarked any books yet.",
  "shelf.emptyHistory": "No recent reading history yet.",
  "shelf.continue": "Continue",

  "donate.kicker": "THONG THẢ / 05",
  "donate.h1": "Keep a warm light on for this quiet reading corner",
  "donate.lead":
    "Thank you for pausing at Thong Thả on a busy day. Opening a chapter, smiling at a well-written line, and letting the evening slow down — that alone makes all our work worthwhile.",
  "donate.quote":
    "“A clean, quiet page without noise, so anyone who stops by can read slowly and unhurriedly — true to the name Thong Thả.”",
  "donate.quoteBy": "— The Thong Thả Corner",
  "donate.teaTitle": "Treat us to a warm cup of tea",
  "donate.teaBody":
    "Thong Thả is built to stay light, clean, and free. Every contribution is completely voluntary — no fixed tiers, no expectations. Even a small gesture helps keep our catalog servers fast, dictionaries refined, and reading tools improving every day.",
  "donate.qrCaption": "Scan with your banking app or e-wallet",
  "donate.bankTitle": "Bank Transfer Details",
  "donate.bankSub": "Thank you so much!",
  "donate.copy": "Copy",
  "donate.copied": "Copied",
  "donate.useTitle": "How your support helps",
  "donate.use1":
    "Keeps the catalog servers and search fast during peak evening reading hours.",
  "donate.use2":
    "Improves local dictionary bundles and client-side translation quality on your device.",
  "donate.use3":
    "Keeps Thong Thả uncluttered, peaceful, and respectful of readers.",
  "donate.closingTitle": "And if you only came to read today…",
  "donate.closingBody":
    "That is completely wonderful! Pick a story you love, make yourself a warm drink, and enjoy your time. Sharing Thong Thả with a fellow book lover is already the sweetest support we could ask for.",
  "donate.backLibrary": "Back to library →",

  "feedback.kicker": "THONG THẢ / 06",
  "feedback.h1": "Send Feedback",
  "feedback.lead":
    "Every note from you — whether an awkward button, a layout bug, or a feature idea for the reader — helps make this corner nicer every day.",
  "feedback.cardTitle": "Message the team",
  "feedback.cardNote":
    "This form is sent privately to our team (never posted publicly). For copyright or takedown requests, please use",
  "feedback.cardNoteTail": "for priority handling.",
  "feedback.topicLabel": "Topic",
  "feedback.nameLabel": "Your name (optional)",
  "feedback.namePlaceholder": "e.g., Alex, Regular reader…",
  "feedback.contactLabel": "Email / Telegram for reply (optional)",
  "feedback.contactPlaceholder": "So we can let you know once fixed",
  "feedback.msgLabel": "Your feedback *",
  "feedback.msgPlaceholder":
    "What feels off, or what would you love to see improved on Thong Thả?",
  "feedback.submit": "Send feedback",
  "feedback.submitting": "Sending…",
  "feedback.orDirect": "Or reach us directly via",
  "feedback.emptyErr": "Please enter your feedback message.",
  "feedback.sentOk":
    "Thank you! Your feedback has been saved and delivered to the Thong Thả team.",
};

const ZH: Record<TranslationKey, string> = {
  "brand.name": "Thong Thả",
  "brand.tagline": "纯文字书目 · 本地阅读翻译",
  "nav.home": "首页",
  "nav.library": "书库",
  "nav.allBooks": "全部作品",
  "nav.rank": "排行榜",
  "nav.completed": "已完结",
  "nav.donate": "打赏支持",
  "nav.feedback": "意见反馈",
  "nav.copyright": "版权声明",
  "nav.search": "搜索",
  "nav.quickSearch": "快速搜索",
  "nav.shelf": "书架",
  "nav.categories": "作品分类",
  "nav.login": "登录",
  "nav.register": "注册",
  "nav.myAccount": "我的账号",
  "search.placeholder": "搜索书名或作者...",
  "search.aria": "搜索小说",
  "theme.toDark": "切换至深色模式",
  "theme.toLight": "切换至浅色模式",
  "theme.dark": "深色",
  "theme.light": "浅色",

  "menu.profile": "个人资料",
  "menu.settings": "设置",
  "menu.bookmarks": "收藏书架",
  "menu.history": "阅读记录",
  "menu.localTxt": "本地 .TXT 阅读",
  "menu.rights": "版权与举报",
  "menu.logout": "退出登录",
  "menu.deleteAccount": "注销账号",
  "menu.deleteConfirm": "确定要永久删除您的账号和全部书架记录吗？",
  "menu.cancel": "取消",
  "menu.confirmDelete": "确认删除",

  "info.about": "关于 Thong Thả",
  "info.localGuide": "本地翻译指南",
  "info.copyright": "版权政策",
  "info.contact": "联系与举报",
  "info.donate": "支持 Thong Thả",
  "info.feedback": "意见反馈",
  "info.moderation": "审核拦截日志",

  "footer.explore": "探索 Thong Thả",
  "footer.library": "小说书库",
  "footer.account": "我的账号",
  "footer.tagline": "© 2026 Thong Thả · 多源纯文字小说目录",
  "footer.sub": "文本翻译完全在您的设备本地运行。",
  "footer.notice1":
    "我们受理版权侵权、18+ 成人内容及涉及越南主权违规内容的举报。",
  "footer.notice2": "提交举报时请附上作品链接和简要说明，以便及时核查。",
  "footer.takedown": "申请下架",

  "auth.loginTitle": "登录",
  "auth.registerTitle": "注册账号",
  "auth.accountTitle": "账号",
  "auth.subtitle": "续读未完章节，同步收藏您喜爱的作品。",
  "auth.emailPlaceholder": "电子邮箱",
  "auth.passwordPlaceholder": "密码",
  "auth.confirmPlaceholder": "确认密码",
  "auth.passwordHint": "请设置 10 至 128 位字符的密码。",
  "auth.busy": "处理中…",
  "auth.or": "或",
  "auth.guest": "无需账号继续阅读",
  "auth.signedInAs": "当前登录账号",
  "auth.openShelf": "打开书架",
  "auth.mismatch": "两次输入的密码不一致。",

  "home.featured": "精选推荐",
  "home.trending": "热门阅读",
  "home.newUpdated": "最近更新",
  "home.completed": "完本佳作",
  "home.topAuthors": "人气作者",
  "home.viewAll": "查看全部",
  "home.allGenres": "全部",
  "home.reportTitle": "举报与下架申请",
  "home.reportDesc":
    "如发现版权问题、18+ 或不当内容，请提交申请，我们将尽快核查处理。",
  "home.reportSubmit": "提交下架申请",
  "home.rightsBannerTitle": "Thong Thả 尊重版权",
  "home.rightsBannerDesc":
    "我们过滤 18+ 及违规内容。如发现侵权作品，欢迎随时提交举报与下架申请。",
  "home.filterQuestion": "还没找到喜欢的书？",
  "home.findBtn": "找书",
  "home.suggest": "推荐",
  "home.suggest1": "玄幻 · 100章以上",
  "home.suggest2": "都市 · 可阅读",
  "home.namePlaceholder": "书名、作者",
  "home.backToTop": "顶部",

  "catalog.genre": "分类",
  "catalog.status": "状态",
  "catalog.chapters": "章节数",
  "catalog.format": "形式",
  "catalog.sort": "排序",
  "catalog.all": "全部",
  "catalog.ongoing": "连载中",
  "catalog.finished": "已完结",
  "catalog.readNow": "可阅读",
  "catalog.textOnly": "仅文字",
  "catalog.sortPick": "推荐",
  "catalog.sortChapters": "章节最多",
  "catalog.sortReads": "阅读最多",
  "catalog.sortTitle": "名称 A–Z",
  "catalog.booksCount": "{count} 部作品",
  "catalog.searchBtn": "搜索",
  "catalog.recent": "最近搜索：",
  "catalog.clear": "清空",
  "catalog.prev": "上一页",
  "catalog.next": "下一页",
  "catalog.empty": "未找到符合条件的作品。",

  "book.author": "作者：",
  "book.origTitle": "原名：",
  "book.chapters": "章节",
  "book.reads": "阅读",
  "book.sources": "书源",
  "book.readNow": "开始阅读",
  "book.localTxt": "本地 .TXT",
  "book.addShelf": "加入书架",
  "book.inShelf": "已在书架",
  "book.report": "举报",
  "book.synopsis": "作品简介",
  "book.translateSynopsis": "本地翻译简介",
  "book.rawSynopsis": "查看原文简介",
  "book.sourcesTitle": "书源切换",
  "book.toc": "目录",
  "book.refreshToc": "刷新目录",
  "book.sameAuthor": "作者其他作品",

  "reader.prev": "‹ 上一章",
  "reader.toc": "目录",
  "reader.next": "下一章 ›",
  "reader.translate": "设备本地翻译",
  "reader.translating": "本地翻译中…",
  "reader.showRaw": "查看原文",
  "reader.report": "版权举报",
  "reader.save": "加入书架",
  "reader.saved": "已收藏",
  "reader.settings": "设置",
  "reader.share": "分享",
  "reader.settingsTitle": "阅读显示设置",
  "reader.bgColor": "背景色：",
  "reader.textColor": "字体色：",
  "reader.shadow": "阴影：",
  "reader.reset": "恢复默认",
  "reader.themeLight": "日间",
  "reader.themeSepia": "护眼",
  "reader.themeDark": "夜间",

  "shelf.title": "我的书架",
  "shelf.bookmarksTab": "收藏作品",
  "shelf.historyTab": "阅读历史",
  "shelf.emptyBookmarks": "您还没有收藏任何作品。",
  "shelf.emptyHistory": "暂无最近阅读记录。",
  "shelf.continue": "继续阅读",

  "donate.kicker": "THONG THẢ / 05",
  "donate.h1": "为这片安静的阅读角落留一盏暖灯",
  "donate.lead":
    "感谢您在忙碌的一天中停步于 Thong Thả。只要您翻开一章文字、会心一笑、让夜晚慢下来一点点——对我们而言，所有的付出便已足够值得。",
  "donate.quote":
    "“一页干净安静的文字，没有喧嚣，让每一位来访者都能如其名般从容慢读。”",
  "donate.quoteBy": "— Thong Thả 阅读角落",
  "donate.teaTitle": "请我们喝一杯热茶",
  "donate.teaBody":
    "Thong Thả 希望始终保持轻盈、干净与免费。所有支持完全随心自愿，不设固定金额，也不分多少。您的一份心意，就能帮助我们维持服务器稳定、打磨词典并持续优化阅读体验。",
  "donate.qrCaption": "使用银行 App 或电子钱包扫码支持",
  "donate.bankTitle": "转账信息",
  "donate.bankSub": "非常感谢您的支持！",
  "donate.copy": "复制",
  "donate.copied": "已复制",
  "donate.useTitle": "您的心意将用于何处？",
  "donate.use1": "保障书目服务器与夜间高峰期搜索的流畅稳定。",
  "donate.use2": "持续升级本地词典与设备端阅读翻译体验。",
  "donate.use3": "保持页面简洁安静，始终尊重读者的阅读感受。",
  "donate.closingTitle": "如果今天您只是来看看书……",
  "donate.closingBody":
    "那也完全没关系！挑一本喜欢的故事，泡一杯热茶，安心享受属于自己的时光。若觉得这里舒心，随手分享给同样爱读书的朋友，就已经是最温暖的支持了。",
  "donate.backLibrary": "返回书库 →",

  "feedback.kicker": "THONG THẢ / 06",
  "feedback.h1": "意见与建议",
  "feedback.lead":
    "您的每一条小建议——无论是顺手度、排版细节，还是阅读器的新想法——都在帮助这个角落一天天变得更好。",
  "feedback.cardTitle": "给团队留言",
  "feedback.cardNote":
    "此表单仅私密发送给管理员（不会公开显示）。如需提交版权或下架申请，请前往",
  "feedback.cardNoteTail": "以便优先处理。",
  "feedback.topicLabel": "反馈主题",
  "feedback.nameLabel": "您的称呼（选填）",
  "feedback.namePlaceholder": "例如：书友、小明…",
  "feedback.contactLabel": "回复邮箱 / Telegram（选填）",
  "feedback.contactPlaceholder": "方便我们在修复后告知您",
  "feedback.msgLabel": "反馈内容 *",
  "feedback.msgPlaceholder":
    "您觉得哪里不够顺手，或希望 Thong Thả 增加什么功能？",
  "feedback.submit": "提交反馈",
  "feedback.submitting": "提交中…",
  "feedback.orDirect": "或直接联系",
  "feedback.emptyErr": "请输入您的反馈内容。",
  "feedback.sentOk": "非常感谢！您的反馈已保存并发送至 Thong Thả 团队。",
};

const DICTIONARIES: Record<Locale, Record<TranslationKey, string>> = {
  vi: VI,
  en: EN,
  zh: ZH,
};

const GENRE_MAP: Record<string, { en: string; zh: string }> = {
  "Huyền huyễn": { en: "Fantasy", zh: "玄幻" },
  "Ngôn tình": { en: "Romance", zh: "言情" },
  "Tiên hiệp": { en: "Xianxia", zh: "仙侠" },
  "Võ hiệp, tiên hiệp": { en: "Wuxia & Xianxia", zh: "武侠仙侠" },
  "Khoa huyễn": { en: "Sci-Fi", zh: "科幻" },
  "Khoa học viễn tưởng": { en: "Sci-Fi", zh: "科幻" },
  "Võng du": { en: "Gaming", zh: "网游" },
  "Đô thị": { en: "Urban", zh: "都市" },
  "Đồng nhân": { en: "Fanfiction", zh: "同人" },
  "Văn học": { en: "Literature", zh: "文学" },
  Khác: { en: "Other", zh: "其他" },
  "Tất cả": { en: "All", zh: "全部" },
  "Hoàn thành": { en: "Completed", zh: "完结" },
};

const STATUS_MAP: Record<string, { en: string; zh: string }> = {
  "Đang ra": { en: "Ongoing", zh: "连载" },
  "Hoàn thành": { en: "Completed", zh: "完结" },
  "Đã hoàn thành": { en: "Completed", zh: "已完结" },
};

type I18nContextValue = {
  locale: Locale;
  setLocale: (next: Locale) => void;
  t: (key: TranslationKey, vars?: Record<string, string | number>) => string;
  tGenre: (genre?: string) => string;
  tStatus: (status?: string) => string;
};

const I18nContext = createContext<I18nContextValue>({
  locale: "vi",
  setLocale: () => {},
  t: (key) => VI[key] ?? key,
  tGenre: (g) => g || "",
  tStatus: (s) => s || "",
});

const STORAGE_KEY = "thongtha-locale";

function readInitialLocale(): Locale {
  if (typeof window === "undefined") return "vi";
  try {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (saved === "vi" || saved === "en" || saved === "zh") return saved;
  } catch {
    // ignore
  }
  return "vi";
}

export function I18nProvider({ children }: { children: ReactNode }) {
  const [locale, setLocaleState] = useState<Locale>(readInitialLocale);

  useEffect(() => {
    document.documentElement.lang = locale;
    try {
      localStorage.setItem(STORAGE_KEY, locale);
    } catch {
      // ignore
    }
  }, [locale]);

  const value = useMemo<I18nContextValue>(() => {
    const dict = DICTIONARIES[locale] || VI;
    return {
      locale,
      setLocale: setLocaleState,
      t: (key, vars) => {
        let str: string = dict[key] ?? VI[key] ?? key;
        if (vars) {
          for (const [k, v] of Object.entries(vars)) {
            str = str.split(`{${k}}`).join(String(v));
          }
        }
        return str;
      },
      tGenre: (genre) => {
        if (!genre) return "";
        if (locale === "vi") return genre;
        return GENRE_MAP[genre]?.[locale] || genre;
      },
      tStatus: (status) => {
        if (!status) return "";
        if (locale === "vi") return status;
        return STATUS_MAP[status]?.[locale] || status;
      },
    };
  }, [locale]);

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>;
}

export function useI18n() {
  return useContext(I18nContext);
}
