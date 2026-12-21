import { lazy, Suspense, useEffect, useState } from "react";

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
const Login = lazy(() =>
  import("./components/AdminPanel/Login").then((m) => ({ default: m.Login })),
);

export type PageProps = {
  attributes?: Record<string, string>;
  active?: string;
};

function AdminRoute() {
  const [authed, setAuthed] = useState<boolean | null>(null);

  useEffect(() => {
    fetch("/thanhtung/session")
      .then((res) => setAuthed(res.ok))
      .catch(() => setAuthed(false));
  }, []);

  if (authed === null) return null;
  return authed ? <Studio /> : <Login onSuccess={() => setAuthed(true)} />;
}

export function App() {
  const [path, setPath] = useState(() => window.location.pathname);

  useEffect(() => {
    const onPop = () => setPath(window.location.pathname);
    window.addEventListener("popstate", onPop);
    return () => window.removeEventListener("popstate", onPop);
  }, []);

  const renderPage = () => {
    if (path === "/" || path === "") return <LandingPage />;
    if (path === "/thu-vien") return <LibraryView />;
    if (path === "/bang-xep-hang") return <LeaderboardView />;
    if (path === "/tim-kiem") return <SearchView />;
    if (path === "/tu-truyen") return <ShelfView />;
    if (path === "/dang-nhap") return <Auth active="login" />;
    if (path === "/dang-ky") return <Auth active="register" />;
    if (path === "/tai-khoan") return <Auth active="account" />;
    if (path === "/thanhtung" || path.startsWith("/thanhtung/")) {
      return <AdminRoute />;
    }
    if (/^\/truyen\/[^/]+\/chuong\/\d+/.test(path)) return <ReaderView />;
    if (/^\/truyen\/[^/]+/.test(path)) return <BookView />;
    return <LandingPage />;
  };

  return <Suspense fallback={null}>{renderPage()}</Suspense>;
}
