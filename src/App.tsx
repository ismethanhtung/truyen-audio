import { BrandGuide } from "./components/BrandGuide/BrandGuide";
import { LandingPage } from "./components/LandingPage/LandingPage";
import { Auth } from "./components/Auth/Auth";
import { BookView } from "./components/BookView/BookView";
import { ReaderView } from "./components/ReaderView/ReaderView";
import { ShelfView } from "./components/ShelfView/ShelfView";
import { LibraryView } from "./components/LibraryView/LibraryView";
import { LeaderboardView } from "./components/LeaderboardView/LeaderboardView";
import { SearchView } from "./components/SearchView/SearchView";
import { Demo } from "./components/Demo/Demo";

export type PageProps = { attributes: Record<string, string>; active?: string };
export const views = {
  BrandGuide,
  LandingPage,
  Auth,
  BookView,
  ReaderView,
  ShelfView,
  LibraryView,
  LeaderboardView,
  SearchView,
  Demo,
};
