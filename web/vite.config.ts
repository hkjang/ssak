import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";
import { resolve } from "node:path";

export default defineConfig({
  plugins: [react()],
  test: {
    exclude: ["e2e/**", "node_modules/**"],
  },
  build: {
    outDir: resolve(import.meta.dirname, "../internal/webui/dist"),
    emptyOutDir: true,
    sourcemap: false,
  },
  server: {
    proxy: {
      "/api": "http://localhost:8080",
      "/auth": "http://localhost:8080",
      "/hooks": "http://localhost:8080",
      "/callbacks": "http://localhost:8080",
      "/mcp": "http://localhost:8080",
    },
  },
});
