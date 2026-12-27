type SiteIconName =
  | "dots-three-circle"
  | "squares-four"
  | "dragon"
  | "sword"
  | "buildings"
  | "scroll"
  | "game-controller"
  | "planet"
  | "heart"
  | "users"
  | "feather"
  | "article"
  | "stack"
  | "telegram"
  | "mail"
  | "facebook"
  | "check-circle"
  | "bookshelf"
  | "search"
  | "menu"
  | "library"
  | "back-to-top";

interface SiteIconProps {
  name: SiteIconName;
  size?: number;
  className?: string;
}

export function SiteIcon({ name, size = 20, className }: SiteIconProps) {
  return (
    <svg width={size} height={size} className={className} aria-hidden="true">
      <use href={`/icons/site.svg#${name}`} />
    </svg>
  );
}
