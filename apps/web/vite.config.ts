import { fileURLToPath } from 'node:url';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import { loadEnv } from 'vite';
import type { ProxyOptions } from 'vite';
import { defineConfig } from 'vitest/config';

function fromHere(path: string): string {
  return fileURLToPath(new URL(path, import.meta.url));
}

const PROXIED_PATHS = ['/auth', '/v1', '/health'];

function proxyTo(apiUrl: string | undefined): Record<string, ProxyOptions> {
  const proxy: Record<string, ProxyOptions> = {};
  if (apiUrl === undefined || apiUrl === '') return proxy;
  for (const path of PROXIED_PATHS) {
    proxy[path] = { target: apiUrl, changeOrigin: true, secure: true };
  }
  return proxy;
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
      include: ['src/**/*.test.{ts,tsx}'],
    },
  };
});
