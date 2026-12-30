import { useEffect } from "react";
import { Catalog } from "../LibraryView/Catalog";
import { Topbar } from "../Topbar/Topbar";
import { Footer } from "../Footer/Footer";
import { MobileSearch } from "./MobileSearch";
import { useIsMobileViewport } from "../../lib/useIsMobile";
import type { PageProps } from "../../App";
import "../LandingPage/styles.css";
import "../LibraryView/library.css";
import "./search.css";

export function SearchView({ active }: PageProps) {
  const isMobile = useIsMobileViewport(768);

  useEffect(() => {
    document.title = "Tìm kiếm truyện · Thong Thả";
  }, []);

  if (isMobile) {
    return <MobileSearch />;
  }

  return (
    <div className="lib-page search-page">
      <Topbar page="search" active={active} />
      <Catalog search />
      <Footer />
      <nav className="lib-tabbar" aria-label="Điều hướng di động">
        <a href="/"><span>Trang chủ</span></a>
        <a href="/thu-vien"><span>Thư viện</span></a>
        <a href="/tu-truyen"><span>Tủ truyện</span></a>
        <a href="/bang-xep-hang"><span>Xếp hạng</span></a>
        <a href="/tim-kiem" className="is-active" aria-current="page"><span>Tìm kiếm</span></a>
      </nav>
    </div>
  );
}
