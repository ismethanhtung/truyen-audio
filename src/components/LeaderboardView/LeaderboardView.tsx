import { useEffect } from "react";
import { Rankings } from "../LibraryView/Catalog";
import { Topbar } from "../Topbar/Topbar";
import { Footer } from "../Footer/Footer";
import { MobileLeaderboard } from "./MobileLeaderboard";
import { useIsMobileViewport } from "../../lib/useIsMobile";
import type { PageProps } from "../../App";
import "../LandingPage/styles.css";
import "../LibraryView/library.css";
import "./rank.css";

export function LeaderboardView({ active }: PageProps) {
  const isMobile = useIsMobileViewport(768);

  useEffect(() => {
    document.title = "Bảng xếp hạng · Thong Thả";
  }, []);

  if (isMobile) {
    return <MobileLeaderboard />;
  }

  return (
    <div className="lib-page rank-page">
      <Topbar page="rank" active={active} />
      <Rankings />
      <Footer />
      <nav className="lib-tabbar" aria-label="Điều hướng di động">
        <a href="/"><span>Trang chủ</span></a>
        <a href="/thu-vien"><span>Thư viện</span></a>
        <a href="/tu-truyen"><span>Tủ truyện</span></a>
        <a href="/bang-xep-hang" className="is-active" aria-current="page"><span>Xếp hạng</span></a>
        <a href="/tim-kiem"><span>Tìm kiếm</span></a>
      </nav>
    </div>
  );
}
