import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import "./components/Topbar/topbar.css";

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
