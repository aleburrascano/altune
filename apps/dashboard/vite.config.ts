import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  base: "/overseer/",
  plugins: [react(), tailwindcss()],
  build: {
    outDir: "../../services/go-api/internal/overseer/internal/adapters/webui/dist",
    emptyOutDir: false,
  },
  test: {
    environment: "jsdom",
    globals: true,
    setupFiles: ["./src/test/setup.ts"],
  },
});
