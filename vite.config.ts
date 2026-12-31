import react from "@vitejs/plugin-react";
import fs from "node:fs";
import path from "node:path";
import zlib from "node:zlib";
import { defineConfig, type Plugin } from "vite";

function localDictDevPlugin(): Plugin {
  const gzCache = new Map<string, Buffer>();
  const dictMap: Record<string, { file: string; mime: string }> = {
    "/api/dict/bundle": { file: "bundle.tsv", mime: "text/tab-separated-values; charset=utf-8" },
    "/api/dict/hanviet": { file: "HanViet.txt", mime: "text/plain; charset=utf-8" },
    "/api/dict/blacklist": { file: "Blacklist.txt", mime: "text/plain; charset=utf-8" },
  };
  return {
    name: "local-dict-dev-plugin",
    configureServer(server) {
      server.middlewares.use((req, res, next) => {
        const pathname = (req.url || "").split("?")[0];
        const entry = dictMap[pathname];
        if (entry) {
          const full = path.resolve(__dirname, "dict", entry.file);
          if (!fs.existsSync(full)) return next();
          let gz = gzCache.get(entry.file);
          if (!gz) {
            gz = zlib.gzipSync(fs.readFileSync(full), { level: 1 });
            gzCache.set(entry.file, gz);
          }
          res.setHeader("Content-Type", entry.mime);
          res.setHeader("Content-Encoding", "gzip");
          res.setHeader("Content-Length", String(gz.length));
          res.setHeader("Cache-Control", "public, max-age=86400");
          res.end(gz);
          return;
        }
        if (pathname === "/api/dict/overrides") {
          res.setHeader("Content-Type", "application/json");
          res.end(JSON.stringify({ storyId: 0, global: {}, story: {} }));
          return;
        }
        next();
      });
    },
  };
}

export default defineConfig({
  plugins: [react(), localDictDevPlugin()],
  resolve: {
    alias: {
      "@": path.resolve(__dirname, "src"),
    },
  },
  server: {
    port: Number(process.env.PORT) || 3000,
    host: "0.0.0.0",
    proxy: {
      "/api": {
        target: process.env.API_TARGET || "https://truyen-api.thanhtung.xyz",
        changeOrigin: true,
      },
      "/thanhtung/": {
        target: process.env.API_TARGET || "https://truyen-api.thanhtung.xyz",
        changeOrigin: true,
      },
    },
  },
  build: {
    target: "es2022",
    outDir: "dist",
    rollupOptions: {
      output: {
        manualChunks(id) {
          if (id.includes("node_modules/react-dom") || id.includes("node_modules/react/")) {
            return "vendor-react";
          }
        },
      },
    },
  },
});
