import { existsSync, mkdirSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { Unreadable } from './files.mjs';
import { parseFeature } from './model.mjs';
import { CLAIM, CODE, OWNER, resolve } from './resolve.mjs';

const FIELD_ORDER = [
  'says',
  'absent',
  'code',
  'screens',
  'routes',
  'events',
  'errors',
  'strings',
  'cases',
  'actions',
  'usecases',
  'server',
];

function globToRegExp(glob) {
  const escaped = glob.replace(/[.+?^${}()|[\]\\]/g, '\\$&').replace(/\*/g, '.*');
  return new RegExp(`^${escaped}$`);
}

function expandRoutes(entries, ids, featureId) {
  const out = [];
  for (const entry of entries) {
    const matched = entry.includes('*')
      ? ids.filter((id) => globToRegExp(entry).test(id))
      : ids.filter((id) => id === entry);
    if (matched.length === 0)
      throw new Unreadable(
        `draft: ${featureId}: the route ${entry} matches no operation in the contract`,
      );
    out.push(...matched.filter((id) => !out.includes(id)));
  }
  return out.map((id) => ({ id }));
}

function build(id, seed, sets, routeIds) {
  const code = typeof seed.code === 'string' ? sets[seed.code] : seed.code;
  if (code === undefined)
    throw new Unreadable(
      `draft: ${id}: code names the set ${JSON.stringify(seed.code)}, which the seed does not define`,
    );
  const value = {
    ...seed,
    code,
    routes: seed.routes ? expandRoutes(seed.routes, routeIds, id) : undefined,
  };
  const ordered = {};
  for (const field of FIELD_ORDER) {
    const entry = field === 'says' ? (value.says ?? 'unwritten') : value[field];
    if (entry !== undefined && !(Array.isArray(entry) && entry.length === 0))
      ordered[field] = entry;
  }
  return ordered;
}

function refused(entry) {
  return (
    entry.type === CLAIM ||
    (entry.type === CODE && entry.message.includes('does not exist')) ||
    (entry.type === OWNER && entry.message.includes('is claimed by'))
  );
}

export function draft(ctx, outDir) {
  const seed = ctx.files.readJson(ctx.config.sources.draft);
  const routeKind = ctx.kinds.find((kind) => kind.name === 'routes');
  const routeIds = [...routeKind.universe(ctx).keys()];
  const features = new Map();
  const files = new Map();
  for (const [id, entry] of Object.entries(seed.features)) {
    const value = build(id, entry, seed.codeSets, routeIds);
    const text = `${JSON.stringify(value, null, 2)}\n`;
    features.set(id, parseFeature(`${id}.json`, text, ctx.config.platforms));
    files.set(id, text);
  }
  const bad = resolve({ features, kinds: ctx.kinds, platforms: ctx.config.platforms, ctx }).filter(
    refused,
  );
  if (bad.length > 0)
    throw new Unreadable(
      `draft: the seed contradicts the catalogs, so nothing was written:\n${bad.map((entry) => `  ${entry.feature}: ${entry.message}`).join('\n')}`,
    );

  mkdirSync(outDir, { recursive: true });
  const written = [];
  const kept = [];
  for (const [id, text] of files) {
    const path = join(outDir, `${id}.json`);
    if (existsSync(path)) {
      kept.push(id);
      continue;
    }
    writeFileSync(path, text, { flag: 'wx' });
    written.push(id);
  }
  return { written, kept };
}
