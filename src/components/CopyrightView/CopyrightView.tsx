import { InfoNav } from "../InfoNav";
import { useEffect, useState } from "react";
import { Topbar } from "../Topbar/Topbar";
import { Footer } from "../Footer/Footer";
import { MobileSubHeader } from "../MobileShell/MobileSubHeader";
import { MobileInfoTabs } from "../MobileShell/MobileInfoTabs";
import { MobileFooter } from "../MobileShell/MobileFooter";
import { useIsMobileViewport } from "../../lib/useIsMobile";
import {
  fetchPolicy,
  submitTakedown,
  type SystemPolicy,
  type TakedownResponse,
} from "../../lib/api";
import type { PageProps } from "../../App";
import "../LandingPage/styles.css";
import "../MobileShell/mobileInner.css";
import "./copyright.css";

const DEFAULT_POLICY: SystemPolicy = {
  allowServerStream: true,
  zeroStorage: true,
  r2ChapterCache: false,
  clientTranslationOnly: true,
  audioEnabled: false,
  textOnlyCatalog: false,
  coverImagesEnabled: true,
  copiedSynopsisEnabled: false,
  publicEmbedEnabled: false,
  socialFeaturesEnabled: false,
  commercialPaywall: false,
  safetyFirewallEnabled: true,
  takedownSlaHours: 24,
  contactEmail: "ismethanhtung1@gmail.com",
  legalFramework: [
    "Luật Sở hữu trí tuệ (sửa đổi 2022 & Luật 131/2025/QH15)",
    "Nghị định 17/2023/NĐ-CP & Nghị định 341/2025/NĐ-CP",
    "Bộ luật Hình sự 2015 (Điều 225, 326, 344)",
    "Luật Xuất bản 2012 & Luật An ninh mạng 2018",
    "Nghị định 147/2024/NĐ-CP (không vận hành tính năng Mạng xã hội)",
    "Luật Bảo vệ dữ liệu cá nhân 91/2025/QH15",
  ],
};

const ROLE_MATRIX = [
  { component: "Người khởi tạo yêu cầu", value: "Người dùng", kind: "user" },
  {
    component: "Người lựa chọn tác phẩm / tài liệu",
    value: "Người dùng (chọn từ danh mục dữ kiện hoặc tự mở tệp .TXT trên máy)",
    kind: "user",
  },
  { component: "Người lựa chọn chương", value: "Người dùng", kind: "user" },
  {
    component: "Người nhận dữ liệu",
    value: "Chính người vừa yêu cầu",
    kind: "user",
  },
  {
    component: "Server tự động crawl lưu trữ nội dung chương truyện",
    value:
      "Không (chỉ lập chỉ mục dữ kiện tên/tác giả/mục lục, không lưu nội dung chương hay bản dịch)",
    kind: "no",
  },
  {
    component: "Server tự động tải chương tiếp theo (prefetch)",
    value: "Không",
    kind: "no",
  },
  {
    component: "Server quét lọc nội dung cấm (Chủ quyền / 18+) trên RAM",
    value:
      "Có (tự động chặn HTTP 451 để tuân thủ Luật An ninh mạng & Điều 326 BLHS)",
    kind: "yes",
  },
  {
    component: "Server chỉnh sửa nội dung sáng tạo",
    value: "Không",
    kind: "no",
  },
  {
    component: "Server thực hiện dịch thuật chương",
    value: "Không",
    kind: "no",
  },
  {
    component: "Server lưu nội dung chương / bản dịch (DB / R2)",
    value: "Không",
    kind: "no",
  },
  {
    component: "Server hoặc CDN cache nội dung chương",
    value: "Không (Cache-Control: private, no-store)",
    kind: "no",
  },
  {
    component: "Server chia sẻ response chương cho người khác",
    value: "Không",
    kind: "no",
  },
  {
    component: "Trình duyệt phân tích tệp cục bộ (.TXT / văn bản dán)",
    value: "Có (100% chạy trên thiết bị người dùng qua File API)",
    kind: "yes",
  },
  {
    component: "Trình duyệt thực hiện dịch",
    value:
      "Có (100% cục bộ bằng Web Worker; lần đầu mặc định nguyên văn, khi người dùng nhấn Dịch 1 lần sẽ nhớ tùy chọn trong localStorage và luôn có nút về nguyên văn)",
    kind: "yes",
  },
];

const SEVEN_LAYERS = [
  {
    code: "Lớp 1",
    title: "Tường lửa An toàn Nội dung trên RAM (Chủ quyền & 18+)",
    desc: "Mọi văn bản đi qua bộ nhớ tạm (RAM) đều được quét tự động để hủy tức thì (HTTP 451) các nội dung vi phạm chủ quyền lãnh thổ Việt Nam và nội dung đồi trụy 18+. Các nguồn chuyên nội dung nhạy cảm và kho TXT trọn bộ đã bị tắt hoàn toàn.",
  },
  {
    code: "Lớp 2",
    title: "Danh sách chặn Bản quyền Việt Nam & Tạm ẩn tức thời (< 24h)",
    desc: "Chặn trước các tác phẩm đã có đơn vị mua bản quyền phát hành tại Việt Nam trong bảng rights_blacklist. Khi nhận yêu cầu hợp lệ qua biểu mẫu bên dưới, hệ thống tự động tạm ngưng truy cập tác phẩm ngay lập tức.",
  },
  {
    code: "Lớp 3",
    title: "Không vượt Paywall VIP & Không phá biện pháp bảo vệ công nghệ",
    desc: "Hệ thống tuyệt đối không giải mã font, không dùng tài khoản VIP dùng chung, không vượt rào tường lửa hay các biện pháp công nghệ hữu hiệu bảo vệ quyền tác giả theo Điều 28 Luật Sở hữu trí tuệ.",
  },
  {
    code: "Lớp 4",
    title:
      "Dữ Kiện Tối Giản (Không Lưu Tệp Ảnh Bìa, Không Lưu Văn Án, Không Audio)",
    desc: "Hệ thống không tải hay lưu trữ tệp ảnh bìa gốc trên máy chủ/R2 (`/api/books/*/cover` trả 410 Gone), không lưu văn án sao chép dài và đã gỡ bỏ hoàn toàn tính năng âm thanh (Audio/TTS). Chuỗi liên kết ảnh ngoài (`cover_url`) có thể được trình duyệt hiển thị trực tiếp (kèm khung bìa chữ dự phòng khi thiếu hoặc lỗi tải).",
  },
  {
    code: "Lớp 5",
    title: "Zero-Storage Tuyệt đối trên Máy chủ & CDN",
    desc: "Máy chủ không lưu bất kỳ nội dung chương hay bản dịch nào trong MySQL, Cloudflare R2, Redis hay bộ nhớ đệm CDN (ép buộc Cache-Control: private, no-store). Dữ liệu trung chuyển trên RAM được giải phóng ngay khi kết thúc phản hồi.",
  },
  {
    code: "Lớp 6",
    title: "Dịch 100% Cục bộ trên Thiết bị Người dùng (Opt-in ghi nhớ cục bộ)",
    desc: "Máy chủ không thực hiện dịch thuật và luôn trả nguyên văn tiếng Trung. Lần đầu mở trang sẽ mặc định hiện nguyên văn; khi người dùng chủ động nhấn nút Dịch, Web Worker ngay trên trình duyệt nạp bộ từ điển cục bộ để chuyển ngữ trên RAM của tab và ghi nhớ tùy chọn bật dịch trong localStorage cho các lần đọc sau (luôn có nút chuyển về nguyên văn bất cứ lúc nào).",
  },
  {
    code: "Lớp 7",
    title:
      "Phi thương mại, Không Mạng xã hội tự do & Quyền Xóa Dữ liệu Cá nhân",
    desc: "Không bán vật phẩm ảo (Linh thạch), không thu phí mở khóa chương. Tắt bình luận, đánh giá, diễn đàn và nhúng link công khai theo Nghị định 147/2024/NĐ-CP. Người dùng có quyền xóa toàn bộ tài khoản và dữ liệu cá nhân theo Luật 91/2025/QH15.",
  },
];

export function CopyrightView({
  active,
  contact = false,
}: PageProps & { contact?: boolean }) {
  const isMobile = useIsMobileViewport(768);
  const [policy, setPolicy] = useState<SystemPolicy>(DEFAULT_POLICY);
  const [novelId, setNovelId] = useState("");
  const [targetUrl, setTargetUrl] = useState("");
  const [title, setTitle] = useState("");
  const [claimantName, setClaimantName] = useState("");
  const [claimantEmail, setClaimantEmail] = useState("");
  const [organization, setOrganization] = useState("");
  const [officialUrl, setOfficialUrl] = useState("");
  const [proofNote, setProofNote] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [errorMsg, setErrorMsg] = useState("");
  const [result, setResult] = useState<TakedownResponse | null>(null);

  useEffect(() => {
    document.title = contact
      ? "Liên hệ và báo cáo vi phạm · Thong Thả"
      : "Chính sách bản quyền · Thong Thả";
    const hash = window.location.hash;
    if (hash) document.getElementById(hash.slice(1))?.scrollIntoView();
    const sp = new URLSearchParams(window.location.search);
    const nid = sp.get("novel");
    const t = sp.get("title");
    if (nid && /^\d+$/.test(nid)) {
      setNovelId(nid);
      setTargetUrl(`${window.location.origin}/truyen/${nid}`);
    }
    if (t) setTitle(t);

    fetchPolicy()
      .then((p) => setPolicy(p))
      .catch(() => {});
  }, [contact]);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (submitting) return;
    setErrorMsg("");
    setResult(null);
    if (!novelId.trim() && !targetUrl.trim() && !title.trim()) {
      setErrorMsg("Hãy nhập mã truyện, liên kết hoặc tên tác phẩm.");
      return;
    }
    setSubmitting(true);
    try {
      const res = await submitTakedown({
        novelId: novelId && /^\d+$/.test(novelId) ? Number(novelId) : undefined,
        targetUrl: targetUrl.trim() || undefined,
        title: title.trim() || undefined,
        claimantName: claimantName.trim(),
        claimantEmail: claimantEmail.trim(),
        organization: organization.trim() || undefined,
        officialUrl: officialUrl.trim() || undefined,
        proofNote: proofNote.trim(),
      });
      setResult(res);
      setProofNote("");
    } catch (err) {
      setErrorMsg(
        err instanceof Error
          ? err.message
          : "Không thể gửi yêu cầu lúc này. Vui lòng liên hệ email bản quyền.",
      );
    } finally {
      setSubmitting(false);
    }
  }

  const liveChecks = [
    {
      label: "Lưu trữ nội dung chương (DB / R2 / CDN)",
      value: policy.zeroStorage ? "KHÔNG LƯU (Zero-Storage)" : "Đang kiểm tra",
      ok: policy.zeroStorage && !policy.r2ChapterCache,
    },
    {
      label: "Dịch thuật",
      value: policy.clientTranslationOnly
        ? "100% Cục bộ trên trình duyệt người dùng (Web Worker)"
        : "Máy chủ",
      ok: policy.clientTranslationOnly,
    },
    {
      label: "Âm thanh / Audio / TTS",
      value: policy.audioEnabled ? "Đang bật" : "ĐÃ TẮT HOÀN TOÀN",
      ok: !policy.audioEnabled,
    },
    {
      label: "Lưu trữ tệp ảnh bìa & Văn án trong DB",
      value: !policy.copiedSynopsisEnabled
        ? policy.coverImagesEnabled
          ? "KHÔNG LƯU TỆP (410 Gone; hiển thị tạm liên kết ngoài cover_url; văn án chỉ qua RAM)"
          : "ĐÃ GỠ BỎ (0 ảnh bìa; văn án chỉ tải tạm qua RAM không lưu DB)"
        : "Đang bật",
      ok: !policy.copiedSynopsisEnabled,
    },
    {
      label: "Bình luận / Diễn đàn / Nhúng link công khai",
      value:
        !policy.socialFeaturesEnabled && !policy.publicEmbedEnabled
          ? "ĐÃ TẮT (Tuân thủ NĐ 147/2024)"
          : "Đang bật",
      ok: !policy.socialFeaturesEnabled && !policy.publicEmbedEnabled,
    },
    {
      label:
        "Tường lửa An toàn (Chủ quyền / 18+ / Thể loại cấm / Bản quyền VN)",
      value: `ĐANG BẬT · Đã tự động lọc chặn ${(policy.blockedStats?.total || 0).toLocaleString("vi-VN")} mục vi phạm`,
      ok: policy.safetyFirewallEnabled,
    },
    {
      label: "Chế độ tải chương qua RAM (Công tắc thoát hiểm)",
      value: policy.allowServerStream
        ? "RAM Stream tạm thời (no-store) + Đọc tệp máy bạn"
        : "CHẾ ĐỘ AN TOÀN TUYỆT ĐỐI (Chỉ đọc tệp trên máy bạn)",
      ok: true,
    },
  ];

  if (isMobile) {
    return (
      <div className="qmi-page">
        <MobileSubHeader
          title={contact ? "Liên hệ & Báo cáo" : "Chính sách bản quyền"}
          showSearch
        />

        <MobileInfoTabs currentPath={contact ? "/lien-he" : "/ban-quyen"} />

        <main id="main">
          {/* Hero Card */}
          <section className="qmi-card qmi-card-pad qmi-cr-hero">
            <span className="qmi-cr-kicker">
              THONG THẢ · {contact ? "04" : "03"}
            </span>
            {contact ? (
              <>
                <h2>Liên hệ và báo cáo vi phạm</h2>
                <p>
                  Để phản ánh nội dung 18+, vấn đề chủ quyền hoặc thông tin sai
                  về tác phẩm, hãy gửi đường dẫn và vị trí chương cần kiểm tra
                  đến{" "}
                  <a
                    href={"mailto:" + policy.contactEmail}
                    className="qmi-cr-link"
                  >
                    {policy.contactEmail}
                  </a>
                  . Bạn chỉ cần mô tả ngắn vấn đề, không cần gửi toàn bộ chương.
                </p>
              </>
            ) : (
              <>
                <h2>Chính sách bản quyền</h2>
                <p>
                  Chúng tôi tôn trọng quyền tác giả và trân trọng công sức của
                  những người viết, dịch, biên tập và đưa từng cuốn sách đến tay
                  bạn đọc. Chúng tôi mong rằng khi một câu chuyện được nhiều
                  người yêu mến, người đã viết nên câu chuyện ấy cũng được ghi
                  nhận và hưởng thành quả từ tác phẩm của mình.
                </p>
                <p>
                  Nếu bạn là tác giả, chủ sở hữu quyền hoặc người đại diện và
                  nhận thấy tác phẩm của mình xuất hiện trên Thong Thả ngoài
                  phạm vi đã cho phép, xin hãy cho chúng tôi biết.
                </p>
                <a href="/lien-he#bao-cao" className="qmi-btn-primary qmi-cr-cta">
                  Gửi yêu cầu gỡ bỏ tác phẩm →
                </a>
              </>
            )}
          </section>

          {!contact ? (
            <>
              {/* Live Technical Checks */}
              <section
                className="qmi-card qmi-card-pad"
                aria-labelledby="m-live-status"
              >
                <div className="qmi-bd-sec-head">
                  <h3 id="m-live-status">Cách hệ thống xử lý nội dung</h3>
                  <a href="/kiem-duyet" className="qmi-bd-more-link">
                    Nhật ký ›
                  </a>
                </div>
                <div className="qmi-cr-list">
                  {liveChecks.map((item) => (
                    <div key={item.label} className="qmi-cr-row">
                      <span className="qmi-cr-label">{item.label}</span>
                      <strong
                        className={
                          "qmi-cr-val " + (item.ok ? "is-ok" : "is-warn")
                        }
                      >
                        {item.value}
                      </strong>
                    </div>
                  ))}
                </div>
              </section>

              {/* Role Matrix */}
              <section
                className="qmi-card qmi-card-pad"
                aria-labelledby="m-role-matrix"
              >
                <div className="qmi-bd-sec-head">
                  <h3 id="m-role-matrix">Máy chủ và thiết bị của bạn</h3>
                </div>
                <div className="qmi-cr-list">
                  {ROLE_MATRIX.map((row) => (
                    <div key={row.component} className="qmi-cr-row">
                      <span className="qmi-cr-label">{row.component}</span>
                      <strong className={"qmi-cr-pill is-" + row.kind}>
                        {row.value}
                      </strong>
                    </div>
                  ))}
                </div>
              </section>

              {/* 7 Layers */}
              <section
                className="qmi-card qmi-card-pad"
                aria-labelledby="m-seven-layers"
              >
                <div className="qmi-bd-sec-head">
                  <h3 id="m-seven-layers">Bảy biện pháp bảo vệ nội dung</h3>
                </div>
                <div className="qmi-cr-layers">
                  {SEVEN_LAYERS.map((layer) => (
                    <article key={layer.code} className="qmi-cr-layer">
                      <span className="qmi-cr-code">{layer.code}</span>
                      <h4>{layer.title}</h4>
                      <p>{layer.desc}</p>
                    </article>
                  ))}
                </div>
              </section>

              {/* Legal Refs */}
              <section
                className="qmi-card qmi-card-pad"
                aria-labelledby="m-legal-refs"
              >
                <div className="qmi-bd-sec-head">
                  <h3 id="m-legal-refs">Văn bản tham khảo</h3>
                </div>
                <ul className="qmi-cr-laws">
                  {policy.legalFramework.map((law) => (
                    <li key={law}>{law}</li>
                  ))}
                </ul>
              </section>

              {/* Bottom CTA */}
              <section className="qmi-card qmi-card-pad qmi-cr-hero" id="bao-cao">
                <div className="qmi-bd-sec-head">
                  <h3>Cùng chúng tôi bảo vệ quyền tác giả</h3>
                </div>
                <p>
                  Nếu bạn đọc phát hiện tên tác giả bị ghi sai, thiếu tên người
                  dịch hoặc thấy một bản dịch được chia sẻ khi chưa được phép,
                  xin gửi đường dẫn kèm thông tin bạn có để chúng tôi kiểm tra.
                </p>
                <a href="/lien-he" className="qmi-cr-link">
                  Gửi phản ánh hoặc yêu cầu gỡ bỏ tác phẩm →
                </a>
              </section>
            </>
          ) : (
            <section
              className="qmi-card qmi-card-pad"
              id="bao-cao"
              aria-labelledby="m-takedown"
            >
              <div className="qmi-bd-sec-head">
                <h3 id="m-takedown">Yêu cầu gỡ bỏ tác phẩm</h3>
              </div>
              <p className="qmi-cr-intro">
                Điền ít nhất một trong ba mục gồm mã truyện, liên kết hoặc tên
                tác phẩm. Các trường có dấu * là bắt buộc. Xem{" "}
                <a href="/ban-quyen" className="qmi-cr-link">
                  chính sách bản quyền
                </a>{" "}
                trước khi gửi.
              </p>
              <form className="qmi-cr-form" onSubmit={handleSubmit}>
                <label>
                  <span>ID truyện trên hệ thống (nếu có)</span>
                  <input
                    type="text"
                    value={novelId}
                    pattern="[0-9]+"
                    onChange={(e) => {
                      setNovelId(e.target.value);
                      setTargetUrl("");
                    }}
                    placeholder="Ví dụ: 47"
                  />
                </label>
                <label>
                  <span>Liên kết trang truyện</span>
                  <input
                    type="url"
                    value={targetUrl}
                    onChange={(e) => {
                      setTargetUrl(e.target.value);
                      setNovelId("");
                    }}
                    placeholder="https://.../truyen/47"
                  />
                </label>
                <label>
                  <span>Tên tác phẩm</span>
                  <input
                    type="text"
                    value={title}
                    onChange={(e) => setTitle(e.target.value)}
                    placeholder="Tên tiếng Việt hoặc tên gốc chữ Hán"
                  />
                </label>
                <label>
                  <span>Liên kết phát hành chính thức (tùy chọn)</span>
                  <input
                    type="url"
                    value={officialUrl}
                    onChange={(e) => setOfficialUrl(e.target.value)}
                    placeholder="Link nhà xuất bản / nền tảng giữ bản quyền"
                  />
                </label>
                <label>
                  <span>Họ và tên người gửi *</span>
                  <input
                    type="text"
                    required
                    value={claimantName}
                    onChange={(e) => setClaimantName(e.target.value)}
                    placeholder="Nguyễn Văn A"
                  />
                </label>
                <label>
                  <span>Email liên hệ *</span>
                  <input
                    type="email"
                    required
                    value={claimantEmail}
                    onChange={(e) => setClaimantEmail(e.target.value)}
                    placeholder="ban@example.com"
                  />
                </label>
                <label>
                  <span>Đơn vị / Tổ chức sở hữu bản quyền</span>
                  <input
                    type="text"
                    value={organization}
                    onChange={(e) => setOrganization(e.target.value)}
                    placeholder="Tên Nhà xuất bản / Công ty / Tác giả"
                  />
                </label>
                <label>
                  <span>Lý do yêu cầu gỡ bỏ *</span>
                  <textarea
                    rows={4}
                    required
                    value={proofNote}
                    onChange={(e) => setProofNote(e.target.value)}
                    placeholder="Mô tả vấn đề, chương liên quan và lý do bạn đề nghị gỡ bỏ."
                  />
                </label>

                {errorMsg && (
                  <div className="qmi-cr-alert is-error" role="alert">
                    {errorMsg}
                  </div>
                )}
                {result && (
                  <div className="qmi-cr-alert is-success" role="status">
                    <strong>{result.message}</strong>
                  </div>
                )}

                <button
                  type="submit"
                  className="qmi-btn-primary"
                  style={{ width: "100%" }}
                  disabled={submitting}
                >
                  {submitting ? "Đang xử lý..." : "Gửi yêu cầu gỡ bỏ"}
                </button>
                <p className="qmi-cr-hint">
                  Đầu mối pháp lý trực tiếp:{" "}
                  <strong>{policy.contactEmail}</strong>
                </p>
              </form>
            </section>
          )}
        </main>
        <MobileFooter />
      </div>
    );
  }

  return (
    <div className="cr-page">
      <Topbar page="copyright" active={active} />

      <div className="cr-layout">
        <InfoNav />
        <main className="cr-main" id="main">
          <section className="cr-hero">
            <span className="cr-kicker">
              THONG THẢ / {contact ? "04" : "03"}
            </span>
            {contact ? (
              <>
                <h1>Liên hệ và báo cáo vi phạm</h1>
                <p className="cr-lead">
                  Để phản ánh nội dung 18+, vấn đề chủ quyền hoặc thông tin sai
                  về tác phẩm, hãy gửi đường dẫn và vị trí chương cần kiểm tra
                  đến{" "}
                  <a href={"mailto:" + policy.contactEmail}>
                    {policy.contactEmail}
                  </a>
                  . Bạn chỉ cần mô tả ngắn vấn đề, không cần gửi toàn bộ chương.
                </p>
              </>
            ) : (
              <>
                <h1>Chính sách bản quyền</h1>
                <p className="cr-lead">
                  Chúng tôi tôn trọng quyền tác giả và trân trọng công sức của
                  những người viết, dịch, biên tập và đưa từng cuốn sách đến tay
                  bạn đọc. Chúng tôi mong rằng khi một câu chuyện được nhiều người
                  yêu mến, người đã viết nên câu chuyện ấy cũng được ghi nhận và
                  hưởng thành quả từ tác phẩm của mình.
                </p>
                <p>
                  Nếu bạn là tác giả, chủ sở hữu quyền hoặc người đại diện và nhận
                  thấy tác phẩm của mình xuất hiện trên Thong Thả ngoài phạm vi
                  đã cho phép, xin hãy cho chúng tôi biết. Bạn có thể gửi đường
                  dẫn tác phẩm, thông tin về quyền của mình và cách bạn mong muốn
                  chúng tôi xử lý.
                </p>
                <a href="/lien-he#bao-cao">Gửi yêu cầu gỡ bỏ tác phẩm →</a>
              </>
            )}
          </section>

          {!contact && (
            <>
              {/* Trạng thái kỹ thuật thời gian thực từ /api/policy */}
              <section
                className="cr-card"
                aria-labelledby="live-status-heading"
              >
                <div className="cr-card-head">
                  <h2 id="live-status-heading">Cách hệ thống xử lý nội dung</h2>
                  <a href="/kiem-duyet">Nhật ký kiểm duyệt →</a>
                </div>
                <div className="cr-status-grid">
                  {liveChecks.map((item) => (
                    <div key={item.label} className="cr-status-item">
                      <span className="cr-status-label">{item.label}</span>
                      <strong className={item.ok ? "is-ok" : "is-warn"}>
                        {item.value}
                      </strong>
                    </div>
                  ))}
                </div>
              </section>

              {/* Bảng phân định vai trò kỹ thuật (Máy chủ vs. Thiết bị người dùng) */}
              <section
                className="cr-card"
                aria-labelledby="role-matrix-heading"
              >
                <div className="cr-card-head">
                  <h2 id="role-matrix-heading">Máy chủ và thiết bị của bạn</h2>
                </div>
                <div className="cr-table-wrap">
                  <table className="cr-table">
                    <thead>
                      <tr>
                        <th>Thành phần / Hành vi</th>
                        <th>Cơ chế thực thi thực tế trên hệ thống</th>
                      </tr>
                    </thead>
                    <tbody>
                      {ROLE_MATRIX.map((row) => (
                        <tr key={row.component}>
                          <td>{row.component}</td>
                          <td>
                            <span className={"cr-pill is-" + row.kind}>
                              {row.value}
                            </span>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </section>

              {/* Kiến trúc 7 lớp tuân thủ */}
              <section
                className="cr-card"
                aria-labelledby="seven-layers-heading"
              >
                <div className="cr-card-head">
                  <h2 id="seven-layers-heading">
                    Bảy biện pháp bảo vệ nội dung
                  </h2>
                </div>
                <div className="cr-layers">
                  {SEVEN_LAYERS.map((layer) => (
                    <article key={layer.code} className="cr-layer">
                      <div className="cr-layer-code">{layer.code}</div>
                      <div>
                        <h3>{layer.title}</h3>
                        <p>{layer.desc}</p>
                      </div>
                    </article>
                  ))}
                </div>
              </section>

              {/* Cơ sở pháp lý đối chiếu */}
              <section className="cr-card" aria-labelledby="legal-refs-heading">
                <div className="cr-card-head">
                  <h2 id="legal-refs-heading">Văn bản tham khảo</h2>
                </div>
                <ul className="cr-legal-list">
                  {policy.legalFramework.map((law) => (
                    <li key={law}>{law}</li>
                  ))}
                </ul>
              </section>
            </>
          )}
          {contact ? (
            <section
              className="cr-card cr-takedown"
              id="bao-cao"
              aria-labelledby="takedown-heading"
            >
              <div className="cr-card-head">
                <h2 id="takedown-heading">Yêu cầu gỡ bỏ tác phẩm</h2>
              </div>
              <p className="cr-takedown-intro">
                Bất kỳ ai cũng có thể gửi yêu cầu, kể cả bạn đọc, tác giả, chủ sở hữu quyền hoặc người đại diện. Điền ít nhất một
                trong ba mục gồm mã truyện, liên kết hoặc tên tác phẩm. Các
                trường có dấu * là bắt buộc. Bạn có thể xem{" "}
                <a href="/ban-quyen">chính sách bản quyền</a> trước khi gửi.
              </p>
              <form className="cr-form" onSubmit={handleSubmit}>
                <div className="cr-form-row">
                  <label>
                    <span>ID truyện trên hệ thống (nếu có)</span>
                    <input
                      type="text"
                      value={novelId}
                      pattern="[0-9]+"
                      onChange={(e) => {
                        setNovelId(e.target.value);
                        setTargetUrl("");
                      }}
                      placeholder="Ví dụ: 47"
                    />
                  </label>
                  <label>
                    <span>Liên kết trang truyện</span>
                    <input
                      type="url"
                      value={targetUrl}
                      onChange={(e) => {
                        setTargetUrl(e.target.value);
                        setNovelId("");
                      }}
                      placeholder="https://.../truyen/47"
                    />
                  </label>
                </div>

                <div className="cr-form-row">
                  <label>
                    <span>Tên tác phẩm</span>
                    <input
                      type="text"
                      value={title}
                      onChange={(e) => setTitle(e.target.value)}
                      placeholder="Tên tiếng Việt hoặc tên gốc chữ Hán"
                    />
                  </label>
                  <label>
                    <span>Liên kết phát hành chính thức (tùy chọn)</span>
                    <input
                      type="url"
                      value={officialUrl}
                      onChange={(e) => setOfficialUrl(e.target.value)}
                      placeholder="Link nhà xuất bản / nền tảng giữ bản quyền"
                    />
                  </label>
                </div>

                <div className="cr-form-row">
                  <label>
                    <span>Họ và tên người gửi *</span>
                    <input
                      type="text"
                      required
                      value={claimantName}
                      onChange={(e) => setClaimantName(e.target.value)}
                      placeholder="Nguyễn Văn A"
                    />
                  </label>
                  <label>
                    <span>Email liên hệ *</span>
                    <input
                      type="email"
                      required
                      value={claimantEmail}
                      onChange={(e) => setClaimantEmail(e.target.value)}
                      placeholder="ban@example.com"
                    />
                  </label>
                </div>

                <label>
                  <span>Đơn vị / Tổ chức sở hữu bản quyền</span>
                  <input
                    type="text"
                    value={organization}
                    onChange={(e) => setOrganization(e.target.value)}
                    placeholder="Tên Nhà xuất bản / Công ty / Tác giả"
                  />
                </label>

                <label>
                  <span>Lý do yêu cầu gỡ bỏ *</span>
                  <textarea
                    rows={4}
                    required
                    value={proofNote}
                    onChange={(e) => setProofNote(e.target.value)}
                    placeholder="Mô tả vấn đề, chương liên quan và lý do bạn đề nghị gỡ bỏ. Nếu có, hãy kèm nguồn đối chiếu."
                  />
                </label>

                {errorMsg && (
                  <div className="cr-alert is-error" role="alert">
                    {errorMsg}
                  </div>
                )}
                {result && (
                  <div className="cr-alert is-success" role="status">
                    <strong>{result.message}</strong>
                  </div>
                )}

                <div className="cr-form-actions">
                  <button
                    type="submit"
                    className="cr-submit-btn"
                    disabled={submitting}
                  >
                    {submitting ? "Đang xử lý..." : "Gửi yêu cầu gỡ bỏ"}
                  </button>
                  <span className="cr-form-hint">
                    Đầu mối pháp lý trực tiếp:{" "}
                    <strong>{policy.contactEmail}</strong>
                  </span>
                </div>
              </form>
            </section>
          ) : (
            <section className="cr-card" id="bao-cao">
              <h2>Cùng chúng tôi bảo vệ quyền tác giả</h2>
              <p>
                Nếu bạn đọc phát hiện tên tác giả bị ghi sai, thiếu tên người dịch
                hoặc thấy một bản dịch được chia sẻ khi chưa được phép, xin gửi
                đường dẫn kèm thông tin bạn có. Chúng tôi trân trọng từng phản ánh
                và sẽ đối chiếu với nguồn bạn cung cấp.
              </p>
              <a href="/lien-he">Gửi phản ánh hoặc yêu cầu gỡ bỏ tác phẩm →</a>
            </section>
          )}
        </main>
      </div>

      <Footer />
    </div>
  );
}
