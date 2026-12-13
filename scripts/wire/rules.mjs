import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

export const CLIENTS = ['web', 'expo', 'ios'];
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
    return [`${key}: the entry must be an object, {} or {"absent": {...}}`];
  }
  const problems = [];
  for (const name of Object.keys(entry)) {
    if (name !== 'absent')
      problems.push(`${key}: unknown field "${name}"; an entry holds only "absent"`);
  }
  const absent = entry.absent;
  if (absent === undefined) return problems;
  if (absent === null || typeof absent !== 'object' || Array.isArray(absent)) {
    return [...problems, `${key}: "absent" must be an object keyed by client`];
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

export function checkUsage({ fields, status, catalog }) {
  const failures = [];
  for (const key of Object.keys(catalog)) {
    if (!fields.has(key))
      failures.push(`${key}: the spec has no such response field; delete its entry`);
  }
  for (const key of fields.keys()) {
    const states = Object.fromEntries(CLIENTS.map((client) => [client, status[client].get(key)]));
    if (!(key in catalog)) {
      if (CLIENTS.every((client) => states[client] === 'used')) {
        failures.push(`${key}: no entry in ${CATALOG}; every client uses it, so add {}`);
      } else {
        const where = CLIENTS.map((client) => `${client}: ${states[client]}`).join(', ');
        failures.push(`${key}: no entry in ${CATALOG} (${where})`);
      }
      continue;
    }
    const entry = catalog[key];
    const shape = entryProblems(key, entry);
    failures.push(...shape);
    if (shape.length > 0) continue;
    const absent = entry.absent ?? {};
    for (const client of CLIENTS) {
      const used = states[client] === 'used';
      if (!used && !(client in absent)) {
        failures.push(
          `${key}: ${client} does not use it (${states[client]}) and the entry does not declare it absent`,
        );
      } else if (used && client in absent) {
        failures.push(`${key}: ${client} uses it, so absent.${client} is stale; delete it`);
      }
    }
    if (CLIENTS.every((client) => client in absent)) {
      failures.push(`${key}: absent on every client; the server should stop sending it`);
    }
  }
  return failures;
}

export function countStatuses(fields, status) {
  const counts = {};
  for (const client of CLIENTS) {
    counts[client] = {};
    for (const key of fields.keys()) {
      const state = status[client].get(key);
      counts[client][state] = (counts[client][state] ?? 0) + 1;
    }
  }
  return counts;
}
