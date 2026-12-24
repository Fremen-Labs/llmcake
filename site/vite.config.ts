import { defineConfig } from "vite";
import react from "@vitejs/plugin-react-swc";
import path from "path";

const pagesBase = process.env.PAGES_BASE;

export default defineConfig({
  base: pagesBase && pagesBase.length > 0 ? pagesBase : "/",
  server: {
    host: "127.0.0.1",
    port: 5174,
    proxy: {
      "/v1": {
        target: "http://127.0.0.1:8787",
        changeOrigin: true,
      },
    },
  },
  plugins: [react()],
  resolve: {
    alias: {
      "@": path.resolve(__dirname, "./src"),
    },
  },
});
