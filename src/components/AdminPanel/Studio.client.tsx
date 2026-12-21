import { hydrateRoot } from "react-dom/client";
import { Studio } from "./Studio";
const css = document.querySelector("style")!.textContent || "";
const script = document.querySelector("script[type=module]")!.textContent || "";
hydrateRoot(document, <Studio css={css} script={script} />);
