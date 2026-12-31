import { lazy, Suspense, useEffect, useState } from "react";
import { recordNavVisit, syncCurrentNavUrl } from "./lib/mobileNav";
import { initTelemetry, trackPageview } from "./lib/telemetry";

const LandingPage = lazy(() =>
  import("./components/LandingPage/LandingPage").then((m) => ({
    default: m.LandingPage,
  })),
);
const Auth = lazy(() =>
  import("./components/Auth/Auth").then((m) => ({ default: m.Auth })),
);
const BookView = lazy(() =>
  import("./components/BookView/BookView").then((m) => ({
    default: m.BookView,
  })),
);
const ReaderView = lazy(() =>
  import("./components/ReaderView/ReaderView").then((m) => ({
    default: m.ReaderView,
  })),
);
const ShelfView = lazy(() =>
  import("./components/ShelfView/ShelfView").then((m) => ({
    default: m.ShelfView,
  })),
);
const LibraryView = lazy(() =>
  import("./components/LibraryView/LibraryView").then((m) => ({
    default: m.LibraryView,
  })),
);
const LeaderboardView = lazy(() =>
  import("./components/LeaderboardView/LeaderboardView").then((m) => ({
    default: m.LeaderboardView,
  })),
);
const SearchView = lazy(() =>
  import("./components/SearchView/SearchView").then((m) => ({
    default: m.SearchView,
  })),
);
const Studio = lazy(() =>
  import("./components/AdminPanel/Studio").then((m) => ({
    default: m.Studio,
  })),
);
const About = lazy(() => import("./components/About"));
const LocalTranslation = lazy(() => import("./components/LocalTranslation"));
const CopyrightView = lazy(() =>
  import("./components/CopyrightView/CopyrightView").then((m) => ({
    default: m.CopyrightView,
  })),
);
const ModerationView = lazy(() =>
  import("./components/ModerationView/ModerationView").then((m) => ({
    default: m.ModerationView,
  })),
);
const DonateView = lazy(() =>
  import("./components/DonateView/DonateView").then((m) => ({
    default: m.DonateView,
  })),
);
const FeedbackView = lazy(() =>
  import("./components/FeedbackView/FeedbackView").then((m) => ({
    default: m.FeedbackView,
  })),
);

export type PageProps = {
  attributes?: Record<string, string>;
  active?: string;
};

export function App() {
  const [path, setPath] = useState(() => window.location.pathname);

  useEffect(() => {
    recordNavVisit();
    initTelemetry();
    const onPop = () => {
      setPath(window.location.pathname);
      recordNavVisit();
      trackPageview(window.location.pathname);
    };
    const onUrlChange = () => {
      syncCurrentNavUrl();
      trackPageview(window.location.pathname);
    };
    window.addEventListener("popstate", onPop);
    window.addEventListener("thongtha-url-change", onUrlChange);
    return () => {
      window.removeEventListener("popstate", onPop);
      window.removeEventListener("thongtha-url-change", onUrlChange);
    };
  }, []);

  const renderPage = () => {
    if (path === "/" || path === "") return <LandingPage />;
    if (path === "/thu-vien") return <LibraryView />;
    if (path === "/bang-xep-hang") return <LeaderboardView />;
    if (path === "/tim-kiem") return <SearchView />;
    if (path === "/tu-truyen") return <ShelfView />;
    if (path === "/dich-cuc-bo") return <LocalTranslation />;
    if (path === "/ve-thong-tha") return <About />;
    if (path === "/lien-he" || path === "/ban-quyen") {
      return <CopyrightView key={path} contact={path === "/lien-he"} />;
    }
    if (path === "/kiem-duyet") return <ModerationView />;
    if (path === "/donate") return <DonateView />;
    if (path === "/gop-y") return <FeedbackView />;
    if (path === "/dang-nhap") return <Auth active="login" />;
    if (path === "/dang-ky") return <Auth active="register" />;
    if (path === "/tai-khoan") return <Auth active="account" />;
    if (path === "/thanhtung" || path.startsWith("/thanhtung/")) {
      return <Studio />;
    }
    if (/^\/truyen\/[^/]+\/chuong\/\d+/.test(path)) return <ReaderView />;
    if (/^\/truyen\/[^/]+/.test(path)) return <BookView />;
    return <LandingPage />;
  };

  return <Suspense fallback={null}>{renderPage()}</Suspense>;
}
