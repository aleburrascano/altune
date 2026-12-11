import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { describe, expect, it } from 'vitest';
import { ACCOUNT_PATH } from '@features/account';
import { LIBRARY_PATH, LIBRARY_ROUTE_PATTERNS } from '@features/library';
import { SEARCH_PATH, SEARCH_ROUTE_PATTERNS } from '@features/search';
import { SETTINGS_PATH } from '@features/settings';
import { AUTH_LANDING_PATH } from '@shared/auth';
import { WEB_SCREEN_ROUTES } from '@shared/telemetry';

const ROUTES_FILE = join(__dirname, '..', 'view', 'Routes.tsx');
const HOME_PATH = '/';
const UNKNOWN_ROUTE = '*';

const ROUTES_IN_USE: readonly string[] = [
  ...Object.values(ACCOUNT_PATH),
  ...Object.values(AUTH_LANDING_PATH),
  HOME_PATH,
  SEARCH_PATH,
  ...Object.values(SEARCH_ROUTE_PATTERNS),
  LIBRARY_PATH,
  ...Object.values(LIBRARY_ROUTE_PATTERNS),
  SETTINGS_PATH,
  UNKNOWN_ROUTE,
];

const ROUTE_WITH_PATH_OR_INDEX = /<Route\s[^>]*?(?:\bpath=|\bindex\b)/gs;

function routeElementCount(source: string): number {
  return Array.from(source.matchAll(ROUTE_WITH_PATH_OR_INDEX)).length;
}

describe('the web screen list', () => {
  it('has one catalog screen for each route the app declares', () => {
    expect([...ROUTES_IN_USE].sort()).toEqual([...WEB_SCREEN_ROUTES].sort());
  });

  it('declares no route in Routes.tsx that the catalog lacks a screen for', () => {
    const source = readFileSync(ROUTES_FILE, 'utf8');
    expect(routeElementCount(source)).toBe(WEB_SCREEN_ROUTES.length);
  });
});
