import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

const SCRIPT_ROOT = 'scripts/ops';
const SKIPPED_DIR = /^(__tests__|node_modules|testdata)$/;
const SCRIPT_FILE = /\.(sh|mjs)$/;

function scriptTexts(root, dir, out = []) {
  if (!existsSync(join(root, dir))) return out;
  for (const entry of readdirSync(join(root, dir), { withFileTypes: true })) {
    if (entry.isDirectory()) {
      if (!SKIPPED_DIR.test(entry.name)) scriptTexts(root, join(dir, entry.name), out);
    } else if (SCRIPT_FILE.test(entry.name)) {
      out.push(readFileSync(join(root, dir, entry.name), 'utf8'));
    }
  }
  return out;
}

function mentions(text, routeId) {
  const path = routeId
    .slice(routeId.indexOf(' ') + 1)
    .split('{')[0]
    .replace(/\/$/, '');
  return new RegExp(`${path.replaceAll(/[.*+?^${}()|[\]\\]/g, '\\$&')}(?![\\w/-])`).test(text);
}

export function opsRoutes(root, routes) {
  const texts = scriptTexts(root, SCRIPT_ROOT);
  const byRoute = new Map();
  for (const routeId of routes.keys()) {
    const readers = texts.filter((text) => mentions(text, routeId));
    if (readers.length > 0) byRoute.set(routeId, readers);
  }
  return byRoute;
}

export function opsStatuses(fields, routes, byRoute) {
  const status = new Map();
  const read = (texts, field) =>
    texts.some((text) => new RegExp(`(?:\\.|["'])${field}\\b`).test(text));
  for (const [routeId, texts] of byRoute) {
    for (const schema of routes.get(routeId)) {
      for (const [key, entry] of fields) {
        if (entry.schema !== schema) continue;
        if (status.get(key) !== 'used')
          status.set(key, read(texts, entry.field) ? 'used' : 'unused');
      }
    }
  }
  return status;
}
