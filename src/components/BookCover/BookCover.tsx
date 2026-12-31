import { useEffect, useRef, useState } from "react";
import "./bookCover.css";

type Palette = {
  bgTop: string;
  bgBot: string;
  m1: string;
  m2: string;
  m3: string;
  cloud: string;
  ink: string;
  sub: string;
};

// Whisper-soft genre-tinted rice-paper ink-wash palettes (Mẫu C nhạt dịu)
const PALETTES: Record<string, Palette> = {
  jade: {
    bgTop: "#f4f7f5",
    bgBot: "#e7efe9",
    m1: "#dce7e0",
    m2: "#cedcd4",
    m3: "#bfcfc6",
    cloud: "#fafcfb",
    ink: "#1c2420",
    sub: "#54635c",
  },
  slate: {
    bgTop: "#f4f6f9",
    bgBot: "#e7ecf3",
    m1: "#dce3ed",
    m2: "#cdd7e4",
    m3: "#bec9d8",
    cloud: "#fafbfd",
    ink: "#1c222b",
    sub: "#556070",
  },
  indigo: {
    bgTop: "#f6f5f9",
    bgBot: "#ebe9f3",
    m1: "#e1deec",
    m2: "#d3cfe2",
    m3: "#c5c0d7",
    cloud: "#fbfafd",
    ink: "#211d2b",
    sub: "#5c566e",
  },
  warm: {
    bgTop: "#f7f4f0",
    bgBot: "#ede7df",
    m1: "#e4dcd2",
    m2: "#d7cdc0",
    m3: "#c9bdb0",
    cloud: "#fcfbf9",
    ink: "#26201b",
    sub: "#665c52",
  },
  rose: {
    bgTop: "#f8f4f5",
    bgBot: "#efe7e9",
    m1: "#e7dcdf",
    m2: "#dbced2",
    m3: "#cebfc4",
    cloud: "#fdfafb",
    ink: "#281e21",
    sub: "#69575c",
  },
  mist: {
    bgTop: "#f3f6f7",
    bgBot: "#e6ecee",
    m1: "#dbe4e7",
    m2: "#ccd8dc",
    m3: "#bdcbd0",
    cloud: "#fafcfd",
    ink: "#1b2326",
    sub: "#526166",
  },
  lilac: {
    bgTop: "#f6f4f8",
    bgBot: "#ece7f1",
    m1: "#e2dce9",
    m2: "#d4cce0",
    m3: "#c6bdd4",
    cloud: "#fcfafd",
    ink: "#231d29",
    sub: "#60556b",
  },
  paper: {
    bgTop: "#f5f4f0",
    bgBot: "#eae8e2",
    m1: "#e0ded7",
    m2: "#d4d2ca",
    m3: "#c6c4bc",
    cloud: "#fbfbf9",
    ink: "#1e1f21",
    sub: "#5b5e63",
  },
};

function pickPalette(genre?: string): Palette {
  const g = (genre || "").toLowerCase();
  if (g.includes("tiên") || g.includes("võ hiệp")) return PALETTES.jade;
  if (g.includes("huyền")) return PALETTES.slate;
  if (g.includes("võng du") || g.includes("game")) return PALETTES.indigo;
  if (g.includes("đô thị")) return PALETTES.warm;
  if (g.includes("ngôn tình") || g.includes("nữ")) return PALETTES.rose;
  if (g.includes("khoa") || g.includes("linh dị")) return PALETTES.mist;
  if (g.includes("đồng nhân")) return PALETTES.lilac;
  return PALETTES.paper;
}

export type BookCoverProps = {
  title: string;
  author?: string;
  genre?: string;
  coverUrl?: string;
  className?: string;
  priority?: boolean;
};

type GenreStyle = {
  className: string;
  folder?: string;
  count?: number;
};

function pickGenreStyle(genre?: string): GenreStyle {
  const g = (genre || "").toLocaleLowerCase("vi");
  if (g.includes("huyền huyễn")) {
    return { className: "tt-cover-fantasy", folder: "huyen-huyen", count: 5 };
  }
  if (g.includes("tiên") || g.includes("võ hiệp")) {
    return { className: "tt-cover-xianxia", folder: "tien-hiep", count: 5 };
  }
  if (g.includes("đô thị")) {
    return { className: "tt-cover-urban", folder: "do-thi", count: 3 };
  }
  if (g.includes("ngôn tình") || g.includes("nữ")) {
    return { className: "tt-cover-romance", folder: "ngon-tinh", count: 3 };
  }
  if (g.includes("khoa") || g.includes("linh dị")) {
    return { className: "tt-cover-scifi", folder: "khoa-huyen", count: 3 };
  }
  if (g.includes("võng du") || g.includes("game")) {
    return { className: "tt-cover-game", folder: "vong-du", count: 3 };
  }
  if (g.includes("đồng nhân")) {
    return { className: "tt-cover-fandom", folder: "dong-nhan", count: 1 };
  }
  return { className: "tt-cover-lit", folder: "van-hoc", count: 1 };
}

/**
 * Zero-Storage Vietnamese Ink-Wash Typographic Book Cover.
 * Pure SVG + CSS or original genre-specific watercolor templates with distinct
 * typography per genre.
 */
const PLACEHOLDER_COVER_RE =
  /(?:default[-_]?book[-_]?cover|nocover|no[-_]?pic|no[-_]?img|nophoto|blank\.gif)/i;

// Shared singleton IntersectionObserver so offscreen third-party book covers don't flood
// mobile 4G bandwidth during Hero LCP (loads smoothly 340px ahead of scroll!).
let coverObserver: IntersectionObserver | null = null;
const coverCallbacks = new WeakMap<Element, () => void>();

function observeCoverNearViewport(el: Element, onVisible: () => void): () => void {
  if (typeof window === "undefined" || typeof IntersectionObserver === "undefined") {
    onVisible();
    return () => {};
  }
  if (!coverObserver) {
    coverObserver = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting || entry.intersectionRatio > 0) {
            const cb = coverCallbacks.get(entry.target);
            if (cb) {
              coverCallbacks.delete(entry.target);
              coverObserver?.unobserve(entry.target);
              cb();
            }
          }
        }
      },
      { rootMargin: "340px 0px" },
    );
  }
  coverCallbacks.set(el, onVisible);
  coverObserver.observe(el);
  return () => {
    coverCallbacks.delete(el);
    coverObserver?.unobserve(el);
  };
}

export function BookCover({
  title,
  author,
  genre,
  coverUrl,
  className,
  priority = false,
}: BookCoverProps) {
  const cleanCoverUrl = (coverUrl || "").trim();
  const rootRef = useRef<HTMLDivElement>(null);
  const imgRef = useRef<HTMLImageElement>(null);
  const [inView, setInView] = useState<boolean>(priority);
  const [photoState, setPhotoState] = useState<{
    url: string;
    status: "loading" | "loaded" | "error";
  }>({ url: cleanCoverUrl, status: "loading" });

  const imgState =
    photoState.url === cleanCoverUrl ? photoState.status : "loading";
  const validCoverUrl =
    /^https?:\/\//i.test(cleanCoverUrl) &&
    !PLACEHOLDER_COVER_RE.test(cleanCoverUrl);
  const hasRealCover = validCoverUrl && imgState !== "error";
  const shouldRenderImg = hasRealCover && (priority || inView);

  useEffect(() => {
    if (priority || inView || !validCoverUrl) return;
    const el = rootRef.current;
    if (!el) return;
    return observeCoverNearViewport(el, () => setInView(true));
  }, [priority, inView, validCoverUrl]);

  useEffect(() => {
    if (!shouldRenderImg || !cleanCoverUrl) return;
    const img = imgRef.current;
    if (img && img.complete) {
      if (img.naturalWidth >= 32 && img.naturalHeight >= 40) {
        setPhotoState({ url: cleanCoverUrl, status: "loaded" });
      } else {
        setPhotoState({ url: cleanCoverUrl, status: "error" });
      }
      return;
    }
    // Fail gracefully to our crisp typographic cover if a slow third-party host stalls > 6.5s
    const timer = window.setTimeout(() => {
      setPhotoState((prev) =>
        prev.url === cleanCoverUrl && prev.status === "loaded"
          ? prev
          : { url: cleanCoverUrl, status: "error" },
      );
    }, 6500);
    return () => clearTimeout(timer);
  }, [shouldRenderImg, cleanCoverUrl]);

  const p = pickPalette(genre);
  const gs = pickGenreStyle(genre);
  const cleanTitle = (title || "Thong Thả").trim();
  const cleanAuthor =
    author && author !== "Đang cập nhật" ? author.trim() : "";
  const cleanGenre = genre && genre !== "Khác" ? genre.trim() : "";
  const illustrated = Boolean(gs.folder && gs.count);
  const showIllustratedBg = illustrated && !hasRealCover;
  let variant = 0;
  if (showIllustratedBg) {
    for (const char of cleanTitle + cleanAuthor) {
      variant = (variant * 31 + char.charCodeAt(0)) >>> 0;
    }
  }
  const len = cleanTitle.length;
  const titleTier =
    len > 28 ? "is-xs" : len > 18 ? "is-sm" : len > 11 ? "is-md" : "is-lg";

  return (
    <div
      ref={rootRef}
      className={`tt-cover ${showIllustratedBg ? "tt-cover-illustrated" : ""} ${gs.className} ${className || ""}`}
      style={{
        background: showIllustratedBg
          ? `url("/covers/${gs.folder}/${(variant % (gs.count || 1)) + 1}.jpg") center / cover`
          : `linear-gradient(180deg, ${p.bgTop} 0%, ${p.bgBot} 100%)`,
        color: p.ink,
      }}
      aria-label={cleanTitle}
    >
      {!showIllustratedBg && !hasRealCover && <svg
        viewBox="0 0 300 400"
        preserveAspectRatio="xMidYMax slice"
        className="tt-cover-bg"
        aria-hidden="true"
      >
        {/* Soft floating cloud */}
        <path
          d="M160 212 Q192 190 228 199 Q264 162 310 176 L310 234 L145 234 Z"
          fill={p.cloud}
          opacity="0.88"
        />
        {/* Far misty mountain */}
        <path
          d="M-10 278 L36 196 Q44 184 54 196 L100 260 L138 226 Q148 217 159 227 L212 276 L310 246 L310 400 L-10 400 Z"
          fill={p.m1}
          opacity="0.72"
        />
        {/* Mid mountain ridge */}
        <path
          d="M-10 318 L56 294 L122 310 L176 266 Q187 257 199 266 L250 294 L310 252 L310 400 L-10 400 Z"
          fill={p.m2}
          opacity="0.76"
        />
        {/* Foreground ink slope */}
        <path
          d="M72 400 Q116 356 150 340 Q174 330 185 306 Q198 283 228 296 L310 266 L310 400 Z"
          fill={p.m3}
          opacity="0.58"
        />
      </svg>}

      <div className="tt-cover-spine" aria-hidden="true" />

      {shouldRenderImg && (
        <img
          ref={imgRef}
          src={cleanCoverUrl}
          alt={cleanTitle}
          className={`tt-cover-photo ${imgState === "loaded" ? "is-ready" : ""}`}
          loading={priority ? "eager" : "lazy"}
          fetchPriority={priority ? "high" : undefined}
          decoding="async"
          referrerPolicy="no-referrer"
          onLoad={(e) => {
            const img = e.currentTarget;
            if (img.naturalWidth < 32 || img.naturalHeight < 40) {
              setPhotoState({ url: cleanCoverUrl, status: "error" });
            } else {
              setPhotoState({ url: cleanCoverUrl, status: "loaded" });
            }
          }}
          onError={() => setPhotoState({ url: cleanCoverUrl, status: "error" })}
        />
      )}

      <div className="tt-cover-content">
        <div className="tt-cover-top">
          {cleanGenre && (
            <span className="tt-cover-genre" style={{ color: p.sub }}>
              {cleanGenre}
            </span>
          )}
          <span
            className="tt-cover-rule"
            style={{ background: p.ink }}
            aria-hidden="true"
          />
          <span className={`tt-cover-title ${titleTier}`}>{cleanTitle.normalize("NFC")}</span>
        </div>

        {cleanAuthor && (
          <div className="tt-cover-author" style={{ color: p.sub }}>
            {cleanAuthor}
          </div>
        )}
      </div>
    </div>
  );
}
