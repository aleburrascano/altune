import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

export const ERRORS_FILE = 'spec/errors/codes.json';

const TOP_KEYS = ['kinds', 'namespaces', 'legacyPrefixes', 'codes'];
const KIND_KEYS = ['status', 'retryable'];
const NAMESPACE_KEYS = ['owner'];
const CODE_KEYS = ['code', 'surface', 'kind', 'namespace', 'meaning', 'title', 'go', 'returnedBy'];
const MODULE_PATTERN = /^apps\/api\/[a-z0-9]+(\/[a-z0-9]+)?$/;
const SURFACES = ['problem', 'auth'];
const NAME_PATTERN = /^[a-z][a-z0-9_]*$/;
const CODE_PATTERN = /^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)?$/;
const GO_IDENTIFIER_PATTERNS = {
  problem: /^Code[A-Z][A-Za-z0-9]*$/,
  auth: /^Kind[A-Z][A-Za-z0-9]*$/,
};
const GO_IDENTIFIER_PREFIXES = { problem: 'Code', auth: 'Kind' };
const OWNER_PATTERN = /^apps\/[a-z0-9_/-]+$/;
const MIN_ERROR_STATUS = 400;
const MAX_ERROR_STATUS = 599;

export class ErrorCatalogError extends Error {
  constructor(problems) {
    super(problems.join('\n'));
    this.name = 'ErrorCatalogError';
    this.problems = problems;
  }
}

function isPlainObject(value) {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function isText(value) {
  return (
    typeof value === 'string' && value.trim() === value && value !== '' && !value.includes('\n')
  );
}

class Problems {
  constructor() {
    this.list = [];
  }

  add(where, message) {
    this.list.push(`${ERRORS_FILE}: ${where}: ${message}`);
  }

  keys(where, value, allowed, required) {
    if (!isPlainObject(value)) {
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

  throwIfAny() {
    if (this.list.length > 0) throw new ErrorCatalogError(this.list);
  }
}

function readKinds(raw, problems) {
  const kinds = [];
  if (!isPlainObject(raw)) {
    problems.add('kinds', 'must be an object');
    return kinds;
  }
  for (const [name, value] of Object.entries(raw)) {
    const where = `kinds.${name}`;
    if (!NAME_PATTERN.test(name)) problems.add(where, 'the kind name must be lower snake case');
    if (!problems.keys(where, value, KIND_KEYS, KIND_KEYS)) continue;
    if (
      !Number.isInteger(value.status) ||
      value.status < MIN_ERROR_STATUS ||
      value.status > MAX_ERROR_STATUS
    ) {
      problems.add(
        `${where}.status`,
        `must be an integer HTTP error status from ${MIN_ERROR_STATUS} to ${MAX_ERROR_STATUS}`,
      );
    }
    if (typeof value.retryable !== 'boolean')
      problems.add(`${where}.retryable`, 'must be true or false');
    kinds.push({ name, status: value.status, retryable: value.retryable });
  }
  return kinds;
}

function readNamespaces(raw, problems, root) {
  const namespaces = [];
  if (!isPlainObject(raw)) {
    problems.add('namespaces', 'must be an object');
    return namespaces;
  }
  for (const [name, value] of Object.entries(raw)) {
    const where = `namespaces.${name}`;
    if (!NAME_PATTERN.test(name))
      problems.add(where, 'the namespace name must be lower snake case');
    if (!problems.keys(where, value, NAMESPACE_KEYS, NAMESPACE_KEYS)) continue;
    if (typeof value.owner !== 'string' || !OWNER_PATTERN.test(value.owner)) {
      problems.add(`${where}.owner`, 'must be a folder path under apps/');
    } else if (!existsSync(join(root, value.owner))) {
      problems.add(`${where}.owner`, `${value.owner} does not exist`);
    }
    namespaces.push({ name, owner: value.owner });
  }
  return namespaces;
}

function readLegacyPrefixes(raw, namespaces, problems) {
  const legacyPrefixes = [];
  if (!isPlainObject(raw)) {
    problems.add('legacyPrefixes', 'must be an object');
    return legacyPrefixes;
  }
  const known = new Set(namespaces.map((n) => n.name));
  for (const [legacy, current] of Object.entries(raw)) {
    const where = `legacyPrefixes.${legacy}`;
    if (!NAME_PATTERN.test(legacy))
      problems.add(where, 'the legacy prefix must be lower snake case');
    if (known.has(legacy)) problems.add(where, 'a legacy prefix cannot also be a namespace');
    if (typeof current !== 'string' || !known.has(current))
      problems.add(where, `must name a declared namespace, got ${JSON.stringify(current)}`);
    legacyPrefixes.push({ legacy, current });
  }
  const currents = legacyPrefixes.map((p) => p.current);
  for (const current of new Set(currents)) {
    if (currents.filter((c) => c === current).length > 1)
      problems.add('legacyPrefixes', `two legacy prefixes rename to ${current}`);
  }
  return legacyPrefixes;
}

function namespaceOf(entry, where, known, problems) {
  const dot = entry.code.indexOf('.');
  if (dot === -1) {
    if (entry.namespace === undefined)
      problems.add(where, 'a code without a dot needs a namespace');
    else if (!known.has(entry.namespace))
      problems.add(
        `${where}.namespace`,
        `${JSON.stringify(entry.namespace)} is not a declared namespace`,
      );
    return entry.namespace;
  }
  if (entry.namespace !== undefined)
    problems.add(
      `${where}.namespace`,
      'a code with a dot takes its namespace from its prefix, so this field must be absent',
    );
  const prefix = entry.code.slice(0, dot);
  if (!known.has(prefix))
    problems.add(`${where}.code`, `prefix ${JSON.stringify(prefix)} is not a declared namespace`);
  return prefix;
}

function checkSurfaceFields(entry, where, problems) {
  const pattern = GO_IDENTIFIER_PATTERNS[entry.surface];
  if (pattern === undefined) return;
  if (typeof entry.go !== 'string' || !pattern.test(entry.go)) {
    problems.add(
      `${where}.go`,
      `the ${entry.surface} surface needs the Go identifier of each code, starting with ${GO_IDENTIFIER_PREFIXES[entry.surface]} and followed by a capitalised name`,
    );
  }
  if (entry.surface === 'problem') {
    if (!isText(entry.title))
      problems.add(
        `${where}.title`,
        'a problem code needs a one-line title, the RFC 9457 title the server sends',
      );
    return;
  }
  if (entry.title !== undefined)
    problems.add(
      `${where}.title`,
      'an auth code has no title: the auth surface sends error_code and msg',
    );
}

function checkReturnedBy(entry, where, problems) {
  const list = entry.returnedBy;
  if (!Array.isArray(list) || list.length === 0) {
    problems.add(
      `${where}.returnedBy`,
      'must list the modules that return the code, each a folder such as apps/api/library',
    );
    return;
  }
  const seen = new Set();
  for (const folder of list) {
    if (typeof folder !== 'string' || !MODULE_PATTERN.test(folder))
      problems.add(
        `${where}.returnedBy`,
        `${JSON.stringify(folder)} is not a module folder such as apps/api/library or apps/api/platform/auth`,
      );
    else if (seen.has(folder)) problems.add(`${where}.returnedBy`, `${folder} is listed twice`);
    seen.add(folder);
  }
}

function readCodes(raw, kinds, namespaces, legacyPrefixes, problems) {
  const codes = [];
  if (!Array.isArray(raw)) {
    problems.add('codes', 'must be an array');
    return codes;
  }
  const kindNames = new Set(kinds.map((k) => k.name));
  const known = new Set(namespaces.map((n) => n.name));
  const spellings = new Map();
  const identifiers = new Set();
  raw.forEach((entry, index) => {
    const where = `codes[${index}]${isPlainObject(entry) && typeof entry.code === 'string' ? ` (${entry.code})` : ''}`;
    if (
      !problems.keys(where, entry, CODE_KEYS, ['code', 'surface', 'kind', 'meaning', 'returnedBy'])
    )
      return;
    if (typeof entry.code !== 'string' || !CODE_PATTERN.test(entry.code)) {
      problems.add(`${where}.code`, 'must be lower snake case, with at most one dot');
      return;
    }
    if (!SURFACES.includes(entry.surface))
      problems.add(`${where}.surface`, `must be one of ${SURFACES.join(', ')}`);
    if (typeof entry.kind !== 'string' || !kindNames.has(entry.kind))
      problems.add(`${where}.kind`, `${JSON.stringify(entry.kind)} is not a declared kind`);
    if (!isText(entry.meaning))
      problems.add(`${where}.meaning`, 'must be one trimmed line of text');
    checkSurfaceFields(entry, where, problems);
    checkReturnedBy(entry, where, problems);
    const namespace = namespaceOf(entry, where, known, problems);
    const legacy = legacyPrefixes.find(
      (p) => p.current === namespace && entry.code.startsWith(`${p.current}.`),
    );
    const legacyCode =
      legacy === undefined
        ? undefined
        : `${legacy.legacy}.${entry.code.slice(legacy.current.length + 1)}`;
    for (const spelling of [entry.code, legacyCode].filter((s) => s !== undefined)) {
      if (spellings.has(spelling))
        problems.add(
          where,
          `the spelling ${spelling} is already used by ${spellings.get(spelling)}`,
        );
      spellings.set(spelling, entry.code);
    }
    if (entry.go !== undefined) {
      if (identifiers.has(entry.go)) problems.add(`${where}.go`, `${entry.go} is already used`);
      identifiers.add(entry.go);
    }
    codes.push({
      code: entry.code,
      surface: entry.surface,
      kind: entry.kind,
      namespace,
      meaning: entry.meaning,
      title: entry.title,
      go: entry.go,
      returnedBy: entry.returnedBy,
      legacy: legacyCode,
    });
  });
  return codes;
}

function checkEveryDeclarationIsUsed(kinds, namespaces, legacyPrefixes, codes, problems) {
  for (const kind of kinds) {
    if (!codes.some((c) => c.kind === kind.name))
      problems.add(`kinds.${kind.name}`, 'no code has this kind');
  }
  for (const namespace of namespaces) {
    if (!codes.some((c) => c.namespace === namespace.name))
      problems.add(`namespaces.${namespace.name}`, 'no code is in this namespace');
  }
  for (const prefix of legacyPrefixes) {
    if (!codes.some((c) => c.legacy?.startsWith(`${prefix.legacy}.`)))
      problems.add(`legacyPrefixes.${prefix.legacy}`, 'no code is spelled with this prefix');
  }
}

export function readErrorCatalog(root) {
  const path = join(root, ERRORS_FILE);
  let raw;
  try {
    raw = JSON.parse(readFileSync(path, 'utf8'));
  } catch (err) {
    throw new ErrorCatalogError([`${ERRORS_FILE}: cannot read it as JSON: ${err.message}`]);
  }
  const problems = new Problems();
  if (!problems.keys('the file', raw, TOP_KEYS, TOP_KEYS)) problems.throwIfAny();
  const kinds = readKinds(raw.kinds, problems);
  const namespaces = readNamespaces(raw.namespaces, problems, root);
  const legacyPrefixes = readLegacyPrefixes(raw.legacyPrefixes, namespaces, problems);
  const codes = readCodes(raw.codes, kinds, namespaces, legacyPrefixes, problems);
  checkEveryDeclarationIsUsed(kinds, namespaces, legacyPrefixes, codes, problems);
  problems.throwIfAny();
  return { kinds, namespaces, legacyPrefixes, codes };
}
