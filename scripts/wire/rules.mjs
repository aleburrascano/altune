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

function entryProblems(key, entry) {
  if (entry === null || typeof entry !== 'object' || Array.isArray(entry)) {
    return [`${key}: the entry must be an object, {"absent": {...}}`];
  }
  const problems = [];
  for (const name of Object.keys(entry)) {
    if (name !== 'absent')
      problems.push(`${key}: unknown field "${name}"; an entry holds only "absent"`);
  }
  const absent = entry.absent;
  if (absent === null || typeof absent !== 'object' || Array.isArray(absent)) {
    return [...problems, `${key}: "absent" must be an object keyed by client`];
  }
  if (Object.keys(absent).length === 0) {
    problems.push(`${key}: the entry declares nothing absent; delete it`);
  }
  for (const [client, why] of Object.entries(absent)) {
    if (!CLIENTS.includes(client)) {
      problems.push(`${key}: absent.${client} is not a client (${CLIENTS.join(', ')})`);
    } else if (isPlaceholder(why)) {
      problems.push(
        `${key}: absent.${client} has no real reason (${JSON.stringify(why)}); write at least ${MIN_WHY} characters that say why ${client} does not use it`,
      );
    }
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
    const absent = entry.absent;
    if (who.length === 0) {
      failures.push(
        `${key}: no client consumes a route that returns it, so it needs no entry; delete it`,
      );
      continue;
    }
    for (const client of CLIENTS) {
      if (!(client in absent)) {
        if (who.includes(client) && status[client].get(key) !== 'used') {
          failures.push(
            `${key}: ${client} does not use it (${status[client].get(key)}) and the entry does not declare it absent`,
          );
        }
      } else if (!who.includes(client)) {
        failures.push(
          `${key}: ${client} consumes no route that returns it, so absent.${client} is not needed; delete it`,
        );
      } else if (status[client].get(key) === 'used') {
        failures.push(`${key}: ${client} uses it, so absent.${client} is stale; delete it`);
      }
    }
    const scriptUses = SUPPLEMENTARY.some(
      (client) => consumers.get(key).has(client) && status[client].get(key) === 'used',
    );
    if (who.every((client) => client in absent) && !scriptUses) {
      failures.push(
        `${key}: absent on every client that consumes it (${who.join(', ')}); the server should stop sending it`,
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
