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
  },
});
