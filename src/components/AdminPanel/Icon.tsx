const icons = {
  book: "M12 6Q7 3 2 5V20Q7 18 12 21Q17 18 22 20V5Q17 3 12 6V21",
  download: "M12 3V15M7 10L12 15L17 10M3 15V20H21V15",
  plus: "M12 4V20M4 12H20",
  disk: "M3 13L6 5H18L21 13V19H3ZM3 13H21M6 16H7",
  check: "M21 12A9 9 0 1 1 3 12A9 9 0 1 1 21 12M8 12L11 15L16 9",
  alert: "M12 3L22 21H2ZM12 10V14M12 17V17.2",
  copy: "M8 8H21V21H8ZM4 16H3V3H16V4",
  error: "M21 12A9 9 0 1 1 3 12A9 9 0 1 1 21 12M9 9L15 15M9 15L15 9",
  play: "M6 4L20 12L6 20Z",
  stop: "M5 5H19V19H5Z",
  user: "M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2M12 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8",
  activity: "M3 12h4l3-8 4 16 3-8h4",
};
export function Icon({ name }: { name: keyof typeof icons }) {
  return (
    <i data-icon={name}>
      <svg
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="1.8"
        aria-hidden="true"
      >
        <path d={icons[name]} />
      </svg>
    </i>
  );
}
