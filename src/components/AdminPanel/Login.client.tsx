import { hydrateRoot } from "react-dom/client";
import { Login } from "./Login";
const css = document.querySelector("style")!.textContent || "";
const script = document.querySelector("script[type=module]")!.textContent || "";
hydrateRoot(document, <Login css={css} script={script} />);
