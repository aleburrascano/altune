import {
  journeyFields,
  journeyRole,
  sentWithoutJourney,
  stepFields,
  suppliesElapsed,
} from './journeys.mjs';

export const WEB_EVENTS_TS = 'apps/web/src/generated/events.generated.ts';

function pascal(name) {
  return name
    .split('_')
    .map((word) => word[0].toUpperCase() + word.slice(1))
    .join('');
}

function quoted(text) {
  return `'${text}'`;
}

function union(names) {
  return names.length === 0 ? 'never' : names.map(quoted).join(' | ');
}

const FIXED_TYPES = [
  'export type Scalar = string | number | boolean | null;',
  'export type Row = Readonly<Record<string, Scalar>>;',
  'export type PayloadValue = Scalar | Row | readonly Scalar[] | readonly Row[];',
  'export type EventPayload = Readonly<Record<string, PayloadValue>>;',
  "export type EventChannel = 'discovery' | 'operational';",
];

const FIXED_EVENT = [
  'export interface ClientEvent<T extends ClientEventType = ClientEventType> {',
  'readonly type: T;',
  'readonly search_id?: string;',
  'readonly correlation_id?: string;',
  'readonly payload?: EventPayload;',
  '}',
  'declare const BUILT: unique symbol;',
  'type Branded<T extends ClientEventType> = ClientEvent<T> & {',
  'readonly [BUILT]: T;',
  '};',
  'export type BuiltEvent<T extends ClientEventType = ClientEventType> = {',
  '[K in T]: Branded<K>;',
  '}[T];',
  'export function enumOf<T extends string>(values: readonly T[], value: string | null | undefined): T | null {',
  'return values.find((candidate) => candidate === value) ?? null;',
  '}',
  'function payloadOf(fields: object): EventPayload | undefined {',
  'const entries = Object.entries(fields).filter(([, value]) => value !== undefined);',
  'return entries.length === 0 ? undefined : Object.fromEntries(entries);',
  '}',
  'function event<T extends ClientEventType>(',
  'type: T,',
  'fields: object,',
  'searchId?: string,',
  'correlationId?: string,',
  '): Branded<T> {',
  'const payload = payloadOf(fields);',
  'return {',
  'type,',
  '...(searchId === undefined ? null : { search_id: searchId }),',
  '...(correlationId === undefined ? null : { correlation_id: correlationId }),',
  '...(payload === undefined ? null : { payload }),',
  '} as Branded<T>;',
  '}',
];

const FIXED_JOURNEY = [
  'export interface JourneyEnv {',
  'readonly nowMs: () => number;',
  'readonly newCorrelationId: () => string;',
  '}',
  'export class Journey<S extends ClientEventType> {',
  'readonly start: S;',
  'readonly correlationId: string;',
  'readonly #env: JourneyEnv;',
  'readonly #startedAtMs: number;',
  '#ended = false;',
  'readonly #steps = new Map<string, number>();',
  'constructor(',
  'start: S,',
  'env: JourneyEnv,',
  'correlationId: string = env.newCorrelationId(),',
  'startedAtMs: number = env.nowMs(),',
  ') {',
  'this.start = start;',
  'this.correlationId = correlationId;',
  'this.#env = env;',
  'this.#startedAtMs = startedAtMs;',
  '}',
  'fork(): Journey<S> {',
  'return new Journey(this.start, this.#env, this.correlationId, this.#startedAtMs);',
  '}',
  'finish(): number | undefined {',
  'if (this.#ended) return undefined;',
  'this.#ended = true;',
  'return Math.max(0, Math.round(this.#env.nowMs() - this.#startedAtMs));',
  '}',
  'timed<R>(step: JourneyStep<S>, run: () => Promise<R>): Promise<R>;',
  'timed<R>(step: JourneyStep<S>, run: () => R): R;',
  'timed(step: JourneyStep<S>, run: () => unknown): unknown {',
  'const startedAtMs = this.#env.nowMs();',
  'const record = (): void => {',
  'this.#steps.set(step, Math.max(0, Math.round(this.#env.nowMs() - startedAtMs)));',
  '};',
  'try {',
  'const outcome = run();',
  'if (outcome instanceof Promise) return outcome.finally(record);',
  'record();',
  'return outcome;',
  '} catch (error) {',
  'record();',
  'throw error;',
  '}',
  '}',
  'stepsOf(limits: Readonly<Record<string, number>>, named: object): Record<string, number> {',
  'const found: Record<string, number> = {};',
  'for (const [step, maximum] of Object.entries(limits)) {',
  'const ms = this.#steps.get(step);',
  'if (ms !== undefined && Reflect.get(named, step) === undefined) found[step] = Math.min(ms, maximum);',
  '}',
  'return found;',
  '}',
  '}',
  'export interface StartedJourney<S extends ClientEventType> {',
  'readonly journey: Journey<S>;',
  'readonly event: BuiltEvent<S>;',
  '}',
];

function idsTs(catalog) {
  const kinds = [...catalog.idKinds];
  const lines = [
    'declare const ID_KIND: unique symbol;',
    'export type Id<K extends IdKind> = string & { readonly [ID_KIND]: K };',
  ];
  lines.push(
    `export type IdKind = ${union(kinds.map(([name]) => name))};`,
    'const ID_MAX_LENGTH: Readonly<Record<IdKind, number>> = {',
  );
  for (const [name, kind] of kinds) lines.push(`${name}: ${kind.maxLength},`);
  lines.push('};', 'const ID_PATTERN = /^[A-Za-z0-9_.:~/()[\\]*-]+$/;', '');
  lines.push('function isValidId(kind: IdKind, value: string): boolean {');
  lines.push(
    "return (value === '' || ID_PATTERN.test(value)) && value.length <= ID_MAX_LENGTH[kind];",
    '}',
    '',
  );
  lines.push('export function idOf<K extends IdKind>(kind: K, value: string): Id<K> {');
  lines.push(
    'if (!isValidId(kind, value)) {',
    `throw new RangeError(\`not a valid \${kind}\`);`,
    '}',
    'return value as Id<K>;',
    '}',
    '',
  );
  lines.push(
    'export function optionalId<K extends IdKind>(kind: K, value: string | null | undefined): Id<K> | null {',
  );
  lines.push(
    'if (value === null || value === undefined || !isValidId(kind, value)) return null;',
    'return value as Id<K>;',
    '}',
    '',
  );
  return lines;
}

function actionsTs(catalog) {
  const ids = catalog.events.flatMap((event) =>
    event.fields.filter((field) => field.from === 'actions').flatMap((field) => field.values),
  );
  return [`export type ActionName = ${union([...new Set(ids)])};`, ''];
}

function fieldType(owner, field) {
  switch (field.type) {
    case 'boolean':
      return 'boolean';
    case 'integer':
    case 'number':
      return 'number';
    case 'enum':
      return field.from === 'actions' ? 'ActionName' : `${owner}${pascal(field.name)}`;
    case 'id':
      return `Id<${quoted(field.id)}>`;
    case 'rows':
      return `readonly ${owner}${pascal(field.name)}Row[]`;
    default:
      return 'string';
  }
}

function enumDeclarations(owner, ownerName, fields) {
  const lines = [];
  for (const field of fields.filter((f) => f.type === 'enum' && f.from !== 'actions')) {
    const constant = `${ownerName}_${field.name}`.toUpperCase();
    lines.push(
      `export const ${constant} = [${field.values.map(quoted).join(', ')}] as const;`,
      `type ${owner}${pascal(field.name)} = (typeof ${constant})[number];`,
    );
  }
  return lines;
}

function objectType(name, owner, fields, keyword = 'type') {
  const lines = [`${keyword} ${name} = Readonly<{`];
  for (const field of fields)
    lines.push(
      `${field.name}${field.required ? '' : '?'}: ${fieldType(owner, field)}${field.required ? '' : ' | null | undefined'};`,
    );
  lines.push('}>;');
  return lines;
}

function fieldTypes(event, fields) {
  const base = pascal(event.name);
  const lines = enumDeclarations(base, event.name, fields);
  for (const field of fields.filter((f) => f.type === 'rows')) {
    const row = `${base}${pascal(field.name)}Row`;
    lines.push(
      ...enumDeclarations(row, `${event.name}_${field.name}_row`, field.fields),
      ...objectType(row, row, field.fields),
    );
  }
  if (fields.length > 0) lines.push(...objectType(`${base}Fields`, base, fields, 'export type'));
  return lines;
}

function webScreensTs(catalog) {
  const screens = catalog.screens.filter((s) => s.platforms.includes('web'));
  const lines = ['const SCREEN_NAMES = ['];
  for (const screen of screens) lines.push(`${quoted(screen.name)},`);
  lines.push('] as const;', 'export type ScreenName = (typeof SCREEN_NAMES)[number];', '');
  lines.push('const SCREEN_ROUTE: Readonly<Record<ScreenName, string>> = {');
  for (const screen of screens) lines.push(`${screen.name}: ${quoted(screen.route)},`);
  lines.push(
    '};',
    '',
    'export function routeOfScreen(screen: ScreenName): string {',
    'return SCREEN_ROUTE[screen];',
    '}',
    '',
  );
  lines.push('export const SCREEN_ROUTE_PATTERNS: readonly string[] = [');
  for (const screen of screens.filter((s) => s.route !== '*'))
    lines.push(`${quoted(screen.route)},`);
  lines.push('];', '', 'export const WEB_SCREEN_ROUTES: readonly string[] = [');
  for (const screen of catalog.screens.filter((s) => s.platforms.includes('web')))
    lines.push(`${quoted(screen.route)},`);
  lines.push(
    '];',
    '',
    'export function screenOfRoute(pattern: string): ScreenName | undefined {',
    'return SCREEN_NAMES.find((screen) => SCREEN_ROUTE[screen] === pattern);',
    '}',
    '',
  );
  return lines;
}

function sessionTs(catalog) {
  const lines = [
    "export type SessionRequirement = 'required' | 'none' | 'either';",
    '',
    'const SESSION: Readonly<Partial<Record<ClientEventType, SessionRequirement>>> = {',
  ];
  for (const event of catalog.events.filter(
    (e) => typeof e.session === 'string' && e.session !== 'required',
  ))
    lines.push(`${event.name}: ${quoted(event.session)},`);
  lines.push(
    '};',
    '',
    'const SESSION_NONE_WHEN: Readonly<Partial<Record<ClientEventType, { readonly field: string; readonly values: readonly string[] }>>> = {',
  );
  for (const event of catalog.events.filter((e) => typeof e.session === 'object')) {
    lines.push(
      `${event.name}: { field: ${quoted(event.session.noneWhen.field)}, values: [${event.session.noneWhen.values.map(quoted).join(', ')}] },`,
    );
  }
  lines.push('};', '', 'export function sessionOf(built: ClientEvent): SessionRequirement {');
  lines.push(
    'const noneWhen = SESSION_NONE_WHEN[built.type];',
    'const value = noneWhen === undefined ? undefined : built.payload?.[noneWhen.field];',
  );
  lines.push(
    "if (noneWhen !== undefined && typeof value === 'string' && noneWhen.values.includes(value)) return 'none';",
  );
  lines.push("return SESSION[built.type] ?? 'required';", '}', '');
  return lines;
}

function builderTs(event, journeys) {
  const name = pascal(event.name);
  const type = quoted(event.name);
  const fields = journeyFields(journeys, event);
  const { ends, starts } = journeyRole(journeys, event);
  const search = event.channel === 'discovery';
  const anyRequired = fields.some((f) => f.required);
  const fieldParam =
    fields.length === 0 ? [] : [`fields: ${name}Fields${anyRequired ? '' : ' = {}'}`];
  const fieldArg = fields.length === 0 ? '{}' : 'fields';
  const searchParam = search ? ['searchId?: string'] : [];
  const searchArg = search ? 'searchId' : 'undefined';
  const lines = [...fieldTypes(event, fields)];
  if (sentWithoutJourney(journeys, event)) {
    lines.push(
      `export function build${name}(${[...fieldParam, ...searchParam].join(', ')}): BuiltEvent<${type}> {`,
      `return event(${type}, ${fieldArg}, ${searchArg});`,
      '}',
    );
  }
  if (ends !== undefined) {
    const startType = `${name}Start`;
    const elapsed = suppliesElapsed(journeys, event);
    const maximum = event.fields.find((f) => f.name === 'elapsed_ms')?.maximum;
    lines.push(`type ${startType} = ${union(ends)};`);
    if (elapsed) lines.push(`const ${event.name.toUpperCase()}_ELAPSED_MAX_MS = ${maximum};`);
    lines.push(...stepLimits(event));
    lines.push(
      `export function end${name}(${[`journey: Journey<${startType}>`, ...fieldParam, ...searchParam].join(', ')}): BuiltEvent<${type}> | undefined {`,
    );
    lines.push(
      'const elapsedMs = journey.finish();',
      'if (elapsedMs === undefined) return undefined;',
    );
    const payload = endPayload(event, fieldArg, elapsed);
    lines.push(`return event(${type}, ${payload}, ${searchArg}, journey.correlationId);`, '}');
  }
  if (starts) {
    lines.push(
      `export function begin${name}(${[`env: JourneyEnv`, ...fieldParam, ...searchParam].join(', ')}): StartedJourney<${type}> {`,
    );
    lines.push(`const journey = new Journey(${type}, env);`);
    lines.push(
      `return { journey, event: event(${type}, ${fieldArg}, ${searchArg}, journey.correlationId) };`,
      '}',
    );
  }
  if (ends !== undefined && starts) {
    const startType = `${name}Start`;
    const elapsed = suppliesElapsed(journeys, event);
    lines.push(
      `export function continue${name}(${[`journey: Journey<${startType}>`, 'env: JourneyEnv', ...fieldParam, ...searchParam].join(', ')}): StartedJourney<${type}> | undefined {`,
    );
    lines.push(
      'const elapsedMs = journey.finish();',
      'if (elapsedMs === undefined) return undefined;',
    );
    const payload = endPayload(event, fieldArg, elapsed);
    lines.push(`const next = new Journey(${type}, env, journey.correlationId);`);
    lines.push(
      `return { journey: next, event: event(${type}, ${payload}, ${searchArg}, next.correlationId) };`,
      '}',
    );
  }
  return lines;
}

function stepsConst(event) {
  return `${event.name.toUpperCase()}_STEP_LIMITS_MS`;
}

function stepLimits(event) {
  const steps = stepFields(event);
  if (steps.length === 0) return [];
  return [
    `const ${stepsConst(event)} = {`,
    ...steps.map((field) => `${field.name}: ${field.maximum},`),
    '} as const;',
  ];
}

function endPayload(event, fieldArg, elapsed) {
  const steps =
    stepFields(event).length > 0 ? `, ...journey.stepsOf(${stepsConst(event)}, ${fieldArg})` : '';
  if (steps === '' && !elapsed) return fieldArg;
  const elapsedPart = elapsed
    ? `, elapsed_ms: Math.min(elapsedMs, ${event.name.toUpperCase()}_ELAPSED_MAX_MS)`
    : '';
  return `{ ...${fieldArg}${steps}${elapsedPart} }`;
}

function journeyStepsTs(journeys) {
  const lines = ['interface JourneySteps {'];
  for (const [start, steps] of [...journeys.stepsByStart].sort(([a], [b]) => a.localeCompare(b)))
    lines.push(`readonly ${start}: ${union(steps)};`);
  lines.push(
    '}',
    'export type JourneyStep<S extends ClientEventType> = S extends keyof JourneySteps ? JourneySteps[S] : never;',
  );
  return lines;
}

export function webEventsTs(catalog, journeys) {
  const lines = [...FIXED_TYPES, '', 'export const EVENT_TYPES = ['];
  for (const event of catalog.events) lines.push(`${quoted(event.name)},`);
  lines.push('] as const;', 'export type ClientEventType = (typeof EVENT_TYPES)[number];', '');
  lines.push('const EVENT_CHANNEL: Readonly<Record<ClientEventType, EventChannel>> = {');
  for (const event of catalog.events) lines.push(`${event.name}: ${quoted(event.channel)},`);
  lines.push(
    '};',
    '',
    'export function channelOf(type: ClientEventType): EventChannel {',
    'return EVENT_CHANNEL[type];',
    '}',
    '',
  );
  lines.push(...webScreensTs(catalog), ...idsTs(catalog), ...actionsTs(catalog));
  lines.push(
    ...FIXED_EVENT,
    ...FIXED_JOURNEY,
    ...journeyStepsTs(journeys),
    '',
    ...sessionTs(catalog),
  );
  for (const event of catalog.events.filter((e) => e.status !== 'legacy'))
    lines.push('', ...builderTs(event, journeys));
  lines.push('');
  return lines.join('\n');
}
