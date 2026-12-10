import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

const DOM_UNIT_TESTS = ["src/hooks/useSeries.test.ts"];

export default defineConfig(({ mode }) => ({
  base: "/overseer/",
  plugins: mode === "test" ? [react()] : [react(), tailwindcss()],
  build: {
    outDir: "../../apps/api/overseer/internal/adapters/webui/dist",
    emptyOutDir: false,
  },
  test: {
    pool: "threads",
    globals: true,
    projects: [
      {
        extends: true,
        test: {
          name: "unit",
          environment: "node",
          isolate: false,
          include: ["src/**/*.test.ts"],
          exclude: DOM_UNIT_TESTS,
        },
      },
      {
        extends: true,
        test: {
          name: "dom",
          environment: "jsdom",
          setupFiles: ["./src/test/setup.ts"],
          include: ["src/**/*.test.tsx", ...DOM_UNIT_TESTS],
        },
      },
    ],
  },
}));
