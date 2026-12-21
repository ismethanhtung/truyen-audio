import { hydrateRoot } from "react-dom/client";
import { views } from "./App";
const root = document.documentElement;
const Page = views[root.dataset.view as keyof typeof views];
const attributes = Object.fromEntries(
  [...root.attributes]
    .filter((a) => a.name.startsWith("data-"))
    .map((a) => [a.name, a.value]),
);
hydrateRoot(
  document,
  <Page attributes={attributes} active={root.dataset.active} />,
);
