import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

export const EVENTS_FILE = 'spec/events/catalog.json';

export const PLATFORMS = ['web', 'ios'];
export const EXPO = 'expo';
export const SERVER = 'server';
export const SERVER_TRANSPORT = 'pipeline';
export const TRANSPORTS = ['outbox', 'api'];
export const CHANNELS = ['discovery', 'operational'];
export const STATUSES = ['live', 'planned', 'legacy'];
export const FIELD_TYPES = [
  'boolean',
  'integer',
  'number',
  'enum',
  'id',
  'server_key',
  'diagnostic',
  'rows',
];
export const DIAGNOSTIC_EVENT = 'client_error';
export const SCREEN_EVENT = 'screen_view';
export const ACTION_EVENT = 'action_performed';
export const FEATURES_DIR = 'spec/features';
export const SESSIONS = ['required', 'none', 'either'];
export const ENUM_SOURCES = ['screens', 'actions'];
const ROUTE_PATTERN = /^\/[A-Za-z0-9_.:~/()[\]*-]*$/;
const MAX_SCREEN_ROUTE_LENGTH = 128;
export const IMPLICIT_FIELDS = ['session_id', 'correlation_id'];

const TOP_KEYS = ['idKinds', 'screens', 'events'];
const SCREEN_KEYS = ['name', 'route', 'access', 'platforms', 'senderReason'];
const SCREEN_REQUIRED = ['name', 'route', 'access', 'platforms'];
export const ACCESS = ['signed_in', 'signed_out'];
const EVENT_KEYS = [
  'name',
  'session',
  'channel',
  'status',
  'senders',
  'senderReason',
  'aliases',
  'meaning',
  'fields',
  'example',
];
const EVENT_REQUIRED = [
  'name',
  'channel',
  'status',
  'senders',
  'aliases',
  'meaning',
  'fields',
  'example',
];
const ID_KIND_KEYS = ['maxLength'];
const FIELD_KEYS = [
  'type',
  'required',
  'values',
  'from',
  'minimum',
  'maximum',
  'id',
  'maxLength',
  'maxRows',
  'fields',
];
const NAME_PATTERN = /^[a-z][a-z0-9]*(_[a-z0-9]+)*$/;
const ENUM_VALUE_PATTERN = /^[!-~]{1,64}$/;
const ID_PATTERN = /^[A-Za-z0-9_.:~/()[\]*-]+$/;
const CONTROL_PATTERN = /\p{Cc}/u;
const MAX_SERVER_KEY_LENGTH = 4096;
const MAX_ID_LENGTH = 128;
const MAX_DIAGNOSTIC_LENGTH = 4001;
const MAX_ROWS = 1000;
const MAX_FIELDS = 32;
const MAX_MEANING_LENGTH = 200;

export class CatalogError extends Error {
  constructor(problems) {
    super(problems.join('\n'));
    this.name = 'CatalogError';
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
    this.list.push(`${EVENTS_FILE}: ${where}: ${message}`);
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
}

function readIdKinds(raw, problems) {
  const kinds = new Map();
  if (!isPlainObject(raw)) {
    problems.add('idKinds', 'must be an object');
    return kinds;
  }
  for (const [name, value] of Object.entries(raw)) {
    const where = `idKinds.${name}`;
    if (!NAME_PATTERN.test(name)) problems.add(where, 'the id kind name must be lower snake case');
    if (!problems.keys(where, value, ID_KIND_KEYS, ID_KIND_KEYS)) continue;
    if (
      !Number.isInteger(value.maxLength) ||
      value.maxLength < 1 ||
      value.maxLength > MAX_ID_LENGTH
    ) {
      problems.add(`${where}.maxLength`, `must be an integer from 1 to ${MAX_ID_LENGTH}`);
    }
    kinds.set(name, { name, maxLength: value.maxLength });
  }
  return kinds;
}

function readEnumValues(where, field, problems) {
  if (!Array.isArray(field.values) || field.values.length === 0) {
    problems.add(`${where}.values`, 'an enum field must list its allowed values');
    return [];
  }
  const seen = new Set();
  for (const value of field.values) {
    if (typeof value !== 'string' || !ENUM_VALUE_PATTERN.test(value)) {
      problems.add(
        `${where}.values`,
        `${JSON.stringify(value)} must be 1 to 64 printable characters with no space`,
      );
    } else if (seen.has(value)) {
      problems.add(`${where}.values`, `"${value}" is listed twice`);
    }
    seen.add(value);
  }
  return field.values;
}

function readRange(where, field, problems) {
  const whole = field.type === 'integer';
  for (const key of ['minimum', 'maximum']) {
    const value = field[key];
    const ok =
      typeof value === 'number' && Number.isFinite(value) && (!whole || Number.isInteger(value));
    if (!ok)
      problems.add(
        `${where}.${key}`,
        `a ${field.type} field must declare ${key} as a ${whole ? 'whole ' : ''}number`,
      );
  }
  if (
    typeof field.minimum === 'number' &&
    typeof field.maximum === 'number' &&
    field.minimum > field.maximum
  ) {
    problems.add(where, 'minimum is above maximum');
  }
}

const TYPE_KEYS = {
  boolean: ['type', 'required'],
  integer: ['type', 'required', 'minimum', 'maximum'],
  number: ['type', 'required', 'minimum', 'maximum'],
  enum: ['type', 'required', 'values', 'from'],
  id: ['type', 'required', 'id'],
  server_key: ['type', 'required', 'maxLength'],
  diagnostic: ['type', 'required', 'maxLength'],
  rows: ['type', 'required', 'maxRows', 'fields'],
};

export const REQUEST_CORRELATION_KIND = 'correlation_id';

function isRequestCorrelation(name, raw) {
  return name === 'correlation_id' && raw?.type === 'id' && raw.id === REQUEST_CORRELATION_KIND;
}

const FREE_TEXT_TYPES = ['string', 'text', 'any', 'object', 'array'];

function readField(parent, eventName, name, raw, idKinds, problems, inRow) {
  const where = `${parent}.${name}`;
  if (!NAME_PATTERN.test(name)) problems.add(where, 'the field name must be lower snake case');
  if (!inRow && IMPLICIT_FIELDS.includes(name) && !isRequestCorrelation(name, raw))
    problems.add(where, `${name} is on every event already; do not declare it`);
  if (inRow && (raw?.type === 'rows' || raw?.type === 'diagnostic')) {
    problems.add(`${where}.type`, `a row field cannot be ${raw.type}`);
    return undefined;
  }
  if (!isPlainObject(raw)) {
    problems.add(where, 'must be an object');
    return undefined;
  }
  if (FREE_TEXT_TYPES.includes(raw.type)) {
    problems.add(
      `${where}.type`,
      `"${raw.type}" would carry free text; a field is a boolean, integer, number, enum or id, and only ${DIAGNOSTIC_EVENT} may declare a diagnostic`,
    );
    return undefined;
  }
  if (!FIELD_TYPES.includes(raw.type)) {
    problems.add(`${where}.type`, `must be one of ${FIELD_TYPES.join(', ')}`);
    return undefined;
  }
  problems.keys(where, raw, FIELD_KEYS, ['type']);
  for (const key of Object.keys(raw)) {
    if (FIELD_KEYS.includes(key) && !TYPE_KEYS[raw.type].includes(key))
      problems.add(where, `"${key}" does not apply to a ${raw.type} field`);
  }
  if ('required' in raw && typeof raw.required !== 'boolean')
    problems.add(`${where}.required`, 'must be true or false');
  const field = { name, type: raw.type, required: raw.required === true };
  if (raw.type === 'enum' && 'from' in raw) {
    if (!ENUM_SOURCES.includes(raw.from) || 'values' in raw)
      problems.add(
        `${where}.from`,
        `an enum lists its "values" or takes them from ${ENUM_SOURCES.map((s) => `"${s}"`).join(' or ')}, never both`,
      );
    field.values = [];
    field.from = raw.from;
  } else if (raw.type === 'enum') {
    field.values = readEnumValues(where, raw, problems);
  }
  if (raw.type === 'integer' || raw.type === 'number') {
    readRange(where, raw, problems);
    field.minimum = raw.minimum;
    field.maximum = raw.maximum;
  }
  if (raw.type === 'id') {
    if (!idKinds.has(raw.id))
      problems.add(`${where}.id`, `${JSON.stringify(raw.id)} is not declared in idKinds`);
    field.id = raw.id;
  }
  if (raw.type === 'diagnostic') {
    if (eventName !== DIAGNOSTIC_EVENT)
      problems.add(`${where}.type`, `a diagnostic field is allowed only on ${DIAGNOSTIC_EVENT}`);
    if (
      !Number.isInteger(raw.maxLength) ||
      raw.maxLength < 1 ||
      raw.maxLength > MAX_DIAGNOSTIC_LENGTH
    ) {
      problems.add(`${where}.maxLength`, `must be an integer from 1 to ${MAX_DIAGNOSTIC_LENGTH}`);
    }
    field.maxLength = raw.maxLength;
  }
  if (raw.type === 'server_key') {
    if (
      !Number.isInteger(raw.maxLength) ||
      raw.maxLength < 1 ||
      raw.maxLength > MAX_SERVER_KEY_LENGTH
    ) {
      problems.add(`${where}.maxLength`, `must be an integer from 1 to ${MAX_SERVER_KEY_LENGTH}`);
    }
    field.maxLength = raw.maxLength;
  }
  if (raw.type === 'rows') {
    if (!Number.isInteger(raw.maxRows) || raw.maxRows < 1 || raw.maxRows > MAX_ROWS) {
      problems.add(`${where}.maxRows`, `must be an integer from 1 to ${MAX_ROWS}`);
    }
    field.maxRows = raw.maxRows;
    field.fields = readFieldMap(`${where}.fields`, eventName, raw.fields, idKinds, problems, true);
  }
  return field;
}

function readFieldMap(parent, eventName, raw, idKinds, problems, inRow) {
  const fields = [];
  if (!isPlainObject(raw)) {
    problems.add(parent, 'must be an object');
    return fields;
  }
  if (Object.keys(raw).length > MAX_FIELDS)
    problems.add(parent, `at most ${MAX_FIELDS} fields, the server's payload key limit`);
  for (const [name, value] of Object.entries(raw)) {
    const field = readField(parent, eventName, name, value, idKinds, problems, inRow);
    if (field !== undefined) fields.push(field);
  }
  return fields;
}

function readFields(eventName, raw, idKinds, problems) {
  return readFieldMap(`events.${eventName}.fields`, eventName, raw, idKinds, problems, false);
}

function rowsProblem(field, idKinds, value) {
  if (!Array.isArray(value) || value.length > field.maxRows)
    return `must be a list of at most ${field.maxRows} rows`;
  const byName = new Map(field.fields.map((sub) => [sub.name, sub]));
  for (const [index, row] of value.entries()) {
    if (!isPlainObject(row)) return `row ${index} must be an object`;
    for (const [key, inner] of Object.entries(row)) {
      const sub = byName.get(key);
      if (sub === undefined)
        return `row ${index} holds "${key}", which is not a declared row field`;
      const problem = inner === null ? undefined : valueProblem(sub, idKinds, inner);
      if (problem !== undefined) return `row ${index} ${key} ${problem}`;
    }
  }
  return undefined;
}

export function valueProblem(field, idKinds, value) {
  switch (field.type) {
    case 'boolean':
      return typeof value === 'boolean' ? undefined : 'must be true or false';
    case 'integer':
    case 'number': {
      const kindOk =
        field.type === 'integer'
          ? Number.isInteger(value)
          : typeof value === 'number' && Number.isFinite(value);
      if (!kindOk) return `must be ${field.type === 'integer' ? 'a whole number' : 'a number'}`;
      return value < field.minimum || value > field.maximum
        ? `must be from ${field.minimum} to ${field.maximum}`
        : undefined;
    }
    case 'enum':
      return field.values.includes(value) ? undefined : `must be one of ${field.values.join(', ')}`;
    case 'id': {
      const kind = idKinds.get(field.id);
      if (typeof value !== 'string' || (value !== '' && !ID_PATTERN.test(value)))
        return 'must be an id of letters, digits and _ . : ~ / ( ) [ ] * -';
      return value.length > kind.maxLength
        ? `must be at most ${kind.maxLength} characters`
        : undefined;
    }
    case 'server_key':
      if (typeof value !== 'string' || CONTROL_PATTERN.test(value))
        return 'must be text without control characters';
      return [...value].length > field.maxLength
        ? `must be at most ${field.maxLength} characters`
        : undefined;
    case 'diagnostic':
      return typeof value === 'string' && value.length <= field.maxLength
        ? undefined
        : `must be text of at most ${field.maxLength} characters`;
    case 'rows':
      return rowsProblem(field, idKinds, value);
    default:
      return 'has an unknown type';
  }
}

function readExample(event, idKinds, problems) {
  const where = `events.${event.name}.example`;
  if (!isPlainObject(event.example)) {
    problems.add(where, 'must be an object');
    return;
  }
  const byName = new Map(event.fields.map((field) => [field.name, field]));
  for (const [key, value] of Object.entries(event.example)) {
    const field = byName.get(key);
    if (field === undefined) {
      problems.add(`${where}.${key}`, 'is not a declared field');
      continue;
    }
    const problem =
      value === null && !field.required ? undefined : valueProblem(field, idKinds, value);
    if (problem !== undefined && field.from !== 'actions') problems.add(`${where}.${key}`, problem);
  }
  for (const field of event.fields) {
    if (field.required && !(field.name in event.example))
      problems.add(where, `is missing the required field "${field.name}"`);
  }
}

export function transportOn(event, platform) {
  return event.senders[platform];
}

export function isServerSent(event) {
  return SERVER in event.senders;
}

export function isClientSent(event) {
  return Object.keys(event.senders).some((sender) => sender !== SERVER);
}

function transportFits(sender, transport) {
  return sender === SERVER ? transport === SERVER_TRANSPORT : TRANSPORTS.includes(transport);
}

function readSenders(where, event, raw, problems) {
  const senderPlatforms = [...PLATFORMS, EXPO, SERVER];
  const valid =
    isPlainObject(raw.senders) &&
    Object.entries(raw.senders).every(
      ([sender, transport]) => senderPlatforms.includes(sender) && transportFits(sender, transport),
    );
  if (!valid) {
    problems.add(
      `${where}.senders`,
      `must map a sender (${senderPlatforms.join(', ')}) to its transport (${TRANSPORTS.join(', ')}), except ${SERVER}, which uses only ${SERVER_TRANSPORT}; each sender at most once`,
    );
    return {};
  }
  const senders = raw.senders;
  const count = Object.keys(senders).length;
  const onExpo = EXPO in senders;
  const onServer = SERVER in senders;
  const onWebOrIos = PLATFORMS.some((platform) => platform in senders);
  if (onServer && count > 1)
    problems.add(
      `${where}.senders`,
      'the server sends an event by itself: a client never relays it, so server is the only sender',
    );
  if (onServer && event.status !== 'live')
    problems.add(`${where}.senders`, 'only a live event can have the server as its sender');
  if (onServer && event.channel !== 'operational')
    problems.add(`${where}.senders`, 'the server sends only operational events');
  if (onExpo && event.status === 'live')
    problems.add(
      `${where}.senders`,
      'a live event is sent by web and iOS, not Expo; Expo is listed only on a legacy event or on a planned event Expo already sends',
    );
  if (event.status === 'legacy' && !(count === 1 && onExpo))
    problems.add(
      `${where}.senders`,
      'a legacy event is sent by Expo alone, so its senders are exactly expo',
    );
  if (event.status === 'planned' && onWebOrIos)
    problems.add(
      `${where}.senders`,
      'a planned event is sent by no web or iOS code yet; add the sender and make the event live together',
    );
  if (event.status === 'live' && !onWebOrIos && !onServer)
    problems.add(
      `${where}.senders`,
      'a live event needs at least one web or iOS sender, or the server',
    );
  const needsReason = event.status === 'live' && !onServer && count > 0 && count < PLATFORMS.length;
  if (needsReason && !isText(raw.senderReason))
    problems.add(
      `${where}.senderReason`,
      'a live event sent by one platform must say why in senderReason',
    );
  if (!needsReason && 'senderReason' in raw)
    problems.add(
      `${where}.senderReason`,
      'only a live event sent by one platform has a senderReason',
    );
  return senders;
}

function readSession(where, event, raw, problems) {
  if (!('session' in raw)) return 'required';
  const session = raw.session;
  if (SESSIONS.includes(session)) return session;
  const field =
    isPlainObject(session) && isPlainObject(session.none_when)
      ? event.fields.find((f) => f.name === session.none_when.field)
      : undefined;
  if (
    field?.type === 'enum' &&
    field.from === 'screens' &&
    Object.keys(session).length === 1 &&
    Object.keys(session.none_when).length === 2 &&
    session.none_when.access === 'signed_out'
  ) {
    return { noneWhen: { field: field.name, access: 'signed_out', values: [] } };
  }
  const valid =
    field?.type === 'enum' &&
    field.from === undefined &&
    Object.keys(session).length === 1 &&
    Object.keys(session.none_when).length === 2;
  const values = valid && Array.isArray(session.none_when.values) ? session.none_when.values : [];
  if (!valid || values.length === 0 || !values.every((v) => field.values.includes(v))) {
    problems.add(
      `${where}.session`,
      `must be one of ${SESSIONS.join(', ')} or {"none_when": {"field": <an enum field with listed values>, "values": [<some of its values>]}} or {"none_when": {"field": <the screens enum>, "access": "signed_out"}}`,
    );
    return 'required';
  }
  return { noneWhen: { field: field.name, values } };
}

function readEvent(raw, index, idKinds, problems) {
  const label = isPlainObject(raw) && typeof raw.name === 'string' ? raw.name : `#${index}`;
  const where = `events.${label}`;
  if (!problems.keys(where, raw, EVENT_KEYS, EVENT_REQUIRED)) return undefined;
  if (typeof raw.name !== 'string' || !NAME_PATTERN.test(raw.name))
    problems.add(where, 'name must be lower snake case');
  if (!CHANNELS.includes(raw.channel))
    problems.add(`${where}.channel`, `must be one of ${CHANNELS.join(', ')}`);
  if (!STATUSES.includes(raw.status))
    problems.add(`${where}.status`, `must be one of ${STATUSES.join(', ')}`);
  if (!isText(raw.meaning) || raw.meaning.length > MAX_MEANING_LENGTH)
    problems.add(
      `${where}.meaning`,
      `must be one line of at most ${MAX_MEANING_LENGTH} characters`,
    );
  const aliases =
    Array.isArray(raw.aliases) &&
    raw.aliases.every((a) => typeof a === 'string' && NAME_PATTERN.test(a))
      ? raw.aliases
      : undefined;
  if (aliases === undefined) problems.add(`${where}.aliases`, 'must list lower snake case names');
  const event = {
    name: raw.name,
    channel: raw.channel,
    status: raw.status,
    aliases: aliases ?? [],
    meaning: raw.meaning,
  };
  event.senders = readSenders(where, event, raw, problems);
  if ('senderReason' in raw && isText(raw.senderReason)) event.senderReason = raw.senderReason;
  event.fields = readFields(label, raw.fields, idKinds, problems);
  event.session = readSession(where, event, raw, problems);
  event.example = raw.example;
  return event;
}

function readScreens(raw, problems) {
  if (!Array.isArray(raw) || raw.length === 0) {
    problems.add('screens', 'must be a non-empty list');
    return [];
  }
  const screens = [];
  const names = new Set();
  const routes = new Set();
  raw.forEach((entry, index) => {
    const label = isPlainObject(entry) && typeof entry.name === 'string' ? entry.name : `#${index}`;
    const where = `screens.${label}`;
    if (!problems.keys(where, entry, SCREEN_KEYS, SCREEN_REQUIRED)) return;
    if (typeof entry.name !== 'string' || !NAME_PATTERN.test(entry.name))
      problems.add(where, 'name must be lower snake case');
    if (names.has(entry.name)) problems.add(where, `the name "${entry.name}" is listed twice`);
    names.add(entry.name);
    if (
      typeof entry.route !== 'string' ||
      entry.route.length > MAX_SCREEN_ROUTE_LENGTH ||
      (entry.route !== '*' && !ROUTE_PATTERN.test(entry.route))
    ) {
      problems.add(
        `${where}.route`,
        'must be a route pattern that starts with / (or *), such as /library/albums/:identityKey',
      );
    }
    if (routes.has(entry.route))
      problems.add(`${where}.route`, `the route "${entry.route}" is used by another screen`);
    routes.add(entry.route);
    if (!ACCESS.includes(entry.access))
      problems.add(`${where}.access`, `must be one of ${ACCESS.join(', ')}`);
    const platforms =
      Array.isArray(entry.platforms) &&
      entry.platforms.length > 0 &&
      entry.platforms.every((p) => PLATFORMS.includes(p)) &&
      new Set(entry.platforms).size === entry.platforms.length
        ? entry.platforms
        : undefined;
    if (platforms === undefined)
      problems.add(
        `${where}.platforms`,
        `must list each of ${PLATFORMS.join(', ')} at most once, and at least one`,
      );
    const single = platforms !== undefined && platforms.length < PLATFORMS.length;
    if (single && !isText(entry.senderReason))
      problems.add(
        `${where}.senderReason`,
        'a screen on one platform must say why in senderReason',
      );
    if (!single && 'senderReason' in entry)
      problems.add(`${where}.senderReason`, 'only a screen on one platform has a senderReason');
    const screen = {
      name: entry.name,
      route: entry.route,
      access: entry.access,
      platforms: platforms ?? [],
    };
    if (isText(entry.senderReason)) screen.senderReason = entry.senderReason;
    screens.push(screen);
  });
  return screens;
}

function resolveScreenEnums(events, screens, problems) {
  const names = screens.map((screen) => screen.name);
  const signedOut = screens
    .filter((screen) => screen.access === 'signed_out')
    .map((screen) => screen.name);
  for (const event of events) {
    if (typeof event.session === 'object' && event.session.noneWhen.access === 'signed_out')
      event.session.noneWhen.values = signedOut;
    for (const field of event.fields.filter((f) => f.from === 'screens')) {
      if (event.channel !== 'operational' || event.name !== SCREEN_EVENT)
        problems.add(
          `events.${event.name}.fields.${field.name}`,
          `only ${SCREEN_EVENT} takes its enum from screens`,
        );
      field.values = names;
    }
  }
}

function resolveActionEnums(events, actionIds, problems) {
  for (const event of events) {
    for (const field of event.fields.filter((f) => f.from === 'actions')) {
      if (event.name !== ACTION_EVENT)
        problems.add(
          `events.${event.name}.fields.${field.name}`,
          `only ${ACTION_EVENT} takes its enum from actions`,
        );
      field.values = actionIds;
    }
  }
}

function checkNames(events, problems) {
  const owners = new Map();
  for (const event of events) {
    for (const name of [event.name, ...event.aliases]) {
      if (owners.has(name))
        problems.add(
          `events.${event.name}`,
          `the name "${name}" is already used by ${owners.get(name)}`,
        );
      owners.set(name, event.name);
    }
  }
}

export function parseEventCatalog(text, actionIds = []) {
  let raw;
  try {
    raw = JSON.parse(text);
  } catch (err) {
    throw new CatalogError([`${EVENTS_FILE}: is not valid JSON: ${err.message}`]);
  }
  const problems = new Problems();
  if (!problems.keys('catalog', raw, TOP_KEYS, TOP_KEYS)) throw new CatalogError(problems.list);
  const idKinds = readIdKinds(raw.idKinds, problems);
  if (!Array.isArray(raw.events) || raw.events.length === 0) {
    problems.add('events', 'must be a non-empty list');
    throw new CatalogError(problems.list);
  }
  const screens = readScreens(raw.screens, problems);
  const events = raw.events
    .map((e, i) => readEvent(e, i, idKinds, problems))
    .filter((e) => e !== undefined);
  checkNames(events, problems);
  resolveScreenEnums(events, screens, problems);
  resolveActionEnums(events, actionIds, problems);
  for (const event of events) readExample(event, idKinds, problems);
  if (problems.list.length > 0) throw new CatalogError(problems.list);
  return { idKinds, screens, events };
}

export function readActionsIn(dir, label = FEATURES_DIR) {
  if (!existsSync(dir)) return [];
  const actions = [];
  for (const file of readdirSync(dir)
    .filter((f) => f.endsWith('.json'))
    .sort()) {
    let feature;
    try {
      feature = JSON.parse(readFileSync(join(dir, file), 'utf8'));
    } catch (err) {
      throw new CatalogError([`${label}/${file}: is not valid JSON: ${err.message}`]);
    }
    const listed = feature !== null && typeof feature === 'object' ? feature.actions : undefined;
    if (!Array.isArray(listed)) continue;
    for (const action of listed) {
      if (action === null || typeof action !== 'object')
        throw new CatalogError([`${label}/${file}: an action is not an object`]);
      actions.push({ ...action, file: `${label}/${file}` });
    }
  }
  return actions;
}

export function actionEvents(actions) {
  return new Set([ACTION_EVENT, ...actions.map((action) => action.event)]);
}

export function readActionIds(root) {
  const ids = readActionsIn(join(root, FEATURES_DIR))
    .map((a) => a?.id)
    .filter((id) => typeof id === 'string');
  return [...new Set(ids)].sort();
}

export function readEventCatalog(root) {
  const path = join(root, EVENTS_FILE);
  if (!existsSync(path)) throw new CatalogError([`${EVENTS_FILE}: is missing`]);
  return parseEventCatalog(readFileSync(path, 'utf8'), readActionIds(root));
}
