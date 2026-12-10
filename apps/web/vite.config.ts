import { fileURLToPath } from 'node:url';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import { loadEnv } from 'vite';
import { defineConfig } from 'vitest/config';
import { proxyTo } from '#scripts/devProxy';

function fromHere(path: string): string {
  return fileURLToPath(new URL(path, import.meta.url));
}

export default defineConfig(({ mode }) => {
  const apiUrl = loadEnv(mode, process.cwd(), 'ALTUNE_').ALTUNE_API_URL;
  const proxy = proxyTo(apiUrl);
  return {
    plugins: [react(), tailwindcss()],
    resolve: {
      alias: {
        '@features': fromHere('./src/features'),
        '@shared': fromHere('./src/shared'),
        '@generated': fromHere('./src/generated'),
        '@testing': fromHere('./testing'),
        '@': fromHere('./src'),
      },
    },
    server: { proxy },
    test: {
      environment: 'jsdom',
      setupFiles: ['./testing/setup.ts'],
      include: ['src/**/*.test.{ts,tsx}', 'scripts/**/*.test.ts', 'testing/**/*.test.ts'],
    },
  };
});
