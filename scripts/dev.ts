import { watch } from "node:fs";
import { execFileSync, spawn } from "node:child_process";
import { once } from "node:events";

const controller = new AbortController();
let child: ReturnType<typeof spawn> | undefined,
  timer: NodeJS.Timeout | undefined,
  restarting = false,
  dirty = false;
async function restart() {
  if (controller.signal.aborted) return;
  if (restarting) {
    dirty = true;
    return;
  }
  restarting = true;
  try {
    execFileSync(
      process.execPath,
      ["--import", "tsx", "scripts/build.tsx", "--server"],
      {
        stdio: "inherit",
      },
    );
    execFileSync("go", ["build", "-o", ".generated/api", "./cmd/api"], {
      stdio: "inherit",
    });
    if (child?.exitCode === null && child.signalCode === null) {
      child.kill();
      await once(child, "exit");
    }
    if (!controller.signal.aborted) {
      child = spawn("./.generated/api", ["--dev"], { stdio: "inherit" });
      child.on("error", console.error);
      child.on("exit", (code) => {
        if (code && !restarting && !controller.signal.aborted)
          console.error("Máy chủ đã dừng. Sửa mã để chạy lại.");
      });
    }
  } catch (error) {
    console.error(error);
  } finally {
    restarting = false;
    if (dirty) {
      dirty = false;
      schedule();
    }
  }
}
function schedule() {
  clearTimeout(timer);
  timer = setTimeout(restart, 250);
}
for (const dir of ["src", "scripts", "cmd", "internal", "public"]) {
  watch(dir, { recursive: true, signal: controller.signal }, (_, file) => {
    if (file && !file.split("/").some((part) => part.startsWith(".")))
      schedule();
  });
}
for (const signal of ["SIGTERM", "SIGINT"]) {
  process.once(signal, () => {
    controller.abort();
    clearTimeout(timer);
    child?.kill();
  });
}
await restart();
