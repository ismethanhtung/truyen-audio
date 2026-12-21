import react from "@vitejs/plugin-react";
import path from "node:path";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      "@": path.resolve(__dirname, "src"),
    },
  },
  server: {
    port: 3000,
    host: "0.0.0.0",
    proxy: {
      "/api": {
        target: process.env.API_TARGET || "https://truyen-api.thanhtung.xyz",
        changeOrigin: true,
      },
      "/thanhtung/": {
        target: process.env.API_TARGET || "https://truyen-api.thanhtung.xyz",
        changeOrigin: true,
        cookieDomainRewrite: "",
        headers: {
          Origin: process.env.API_TARGET || "https://truyen-api.thanhtung.xyz",
        },
        configure(proxy) {
          proxy.on("proxyRes", (proxyRes) => {
            const cookies = proxyRes.headers["set-cookie"];
            if (cookies) {
              proxyRes.headers["set-cookie"] = cookies.map((c) =>
                c.replace(/;\s*Secure/gi, ""),
              );
            }
          });
        },
      },
    },
  },
  build: {
    target: "es2022",
    outDir: "dist",
  },
});
