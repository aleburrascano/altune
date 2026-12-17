import { fileURLToPath } from 'node:url';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import { loadEnv } from 'vite';
import { defineConfig } from 'vitest/config';
import { gitHeadOrUndefined, resolveBuildSha } from '#scripts/buildSha';
import { proxyTo } from '#scripts/devProxy';

function fromHere(path: string): string {
  return fileURLToPath(new URL(path, import.meta.url));
}

const DOM_UNIT_TESTS = [
  'src/features/search/__tests__/queries.test.ts',
  'src/shared/auth/__tests__/authStorage.test.ts',
  'src/shared/devicePrefs/__tests__/themeRoot.test.ts',
  'testing/__tests__/axe.test.ts',
];

export default defineConfig(({ mode }) => {
  const apiUrl = loadEnv(mode, process.cwd(), 'ALTUNE_').ALTUNE_API_URL;
  const proxy = proxyTo(apiUrl);
  return {
    define: { __BUILD_SHA__: JSON.stringify(resolveBuildSha(process.env, gitHeadOrUndefined)) },
    plugins: mode === 'test' ? [react()] : [react(), tailwindcss()],
    resolve: {
      alias: {
        '@features': fromHere('./src/features'),
        '@shared': fromHere('./src/shared'),
        '@generated': fromHere('./src/generated'),
        '@fonts': fromHere('../../packages/design-tokens/fonts'),
        '@testing': fromHere('./testing'),
        '@': fromHere('./src'),
      },
    },
    server: {
      proxy,
      fs: { allow: [fromHere('.'), fromHere('../../packages/design-tokens/fonts')] },
    },
    test: {
      pool: 'threads',
      isolate: false,
      projects: [
        {
          extends: true,
          test: {
            name: 'unit',
            environment: 'node',
            include: ['src/**/*.test.ts', 'scripts/**/*.test.ts', 'testing/**/*.test.ts'],
            exclude: DOM_UNIT_TESTS,
          },
        },
        {
          extends: true,
          test: {
            name: 'dom',
            environment: 'jsdom',
            setupFiles: ['./testing/setup.ts'],
            include: ['src/**/*.test.tsx', ...DOM_UNIT_TESTS],
          },
        },
      ],
    },
  };
});
