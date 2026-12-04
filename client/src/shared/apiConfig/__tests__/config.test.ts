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

function importsConfigFromBarrel(source: string): boolean {
  for (const match of source.matchAll(IMPORT_STATEMENT)) {
    const names = (match[1] ?? '').split(',').map((n) => n.trim().split(/\s+as\s+/)[0] ?? '');
    if (BARREL_SPECIFIER.test(match[2] ?? '') && names.some((n) => CONFIG_NAMES.includes(n))) {
      return true;
    }
  }
  return false;
}

function isTest(file: string): boolean {
  return /__tests__|\.test\.tsx?$|[\\/]jest[\\/]/.test(file);
}

function sourceFiles(dir: string): string[] {
  const outsideApiConfig = fs
    .readdirSync(dir, { withFileTypes: true })
    .filter((entry) => path.join(dir, entry.name) !== API_CONFIG_DIR);
  return outsideApiConfig.flatMap((entry) => {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) return sourceFiles(full);
    return /\.tsx?$/.test(entry.name) && !isTest(full) ? [full] : [];
  });
}

describe('apiClient config', () => {
  it('exposes the api base check and the 15s timeout', () => {
    expect(config.resolveApiBase(undefined, 'dev')).toBe('http://127.0.0.1:8000');
    expect(config.REQUEST_TIMEOUT_MS).toBe(15000);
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

const CONFIGURED = 'https://altune.duckdns.org';

function installedFor(mode: 'dev' | 'release', pageOrigin: string | null): string {
  return config.resolveApiBase(config.apiBaseSource(CONFIGURED, mode, pageOrigin), mode);
}

describe('the API base a build installs', () => {
  it('is the origin that served the page in a release web build', () => {
    expect(installedFor('release', 'https://altune.app')).toBe('https://altune.app');
  });

  it('is the configured value in a development web build, where Metro serves the page', () => {
    expect(installedFor('dev', 'http://localhost:8081')).toBe(CONFIGURED);
  });

  it('is the configured value on native, which has no page origin', () => {
    expect(installedFor('release', null)).toBe(CONFIGURED);
  });

  it('is the configured value when the page origin is empty', () => {
    expect(installedFor('release', '')).toBe(CONFIGURED);
  });

  it('still fails at startup for a plaintext page origin on a remote host', () => {
    expect(() => installedFor('release', 'http://altune.app')).toThrow(
      'Insecure EXPO_PUBLIC_API_URL "http://altune.app"',
    );
  });

  it('still fails at startup for a malformed page origin', () => {
    expect(() => installedFor('release', 'null')).toThrow('Invalid EXPO_PUBLIC_API_URL "null"');
  });
});
