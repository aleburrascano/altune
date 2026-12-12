export const ROLES = [
  'title',
  'body',
  'action',
  'label',
  'hint',
  'placeholder',
  'count',
  'status',
  'confirm',
  'empty',
  'failed',
];
export const PLATFORMS = ['web', 'ios'];
export const ARG_TYPES = ['string', 'int'];

const KEY = /^[a-z][a-zA-Z0-9]*(\.[a-z][a-zA-Z0-9]*){2,4}$/;
const AREA = /^[a-z][a-zA-Z0-9]*$/;
const ARG_NAME = /^[a-z][a-zA-Z0-9]*$/;
const PLACEHOLDER = /\{([^{}]*)\}/g;
const OBJECT_PROPERTIES = ['text', 'one', 'other', 'args', 'platforms', 'why'];
const COUNT_ARG = 'count';
const MIN_SEGMENT = 3;
const MAX_SEGMENT = 40;
const SWIFT_RESERVED = new Set([
  'any',
  'as',
  'associatedtype',
  'break',
  'case',
  'catch',
  'class',
  'continue',
  'default',
  'defer',
  'deinit',
  'do',
  'else',
  'enum',
  'extension',
  'fallthrough',
  'false',
  'fileprivate',
  'for',
  'func',
  'guard',
  'if',
  'import',
  'in',
  'init',
  'inout',
  'int',
  'internal',
  'is',
  'let',
  'nil',
  'operator',
  'private',
  'protocol',
  'public',
  'repeat',
  'rethrows',
  'return',
  'self',
  'static',
  'string',
  'struct',
  'subscript',
  'super',
  'switch',
  'throw',
  'throws',
  'true',
  'try',
  'type',
  'typealias',
  'var',
  'where',
  'while',
]);

function isObject(value) {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function placeholdersOf(text) {
  return [...text.matchAll(PLACEHOLDER)].map((match) => match[1]);
}

function strayBrace(text) {
  return text.replace(PLACEHOLDER, '').match(/[{}]/) !== null;
}

function checkKey(key, area, problems) {
  if (!KEY.test(key)) {
    problems.push(
      `${key}: not <area>.<subject>[.<subject>].<role> in lower camelCase, 3 to 5 segments`,
    );
    return false;
  }
  const segments = key.split('.');
  if (segments[0] !== area) {
    problems.push(`${key}: belongs in en/${segments[0]}.json, not en/${area}.json`);
  }
  const role = segments.at(-1);
  if (!ROLES.includes(role)) {
    problems.push(`${key}: the role "${role}" is not one of ${ROLES.join(' ')}`);
  }
  for (const segment of segments) {
    if (SWIFT_RESERVED.has(segment.toLowerCase())) {
      problems.push(`${key}: "${segment}" is a reserved word in Swift`);
    }
    if (segment.length < MIN_SEGMENT || segment.length > MAX_SEGMENT) {
      problems.push(
        `${key}: "${segment}" is not ${MIN_SEGMENT} to ${MAX_SEGMENT} characters, the length SwiftLint allows a type name`,
      );
    }
  }
  return true;
}

function checkArgs(key, rawArgs, problems) {
  if (rawArgs === undefined) {
    return [];
  }
  if (!isObject(rawArgs)) {
    problems.push(`${key}: args must be an object of name to ${ARG_TYPES.join(' or ')}`);
    return [];
  }
  const args = [];
  for (const [name, type] of Object.entries(rawArgs)) {
    if (!ARG_NAME.test(name) || SWIFT_RESERVED.has(name.toLowerCase())) {
      problems.push(`${key}: "${name}" is not a usable argument name`);
    } else if (!ARG_TYPES.includes(type)) {
      problems.push(
        `${key}: argument ${name} has type ${JSON.stringify(type)}, not ${ARG_TYPES.join(' or ')}`,
      );
    } else {
      args.push({ name, type });
    }
  }
  return args;
}

function checkVariants(key, variants, args, problems) {
  const names = new Set(args.map(({ name }) => name));
  const used = new Set();
  for (const [variant, text] of Object.entries(variants)) {
    if (typeof text !== 'string' || text.length === 0) {
      problems.push(`${key}: ${variant} must be a non-empty string`);
      continue;
    }
    if (text !== text.trim()) {
      problems.push(`${key}: ${variant} starts or ends with a space`);
    }
    for (const placeholder of placeholdersOf(text)) {
      used.add(placeholder);
      if (!names.has(placeholder)) {
        problems.push(`${key}: ${variant} uses {${placeholder}}, which is not in args`);
      }
    }
    if (strayBrace(text)) {
      problems.push(`${key}: ${variant} has a { or } that is not a {name} placeholder`);
    }
  }
  for (const name of names) {
    if (!used.has(name)) {
      problems.push(`${key}: argument ${name} is not used in the text`);
    }
  }
}

function checkPlatforms(key, value, problems) {
  if (value.platforms === undefined) {
    if (value.why !== undefined) {
      problems.push(`${key}: why is only for a key with platforms`);
    }
    return PLATFORMS;
  }
  const list = value.platforms;
  const valid =
    Array.isArray(list) &&
    list.length > 0 &&
    new Set(list).size === list.length &&
    list.every((platform) => PLATFORMS.includes(platform));
  if (!valid) {
    problems.push(`${key}: platforms must list each of ${PLATFORMS.join(' and ')} at most once`);
    return PLATFORMS;
  }
  if (typeof value.why !== 'string' || value.why.trim().length === 0) {
    problems.push(`${key}: platforms needs a why, the reason the other platform has no use for it`);
  }
  return list;
}

function readVariants(key, value, problems) {
  const hasText = value.text !== undefined;
  const hasPlural = value.one !== undefined || value.other !== undefined;
  if (hasText === hasPlural) {
    problems.push(`${key}: give text, or both one and other`);
    return null;
  }
  if (hasText) {
    return { text: value.text };
  }
  if (value.one === undefined || value.other === undefined) {
    problems.push(`${key}: a plural needs both one and other`);
    return null;
  }
  return { one: value.one, other: value.other };
}

function readEntry(key, area, raw, problems) {
  const value = typeof raw === 'string' ? { text: raw } : raw;
  if (!isObject(value)) {
    problems.push(`${key}: the value must be a string or an object`);
    return null;
  }
  for (const property of Object.keys(value)) {
    if (!OBJECT_PROPERTIES.includes(property)) {
      problems.push(`${key}: unknown property "${property}"`);
    }
  }
  const keyValid = checkKey(key, area, problems);
  const variants = readVariants(key, value, problems);
  const args = checkArgs(key, value.args, problems);
  const platforms = checkPlatforms(key, value, problems);
  if (!keyValid || variants === null) {
    return null;
  }
  const plural = variants.one !== undefined;
  if (plural && !args.some(({ name, type }) => name === COUNT_ARG && type === 'int')) {
    problems.push(`${key}: a plural needs an int argument named ${COUNT_ARG}`);
  }
  checkVariants(key, variants, args, problems);
  return { key, area, segments: key.split('.'), plural, variants, args, platforms };
}

function checkPrefixes(entries, problems) {
  const keys = new Set(entries.map(({ key }) => key));
  for (const { key, segments } of entries) {
    for (let length = 1; length < segments.length; length += 1) {
      const prefix = segments.slice(0, length).join('.');
      if (keys.has(prefix)) {
        problems.push(`${key}: ${prefix} is a key too, so it cannot also be a group`);
      }
    }
  }
}

function duplicateKeys(text) {
  const seen = new Set();
  const repeated = new Set();
  for (const match of text.matchAll(/"([a-zA-Z][a-zA-Z0-9]*(?:\.[a-zA-Z0-9]+)+)"\s*:/g)) {
    (seen.has(match[1]) ? repeated : seen).add(match[1]);
  }
  return [...repeated];
}

export function parseSource(files) {
  const problems = [];
  const entries = [];
  for (const { area, text } of files) {
    if (!AREA.test(area)) {
      problems.push(`en/${area}.json: the file name is not an area name in lower camelCase`);
      continue;
    }
    let parsed;
    try {
      parsed = JSON.parse(text);
    } catch (error) {
      problems.push(`en/${area}.json: ${error.message}`);
      continue;
    }
    if (!isObject(parsed)) {
      problems.push(`en/${area}.json: the top level must be an object of key to text`);
      continue;
    }
    for (const key of duplicateKeys(text)) {
      problems.push(`${key}: written twice in en/${area}.json`);
    }
    for (const [key, raw] of Object.entries(parsed)) {
      const entry = readEntry(key, area, raw, problems);
      if (entry !== null) {
        entries.push(entry);
      }
    }
  }
  checkPrefixes(entries, problems);
  if (problems.length > 0) {
    throw new Error(
      `the strings source has ${problems.length} problem(s):\n${problems.join('\n')}`,
    );
  }
  return entries.sort((left, right) => (left.key < right.key ? -1 : left.key > right.key ? 1 : 0));
}

export function forPlatform(entries, platform) {
  return entries.filter((entry) => entry.platforms.includes(platform));
}

export function splitPlaceholders(text) {
  const parts = [];
  let last = 0;
  for (const match of text.matchAll(PLACEHOLDER)) {
    parts.push({ literal: text.slice(last, match.index) });
    parts.push({ arg: match[1] });
    last = match.index + match[0].length;
  }
  parts.push({ literal: text.slice(last) });
  return parts.filter((part) => part.arg !== undefined || part.literal.length > 0);
}

export function groupTree(entries) {
  const root = new Map();
  for (const entry of entries) {
    let level = root;
    for (const segment of entry.segments.slice(0, -1)) {
      if (!level.has(segment)) {
        level.set(segment, new Map());
      }
      level = level.get(segment);
    }
    level.set(entry.segments.at(-1), entry);
  }
  return root;
}
