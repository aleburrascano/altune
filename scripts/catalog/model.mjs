import { readdirSync, readFileSync } from 'node:fs';
import { basename, join } from 'node:path';
import { Unreadable } from './files.mjs';

export const UNWRITTEN = 'unwritten';
export const ID_PATTERN = /^[a-z][a-z0-9]*(-[a-z0-9]+)*$/;
export const ACTION_PATTERN = /^[a-z][a-z0-9]*(-[a-z0-9]+)*(\.[a-z][a-z0-9]*(-[a-z0-9]+)*)+$/;
export const METHODS = ['GET', 'PUT', 'POST', 'DELETE', 'PATCH'];
export const AUTH_LEVELS = ['public', 'user', 'operator'];
export const WRITE_MODES = ['key', 'natural'];
export const LEGACY_CALLER = 'expo';
const ROUTE_ID = new RegExp(`^(${METHODS.join('|')}) /[^\\s]*$`);
const NAME = /^[A-Za-z0-9][A-Za-z0-9_.:*-]*$/;
const CASE_PATH = /^[A-Za-z0-9][A-Za-z0-9_./-]*[A-Za-z0-9_]$/;
const MAX_SAYS = 120;

const TOP_KEYS = [
  'says',
  'absent',
  'code',
  'screens',
  'actions',
  'routes',
  'events',
  'errors',
  'strings',
  'cases',
  'server',
];
const TOP_REQUIRED = ['says', 'code'];
const ACTION_KEYS = ['id', 'screen', 'event', 'absent'];
const ACTION_REQUIRED = ['id', 'screen', 'event'];
const ROUTE_KEYS = ['id', 'auth', 'rate', 'write', 'absent', 'callers'];
const ROUTE_ABSENT_PLATFORMS = ['web', 'ios'];
const STRING_KEYS = ['prefix', 'platforms', 'reason'];
const SERVER_KEYS = ['tables', 'jobs', 'outbound', 'publishes', 'caches', 'config'];
const TABLE_KEYS = ['name', 'staging', 'onDelete', 'keep'];
const TABLE_REQUIRED = ['name', 'staging', 'onDelete', 'keep'];
const CACHE_KEYS = ['name', 'invalidatedBy'];
const STAGING_WORDS = ['user', 'global', 'reset'];

export const CONFIG_KEYS = ['platforms', 'featuresDir', 'kinds', 'sources', 'roots'];

export class CatalogProblems extends Error {
  constructor(problems) {
    super(problems.join('\n'));
    this.name = 'CatalogProblems';
    this.problems = problems;
  }
}

export const isObject = (value) =>
  value !== null && typeof value === 'object' && !Array.isArray(value);
export const isText = (value) =>
  typeof value === 'string' && value.trim() === value && value !== '' && !value.includes('\n');

class Problems {
  constructor(file) {
    this.file = file;
    this.list = [];
  }

  add(where, message) {
    this.list.push(`features: ${this.file}: ${where}: ${message}`);
  }

  keys(where, value, allowed, required = []) {
    if (!isObject(value)) {
      this.add(where, 'must be an object');
      return false;
    }
    for (const key of Object.keys(value)) {
      if (!allowed.includes(key))
        this.add(where, `unknown field "${key}", allowed: ${allowed.join(', ')}`);
    }
    for (const key of required) {
      if (!(key in value)) this.add(where, `missing field "${key}"`);
    }
    return true;
  }

  listOf(where, value, check) {
    if (!Array.isArray(value)) {
      this.add(where, 'must be a list');
      return [];
    }
    const seen = new Set();
    value.forEach((item, index) => {
      const key =
        typeof item === 'string'
          ? item
          : isObject(item)
            ? (item.id ?? item.name ?? item.prefix)
            : undefined;
      if (typeof key === 'string' && seen.has(key))
        this.add(`${where}[${index}]`, `${JSON.stringify(key)} is listed twice`);
      if (typeof key === 'string') seen.add(key);
      check(item, `${where}[${index}]`);
    });
    return value;
  }

  names(where, value) {
    this.listOf(where, value, (item, at) => {
      if (typeof item !== 'string' || !NAME.test(item))
        this.add(at, `${JSON.stringify(item)} must be a name of letters, digits and . _ : * -`);
    });
  }

  reason(where, value) {
    if (!isText(value)) this.add(where, 'a reason is required: one line of plain text');
  }
}

function checkPlatforms(problems, where, list, platforms) {
  if (!Array.isArray(list) || list.length === 0) {
    problems.add(where, `must list at least one of ${platforms.join(', ')}`);
    return;
  }
  for (const platform of list) {
    if (!platforms.includes(platform))
      problems.add(where, `${JSON.stringify(platform)} is not one of ${platforms.join(', ')}`);
  }
}

function checkCode(problems, code, absent, platforms) {
  if (!problems.keys('code', code, platforms)) return;
  for (const [platform, dirs] of Object.entries(code)) {
    if (platform in absent)
      problems.add(
        `code.${platform}`,
        `${platform} is absent for this feature, so it has no code there; remove one of the two`,
      );
    problems.listOf(`code.${platform}`, dirs, (dir, at) => {
      const ok =
        typeof dir === 'string' &&
        /^[A-Za-z0-9_.][A-Za-z0-9_./-]*[A-Za-z0-9_]$/.test(dir) &&
        !dir.split('/').includes('..');
      if (!ok)
        problems.add(
          at,
          `${JSON.stringify(dir)} must be a repo-relative directory with no trailing slash`,
        );
    });
  }
}

function checkActions(problems, id, actions) {
  problems.listOf('actions', actions, (action, at) => {
    if (!problems.keys(at, action, ACTION_KEYS, ACTION_REQUIRED)) return;
    if (
      'absent' in action &&
      problems.keys(`${at}.absent`, action.absent, ROUTE_ABSENT_PLATFORMS)
    ) {
      for (const [platform, reason] of Object.entries(action.absent))
        problems.reason(`${at}.absent.${platform}`, reason);
      if (Object.keys(action.absent).length === ROUTE_ABSENT_PLATFORMS.length)
        problems.add(
          `${at}.absent`,
          'an action cannot be absent on both clients; drop it from the feature instead',
        );
    }
    if (
      typeof action.id !== 'string' ||
      !ACTION_PATTERN.test(action.id) ||
      !action.id.startsWith(`${id}.`)
    ) {
      problems.add(
        `${at}.id`,
        `must be "${id}.<noun>.<verb>" in lower case, got ${JSON.stringify(action.id)}`,
      );
    }
    for (const key of ['screen', 'event']) {
      if (typeof action[key] !== 'string' || !/^[a-z][a-z0-9]*(_[a-z0-9]+)*$/.test(action[key]))
        problems.add(`${at}.${key}`, 'must be a catalog name in lower snake case');
    }
  });
}

function checkRoutes(problems, routes) {
  problems.listOf('routes', routes, (route, at) => {
    if (!problems.keys(at, route, ROUTE_KEYS, ['id'])) return;
    if (typeof route.id !== 'string' || !ROUTE_ID.test(route.id))
      problems.add(
        `${at}.id`,
        `must be "METHOD /path" with a method of ${METHODS.join(', ')}, got ${JSON.stringify(route.id)}`,
      );
    if ('auth' in route && !AUTH_LEVELS.includes(route.auth))
      problems.add(`${at}.auth`, `must be one of ${AUTH_LEVELS.join(', ')}`);
    if ('rate' in route && (typeof route.rate !== 'string' || !NAME.test(route.rate)))
      problems.add(`${at}.rate`, 'must be a rate class name');
    if ('absent' in route && problems.keys(`${at}.absent`, route.absent, ROUTE_ABSENT_PLATFORMS)) {
      for (const [platform, reason] of Object.entries(route.absent))
        problems.reason(`${at}.absent.${platform}`, reason);
      if (Object.keys(route.absent).length === ROUTE_ABSENT_PLATFORMS.length)
        problems.add(
          `${at}.absent`,
          'a route cannot be absent on both clients; the server owns it, so drop it from the feature instead',
        );
    }
    if ('callers' in route) {
      if (
        !Array.isArray(route.callers) ||
        route.callers.length !== 1 ||
        route.callers[0] !== LEGACY_CALLER
      )
        problems.add(
          `${at}.callers`,
          `must be ["${LEGACY_CALLER}"]: the only caller is apps/${LEGACY_CALLER}, and the route is removed with it`,
        );
      if ('absent' in route)
        problems.add(
          `${at}.callers`,
          'an expo-only route has no web or iOS caller to be absent; remove absent',
        );
    }
    if ('write' in route) {
      if (!WRITE_MODES.includes(route.write))
        problems.add(`${at}.write`, `must be one of ${WRITE_MODES.join(', ')}`);
      if (typeof route.id === 'string' && route.id.startsWith('GET '))
        problems.add(`${at}.write`, 'a read has no write mode; remove it');
    }
  });
}

function checkStrings(problems, strings, platforms) {
  problems.listOf('strings', strings, (entry, at) => {
    if (typeof entry === 'string') {
      if (!NAME.test(entry)) problems.add(at, `${JSON.stringify(entry)} must be a key prefix`);
      return;
    }
    if (!problems.keys(at, entry, STRING_KEYS, STRING_KEYS)) return;
    if (typeof entry.prefix !== 'string' || !NAME.test(entry.prefix))
      problems.add(`${at}.prefix`, 'must be a key prefix');
    checkPlatforms(problems, `${at}.platforms`, entry.platforms, platforms);
    problems.reason(`${at}.reason`, entry.reason);
  });
}

function checkTable(problems, table, at) {
  if (!problems.keys(at, table, TABLE_KEYS, TABLE_REQUIRED)) return;
  if (typeof table.name !== 'string' || !NAME.test(table.name))
    problems.add(`${at}.name`, 'must be a table name');
  const staging = table.staging;
  const stagingOk =
    STAGING_WORDS.includes(staging) ||
    (isObject(staging) &&
      Object.keys(staging).length === 1 &&
      'skip' in staging &&
      isText(staging.skip)) ||
    (isObject(staging) &&
      Object.keys(staging).length === 1 &&
      isObject(staging.child) &&
      isText(staging.child.of) &&
      isText(staging.child.column) &&
      Object.keys(staging.child).length === 2);
  if (!stagingOk)
    problems.add(
      `${at}.staging`,
      `must be ${STAGING_WORDS.join(', ')}, {"child": {"of", "column"}} or {"skip": reason}`,
    );
  const onDelete = table.onDelete;
  const deleteOk =
    onDelete === 'cascade' ||
    onDelete === 'purge' ||
    (isObject(onDelete) && Object.keys(onDelete).length === 1 && isText(onDelete.retain));
  if (!deleteOk) problems.add(`${at}.onDelete`, 'must be "cascade", "purge" or {"retain": reason}');
  const keep = table.keep;
  const keepOk =
    keep === 'forever' ||
    (isObject(keep) &&
      Object.keys(keep).length === 2 &&
      Number.isInteger(keep.days) &&
      keep.days > 0 &&
      isText(keep.job));
  if (!keepOk)
    problems.add(`${at}.keep`, 'must be "forever" or {"days": whole number, "job": name}');
  if (isObject(onDelete) && 'retain' in onDelete && keep === 'forever')
    problems.add(`${at}.keep`, 'a retained table needs a keep window with days and job');
}

function checkServer(problems, server) {
  if (!problems.keys('server', server, SERVER_KEYS)) return;
  if ('tables' in server)
    problems.listOf('server.tables', server.tables, (table, at) => checkTable(problems, table, at));
  for (const key of ['jobs', 'outbound', 'publishes', 'config']) {
    if (key in server) problems.names(`server.${key}`, server[key]);
  }
  if ('caches' in server) {
    problems.listOf('server.caches', server.caches, (cache, at) => {
      if (!problems.keys(at, cache, CACHE_KEYS, CACHE_KEYS)) return;
      if (typeof cache.name !== 'string' || !NAME.test(cache.name))
        problems.add(`${at}.name`, 'must be a cache name');
      problems.listOf(`${at}.invalidatedBy`, cache.invalidatedBy, (entry, inner) => {
        if (!isText(entry)) problems.add(inner, 'must be a route id, job name or event type');
      });
    });
  }
}

export function parseFeature(file, text, platforms) {
  const id = basename(file, '.json');
  const problems = new Problems(file);
  if (!file.endsWith('.json') || !ID_PATTERN.test(id))
    problems.add(
      'file name',
      `${JSON.stringify(basename(file))} must be <id>.json with a lower-case kebab-case id`,
    );
  let value;
  try {
    value = JSON.parse(text);
  } catch (err) {
    problems.add('file', `is not valid JSON: ${err.message}`);
    throw new CatalogProblems(problems.list);
  }
  if (problems.keys('file', value, TOP_KEYS, TOP_REQUIRED)) {
    if (!isText(value.says) || value.says.length > MAX_SAYS)
      problems.add(
        'says',
        `must be one line of at most ${MAX_SAYS} characters in a person's words`,
      );
    else if (value.says === UNWRITTEN)
      problems.add(
        'says',
        'is still the generated placeholder; write what the feature lets a person do',
      );
    const absent = isObject(value.absent) ? value.absent : {};
    if ('absent' in value) {
      if (problems.keys('absent', value.absent, platforms)) {
        for (const [platform, reason] of Object.entries(value.absent))
          problems.reason(`absent.${platform}`, reason);
        if (Object.keys(value.absent).length === platforms.length)
          problems.add('absent', 'a feature cannot be absent on every platform');
      }
    }
    if ('code' in value) checkCode(problems, value.code, absent, platforms);
    if ('actions' in value) checkActions(problems, id, value.actions);
    if ('routes' in value) checkRoutes(problems, value.routes);
    if ('strings' in value) checkStrings(problems, value.strings, platforms);
    if ('server' in value) checkServer(problems, value.server);
    for (const key of ['screens', 'events', 'errors']) {
      if (key in value) problems.names(key, value[key]);
    }
    if ('cases' in value) {
      problems.listOf('cases', value.cases, (item, at) => {
        if (typeof item !== 'string' || !CASE_PATH.test(item) || item.split('/').includes('..'))
          problems.add(
            at,
            `${JSON.stringify(item)} must be a repo-relative file or folder path with no trailing slash`,
          );
      });
    }
  }
  if (problems.list.length > 0) throw new CatalogProblems(problems.list);
  return { id, file, ...value, absent: isObject(value.absent) ? value.absent : {} };
}

export function parseConfig(text, file) {
  const problems = new Problems(file);
  let value;
  try {
    value = JSON.parse(text);
  } catch (err) {
    throw new CatalogProblems([`features: ${file}: is not valid JSON: ${err.message}`]);
  }
  if (
    problems.keys('config', value, CONFIG_KEYS, ['platforms', 'featuresDir', 'kinds', 'sources'])
  ) {
    if (
      !Array.isArray(value.platforms) ||
      value.platforms.length === 0 ||
      !value.platforms.every((p) => typeof p === 'string' && ID_PATTERN.test(p))
    ) {
      problems.add('platforms', 'must list platform names');
    }
    if (typeof value.featuresDir !== 'string')
      problems.add('featuresDir', 'must be a directory path');
    if (
      !Array.isArray(value.kinds) ||
      !value.kinds.every((k) => typeof k === 'string' && ID_PATTERN.test(k))
    )
      problems.add('kinds', 'must list kind adapter names');
    if (!isObject(value.sources)) problems.add('sources', 'must be an object of paths');
  }
  if (problems.list.length > 0) throw new CatalogProblems(problems.list);
  return value;
}

export function loadFeatures(dir, platforms) {
  let entries;
  try {
    entries = readdirSync(dir).sort();
  } catch (err) {
    throw new Unreadable(
      `cannot read the feature directory ${dir}, so nothing was checked: ${err.message}`,
    );
  }
  const features = new Map();
  const problems = [];
  for (const entry of entries) {
    if (entry === 'README.md') continue;
    try {
      const feature = parseFeature(entry, readFileSync(join(dir, entry), 'utf8'), platforms);
      features.set(feature.id, feature);
    } catch (err) {
      if (!(err instanceof CatalogProblems)) throw err;
      problems.push(...err.problems);
    }
  }
  const actionOwners = new Map();
  for (const feature of features.values()) {
    for (const action of feature.actions ?? []) {
      const first = actionOwners.get(action.id);
      if (first !== undefined)
        problems.push(
          `features: ${feature.file}: actions: ${JSON.stringify(action.id)} is already declared in ${first}`,
        );
      else actionOwners.set(action.id, feature.file);
    }
  }
  return { features, problems };
}

export function presentPlatforms(feature, platforms) {
  return platforms.filter((platform) => !(platform in feature.absent));
}
