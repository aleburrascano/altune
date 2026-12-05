import * as fs from 'fs';
import * as path from 'path';
import * as config from '@shared/apiConfig';

const MIN_CONFIG_USERS = 2;
const SRC_ROOT = path.resolve(__dirname, '../../..');
const API_CONFIG_DIR = path.resolve(SRC_ROOT, 'shared/apiConfig');
const CONFIG_NAMES = ['resolveApiBase', 'REQUEST_TIMEOUT_MS', 'LONG_REQUEST_TIMEOUT_MS'];
const BARREL_SPECIFIER = /^(@shared\/apiClient|(\.{1,2}\/)+(.*\/)?apiClient)$/;
const CONFIG_IMPORT =
  /import\s*\{[^}]*\b(resolveApiBase|REQUEST_TIMEOUT_MS)\b[^}]*\}\s*from\s*'@shared\/apiConfig'/;
const IMPORT_STATEMENT = /import\s+(?:type\s+)?\{([^}]*)\}\s*from\s*'([^']+)'/g;
const IMPORT_ALIAS_SEPARATOR = /\s+as\s+/;
const TEST_FILE_PATH = /__tests__|\.test\.tsx?$|[\\/]jest[\\/]/;
const TYPESCRIPT_FILE_NAME = /\.tsx?$/;
const EXPECTED_REQUEST_TIMEOUT_MS = 15_000;

function importsConfigFromBarrel(source: string): boolean {
  for (const match of source.matchAll(IMPORT_STATEMENT)) {
    const names = (match[1] ?? '')
      .split(',')
      .map((n) => n.trim().split(IMPORT_ALIAS_SEPARATOR)[0] ?? '');
    if (BARREL_SPECIFIER.test(match[2] ?? '') && names.some((n) => CONFIG_NAMES.includes(n))) {
      return true;
    }
  }
  return false;
}

function isTest(file: string): boolean {
  return TEST_FILE_PATH.test(file);
}

function sourceFiles(dir: string): string[] {
  const outsideApiConfig = fs
    .readdirSync(dir, { withFileTypes: true })
    .filter((entry) => path.join(dir, entry.name) !== API_CONFIG_DIR);
  return outsideApiConfig.flatMap((entry) => {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) return sourceFiles(full);
    if (TYPESCRIPT_FILE_NAME.test(entry.name) && !isTest(full)) return [full];
    return [];
  });
}

describe('apiClient config', () => {
  it('exposes the api base check and the 15s timeout', () => {
    expect(config.resolveApiBase({ kind: 'configured', mode: 'dev', value: undefined })).toBe(
      'http://127.0.0.1:8000',
    );
    expect(config.REQUEST_TIMEOUT_MS).toBe(EXPECTED_REQUEST_TIMEOUT_MS);
  });

  it('is imported from apiConfig by every caller, never from the apiClient barrel', () => {
    const files = sourceFiles(SRC_ROOT);
    const offenders = files.filter((f) => importsConfigFromBarrel(fs.readFileSync(f, 'utf8')));
    const users = files.filter((f) => CONFIG_IMPORT.test(fs.readFileSync(f, 'utf8')));
    expect(offenders).toEqual([]);
    expect(users.length).toBeGreaterThanOrEqual(MIN_CONFIG_USERS);
  });

  it('flags barrel imports of config constants', () => {
    expect(importsConfigFromBarrel(`import { resolveApiBase } from '@shared/apiClient';`)).toBe(
      true,
    );
    expect(importsConfigFromBarrel(`import { resolveApiBase } from '../apiClient';`)).toBe(true);
  });

  it('allows apiConfig and non-config barrel imports', () => {
    expect(importsConfigFromBarrel(`import { resolveApiBase } from '@shared/apiConfig';`)).toBe(
      false,
    );
    expect(importsConfigFromBarrel(`import { createApiClient } from '@shared/apiClient';`)).toBe(
      false,
    );
  });
});

const CONFIGURED = 'https://api.altune.app';

interface Build {
  configured: string | undefined;
  mode: 'dev' | 'release';
  surface: config.AppSurface;
  pageOrigin: string | null;
}

function installedFor(build: Build): string {
  return config.resolveApiBase(
    config.apiBaseSource(build.configured, build.mode, build.surface, build.pageOrigin),
  );
}

describe('the API base a build installs', () => {
  it('is the origin that served the page in a release web build', () => {
    expect(
      installedFor({
        configured: undefined,
        mode: 'release',
        surface: 'web',
        pageOrigin: 'https://altune.app',
      }),
    ).toBe('https://altune.app');
  });

  it('ignores a configured value in a release web build', () => {
    expect(
      installedFor({
        configured: CONFIGURED,
        mode: 'release',
        surface: 'web',
        pageOrigin: 'https://altune.app',
      }),
    ).toBe('https://altune.app');
  });

  it.each([[null], ['']])(
    'fails at startup in a release web build whose page origin is %p, even with a configured value',
    (pageOrigin) => {
      expect(() =>
        installedFor({ configured: CONFIGURED, mode: 'release', surface: 'web', pageOrigin }),
      ).toThrow('takes its API base from the page origin');
    },
  );

  it('is the loopback default in the static export, which renders with no window and calls nothing', () => {
    expect(
      installedFor({
        configured: CONFIGURED,
        mode: 'release',
        surface: 'prerender',
        pageOrigin: null,
      }),
    ).toBe('http://127.0.0.1:8000');
  });

  it('is the configured value in a development web build, where Metro serves the page', () => {
    expect(
      installedFor({
        configured: CONFIGURED,
        mode: 'dev',
        surface: 'web',
        pageOrigin: 'http://localhost:8081',
      }),
    ).toBe(CONFIGURED);
  });

  it('is the configured value on native release, which has no page origin', () => {
    expect(
      installedFor({
        configured: CONFIGURED,
        mode: 'release',
        surface: 'native',
        pageOrigin: null,
      }),
    ).toBe(CONFIGURED);
  });

  it('still requires the configured value on native release', () => {
    expect(() =>
      installedFor({ configured: undefined, mode: 'release', surface: 'native', pageOrigin: null }),
    ).toThrow('Missing required environment variable EXPO_PUBLIC_API_URL');
  });

  it('fails at startup for a plaintext page origin on a remote host, naming the page origin', () => {
    expect(() =>
      installedFor({
        configured: undefined,
        mode: 'release',
        surface: 'web',
        pageOrigin: 'http://altune.app',
      }),
    ).toThrow('Insecure page origin "http://altune.app"');
  });

  it('fails at startup for a malformed page origin, naming the page origin', () => {
    expect(() =>
      installedFor({ configured: undefined, mode: 'release', surface: 'web', pageOrigin: 'null' }),
    ).toThrow('Invalid page origin "null"');
  });
});
