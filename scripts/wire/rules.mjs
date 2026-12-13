import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

export const CLIENTS = ['web', 'ios', 'overseer'];
export const SUPPLEMENTARY = ['ops'];
export const ALL_CLIENTS = [...CLIENTS, ...SUPPLEMENTARY];
export const CATALOG = 'spec/wire/usage.json';
export const MIN_WHY = 15;

const PLACEHOLDER_WORDS =
  /\b(todo|tbd|tba|later|fixme|wip|n\/?a|none|unknown|placeholder|temporary|temp|for now|not yet|someday|soon|maybe|the owner decides|decide|pending)\b/gi;

export function readCatalog(root) {
  const path = join(root, CATALOG);
  if (!existsSync(path)) throw new Error(`${CATALOG} is missing`);
  let parsed;
  try {
    parsed = JSON.parse(readFileSync(path, 'utf8'));
  } catch (error) {
    throw new Error(`${CATALOG} is not valid JSON: ${error.message}`);
  }
  if (parsed === null || typeof parsed !== 'object' || Array.isArray(parsed)) {
    throw new Error(`${CATALOG} must be an object keyed by Schema.field`);
  }
  return parsed;
}

export function isPlaceholder(why) {
  if (typeof why !== 'string') return true;
  const text = why.trim();
  if (text.length < MIN_WHY) return true;
  return text.replaceAll(PLACEHOLDER_WORDS, '').replaceAll(/[\W_]+/g, '') === '';
}

const KINDS = ['absent', 'pending', 'retire', 'keep'];
const PER_CLIENT = ['absent', 'pending'];
const ISSUE = /^#\d+$/;

function clientProblems(key, entry, kind) {
  const table = entry[kind];
  if (table === null || typeof table !== 'object' || Array.isArray(table)) {
    return [`${key}: "${kind}" must be an object keyed by client`];
  }
  const problems = [];
  if (Object.keys(table).length === 0) {
    problems.push(`${key}: ${kind} declares nothing; delete it`);
  }
  for (const [client, value] of Object.entries(table)) {
    if (!CLIENTS.includes(client)) {
      problems.push(`${key}: ${kind}.${client} is not a client (${CLIENTS.join(', ')})`);
    } else if (kind === 'absent' && isPlaceholder(value)) {
      problems.push(
        `${key}: absent.${client} has no real reason (${JSON.stringify(value)}); write at least ${MIN_WHY} characters that say why ${client} does not use it`,
      );
    } else if (kind === 'pending' && !(typeof value === 'string' && ISSUE.test(value))) {
      problems.push(
        `${key}: pending.${client} must be an issue number like "#123" (${JSON.stringify(value)})`,
      );
    }
  }
  return problems;
}

function entryProblems(key, entry) {
  if (entry === null || typeof entry !== 'object' || Array.isArray(entry)) {
    return [`${key}: the entry must be an object holding ${KINDS.join(', ')}`];
  }
  const problems = [];
  const kinds = Object.keys(entry);
  for (const name of kinds) {
    if (!KINDS.includes(name))
      problems.push(`${key}: unknown field "${name}"; an entry holds only ${KINDS.join(', ')}`);
  }
  const known = kinds.filter((name) => KINDS.includes(name));
  if (known.length === 0 && problems.length === 0) {
    problems.push(`${key}: the entry declares nothing; delete it`);
  }
  const whole = known.filter((name) => !PER_CLIENT.includes(name));
  if (whole.length > 0 && known.length > 1) {
    problems.push(
      `${key}: ${whole[0]} covers every client, so the entry holds nothing else (found ${known.join(', ')})`,
    );
  }
  for (const kind of known.filter((name) => PER_CLIENT.includes(name))) {
    problems.push(...clientProblems(key, entry, kind));
  }
  if ('absent' in entry && 'pending' in entry) {
    for (const client of Object.keys(entry.absent ?? {})) {
      if (client in (entry.pending ?? {})) {
        problems.push(`${key}: ${client} is both absent and pending; choose one`);
      }
    }
  }
  if ('retire' in entry && !(typeof entry.retire === 'string' && ISSUE.test(entry.retire))) {
    problems.push(
      `${key}: retire must be an issue number like "#123" (${JSON.stringify(entry.retire)})`,
    );
  }
  if ('keep' in entry && isPlaceholder(entry.keep)) {
    problems.push(
      `${key}: keep has no real reason (${JSON.stringify(entry.keep)}); write at least ${MIN_WHY} characters that name the standard that expects it`,
    );
  }
  return problems;
}

export function checkUsage({ fields, consumers, status, catalog }) {
  const failures = [];
  for (const key of Object.keys(catalog)) {
    if (!fields.has(key))
      failures.push(`${key}: the spec has no such response field; delete its entry`);
  }
  for (const key of fields.keys()) {
    const who = CLIENTS.filter((client) => consumers.get(key).has(client));
    const entry = catalog[key];
    if (entry === undefined) {
      for (const client of who) {
        if (status[client].get(key) !== 'used') {
          failures.push(
            `${key}: ${client} does not use it (${status[client].get(key)}) and the catalog does not declare it absent`,
          );
        }
      }
      continue;
    }
    const shape = entryProblems(key, entry);
    failures.push(...shape);
    if (shape.length > 0) continue;
    if (who.length === 0) {
      failures.push(
        `${key}: no client consumes a route that returns it, so it needs no entry; delete it`,
      );
      continue;
    }
    const whole = ['retire', 'keep'].find((kind) => kind in entry);
    if (whole) {
      for (const client of who) {
        if (status[client].get(key) === 'used') {
          failures.push(`${key}: ${client} uses it, so ${whole} is stale; delete it`);
        }
      }
      continue;
    }
    const absent = entry.absent ?? {};
    const pending = entry.pending ?? {};
    for (const client of CLIENTS) {
      const declared = client in absent ? 'absent' : client in pending ? 'pending' : undefined;
      if (!declared) {
        if (who.includes(client) && status[client].get(key) !== 'used') {
          failures.push(
            `${key}: ${client} does not use it (${status[client].get(key)}) and the entry does not declare it absent`,
          );
        }
      } else if (!who.includes(client)) {
        failures.push(
          `${key}: ${client} consumes no route that returns it, so ${declared}.${client} is not needed; delete it`,
        );
      } else if (status[client].get(key) === 'used') {
        failures.push(`${key}: ${client} uses it, so ${declared}.${client} is stale; delete it`);
      }
    }
    const scriptUses = SUPPLEMENTARY.some(
      (client) => consumers.get(key).has(client) && status[client].get(key) === 'used',
    );
    if (who.every((client) => client in absent) && !scriptUses) {
      failures.push(
        `${key}: absent on every client that consumes it (${who.join(', ')}); retire it with "retire": "#<issue>" or, for a standard, "keep"`,
      );
    }
  }
  return failures;
}

export function countStatuses(fields, consumers, status) {
  const counts = {};
  for (const client of ALL_CLIENTS) {
    counts[client] = { consumed: 0 };
    for (const key of fields.keys()) {
      if (!consumers.get(key).has(client)) continue;
      counts[client].consumed += 1;
      const state = status[client].get(key);
      counts[client][state] = (counts[client][state] ?? 0) + 1;
    }
  }
  return counts;
}
