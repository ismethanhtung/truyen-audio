export function initMotion() {
  const video = document.querySelector<HTMLVideoElement>("#ambient")!;
  const motion = document.getElementById("motionBtn")!;
  const reduced = window.matchMedia("(prefers-reduced-motion: reduce)");
  let manualPause = false;
  function updateMotion() {
    if (reduced.matches) {
      video.pause();
      motion.hidden = true;
      return;
    }
    if (!video.getAttribute("src")) video.src = "/account/ambient.mp4";
    if (!manualPause)
      video
        .play()
        .then(() => {
          motion.hidden = false;
          motion.textContent = "Tạm dừng nền";
        })
        .catch(() => {
          motion.hidden = true;
        });
  }
  motion.onclick = () => {
    manualPause = !manualPause;
    if (manualPause) {
      video.pause();
      motion.textContent = "Phát nền";
    } else updateMotion();
  };
  reduced.addEventListener("change", updateMotion);
  updateMotion();
}
