import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { ACCOUNT_PATH } from '@features/account';
import { LIBRARY_PATH, LIBRARY_ROUTE_PATTERNS } from '@features/library';
import { PLAYER_OVERLAY_ROUTES } from '@features/playback';
import { FAVORITES_PATH, SEARCH_ROUTE_PATTERNS } from '@features/search';
import { SETTINGS_PATH } from '@features/settings';
import { AUTH_LANDING_PATH } from '@shared/auth';
import { SEARCH_PATH } from '@shared/routes';
import { WEB_SCREEN_ROUTES } from '@shared/telemetry';
import { describe, expect, it } from 'vitest';

const ROUTES_FILE = join(__dirname, '..', 'view', 'Routes.tsx');
const HOME_PATH = '/';
const ROUTE_WITH_PATH = /<Route\b[^>]*?\bpath=(?:"([^"]*)"|\{([^}]*)\})/gs;
const ROUTE_WITH_INDEX = /<Route\b[^>]*?\bindex\b/gs;

function expressionsOf(
  name: string,
  paths: Readonly<Record<string, string>>,
): readonly (readonly [string, string])[] {
  return Object.entries(paths).map(([key, path]) => [`${name}.${key}`, path] as const);
}

const KNOWN_EXPRESSIONS: ReadonlyMap<string, string> = new Map([
  ...expressionsOf('ACCOUNT_PATH', ACCOUNT_PATH),
  ...expressionsOf('AUTH_LANDING_PATH', AUTH_LANDING_PATH),
  ...expressionsOf('SEARCH_ROUTE_PATTERNS', SEARCH_ROUTE_PATTERNS),
  ...expressionsOf('LIBRARY_ROUTE_PATTERNS', LIBRARY_ROUTE_PATTERNS),
  ['SEARCH_PATH', SEARCH_PATH],
  ['FAVORITES_PATH', FAVORITES_PATH],
  ['LIBRARY_PATH', LIBRARY_PATH],
  ['SETTINGS_PATH', SETTINGS_PATH],
]);

function pathOf(literal: string | undefined, expression: string | undefined): string {
  if (literal !== undefined) return literal;
  const text = (expression ?? '').trim();
  const known = KNOWN_EXPRESSIONS.get(text);
  if (known === undefined) {
    throw new Error(`Routes.tsx uses the path ${text}, which this test cannot resolve`);
  }
  return known;
}

function routesDeclared(source: string): readonly string[] {
  const withPath = Array.from(source.matchAll(ROUTE_WITH_PATH)).map((match) =>
    pathOf(match[1], match[2]),
  );
  const index = Array.from(source.matchAll(ROUTE_WITH_INDEX)).map(() => HOME_PATH);
  return [...withPath, ...index];
}

describe('the web screen list', () => {
  it('has one catalog screen for each path Routes.tsx declares, and no other', () => {
    const declared = routesDeclared(readFileSync(ROUTES_FILE, 'utf8'));
    expect([...declared, ...PLAYER_OVERLAY_ROUTES].sort()).toEqual([...WEB_SCREEN_ROUTES].sort());
  });
});
