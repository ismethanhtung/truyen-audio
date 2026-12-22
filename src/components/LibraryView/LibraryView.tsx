import { useEffect } from "react";
import { Catalog } from "./Catalog";
import { Topbar } from "../Topbar/Topbar";
import { Footer } from "../Footer/Footer";
import type { PageProps } from "../../App";
import "../LandingPage/styles.css";
import "./library.css";

export function LibraryView({ active }: PageProps) {
  useEffect(() => {
    document.title = "Thư viện truyện · Thong Thả";
  }, []);

  return (
    <div className="lib-page">
      <Topbar page="library" active={active} />
      <Catalog />
      <Footer />
      <nav className="lib-tabbar" aria-label="Điều hướng di động">
        <a href="/"><span>Trang chủ</span></a>
        <a href="/thu-vien" className="is-active" aria-current="page"><span>Thư viện</span></a>
        <a href="/tu-truyen"><span>Tủ truyện</span></a>
        <a href="/bang-xep-hang"><span>Xếp hạng</span></a>
        <a href="/tim-kiem"><span>Tìm kiếm</span></a>
      </nav>
    </div>
  );
}
