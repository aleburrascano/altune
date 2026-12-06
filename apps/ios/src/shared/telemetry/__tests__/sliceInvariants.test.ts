import * as fs from 'fs';
import * as path from 'path';

import { warn } from '@shared/log';
import { createMemoryFileStore } from '@testing/fakes/files/inMemoryFileStore';
import { createAppTelemetry, createOutboxStore, withEnvelope } from '@shared/telemetry';
import type { DiscoveryEvent } from '@shared/telemetry';
import { sendTestTelemetry } from '@testing/testApi';
import { testAppState, testDevice, testLifecycle } from '@testing/testServices';
import { EVENT_ROUTES } from '@testing/eventRoutes';
const { __http } = require('@testing/doubles/fetch.js');

const EVENTS_ENQUEUED = 2;
const UUID_V4 = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;

const SRC_ROOT = path.resolve(__dirname, '..', '..', '..');
const TELEMETRY_DIR = path.join(SRC_ROOT, 'shared', 'telemetry');
const FEATURES_DIR = path.join(SRC_ROOT, 'features');
const PREDICTABLE_RANDOM = 0.5;
const APP_DIR = path.join(SRC_ROOT, 'app');

const TS_SOURCE_FILE = /\.tsx?$/;
const ENQUEUE_CRITICAL_CALL = /\benqueueCritical\(/g;
const MUTATE_CALL = /\.mutate\(/g;
const TYPE_LITERAL_PROPERTY = /type:\s*'([a-zA-Z_]+)'/g;
const TYPE_UNION_ANNOTATION = /\btype:\s*((?:'[a-zA-Z_]+'\s*\|\s*)*'[a-zA-Z_]+')/g;
const QUOTED_NAME = /'([a-zA-Z_]+)'/g;
const TYPE_WORD = /\btype\b/;
const SHORTHAND_TYPE_PROPERTY = /\{\s*type\s*[,}]/;
const CONSOLE_LOG_CALL = /console\.log\(/;
const SECURE_STORE_IMPORT = /expo-secure-store/;
const ACCESS_TOKEN_READ = /access_token|accessToken/;
const SENSITIVE_KEY = /token|auth|header/i;

function listSourceFiles(dir: string): string[] {
  if (!fs.existsSync(dir)) return [];
  const files: string[] = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    if (entry.name === '__tests__' || entry.name === 'node_modules') continue;
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      files.push(...listSourceFiles(full));
    } else if (TS_SOURCE_FILE.test(entry.name) && !entry.name.endsWith('.d.ts')) {
      files.push(full);
    }
  }
  return files;
}

function extractParenArg(source: string, callParenIndex: number): string {
  let depth = 0;
  for (let i = callParenIndex; i < source.length; i += 1) {
    if (source[i] === '(') depth += 1;
    else if (source[i] === ')') {
      depth -= 1;
      if (depth === 0) return source.slice(callParenIndex + 1, i);
    }
  }
  throw new Error(`unbalanced parens starting at ${callParenIndex}`);
}

interface CallSite {
  file: string;
  types: string[];
}

const CALLS_ENQUEUE_CRITICAL = /\benqueueCritical\(/;
const IMPORTS_USE_RECORD_EVENT =
  /import\s*\{[^}]*\buseRecordEvent\b[^}]*\}\s*from\s+['"]@shared\/telemetry(\/useRecordEvent)?['"]/;

function scanEnqueueCriticalCallSites(files: string[]): CallSite[] {
  const sites: CallSite[] = [];
  for (const file of files) {
    const source = fs.readFileSync(file, 'utf8');
    if (!CALLS_ENQUEUE_CRITICAL.test(source)) continue;
    for (const m of source.matchAll(ENQUEUE_CRITICAL_CALL)) {
      const parenIndex = m.index + m[0].length - 1;
      const arg = extractParenArg(source, parenIndex);
      const types = [...arg.matchAll(TYPE_LITERAL_PROPERTY)].map((x) => x[1]!);
      if (types.length === 0) {
        throw new Error(
          `enqueueCritical call in ${file} has no literal type: field this scanner can read`,
        );
      }
      sites.push({ file, types });
    }
  }
  return sites;
}

function resolveShorthandTypeLiterals(source: string, beforeIndex: number): string[] {
  const before = source.slice(0, beforeIndex);
  const unionMatches = [...before.matchAll(TYPE_UNION_ANNOTATION)];
  const last = unionMatches[unionMatches.length - 1];
  if (!last) return [];
  return [...last[1]!.matchAll(QUOTED_NAME)].map((x) => x[1]!);
}

function scanFireAndForgetCallSites(files: string[]): CallSite[] {
  const sites: CallSite[] = [];
  for (const file of files) {
    const source = fs.readFileSync(file, 'utf8');
    if (!IMPORTS_USE_RECORD_EVENT.test(source)) continue;
    for (const m of source.matchAll(MUTATE_CALL)) {
      const parenIndex = m.index + m[0].length - 1;
      const arg = extractParenArg(source, parenIndex);
      if (!TYPE_WORD.test(arg)) continue;

      const literalTypes = [...arg.matchAll(TYPE_LITERAL_PROPERTY)].map((x) => x[1]!);
      if (literalTypes.length > 0) {
        sites.push({ file, types: literalTypes });
        continue;
      }

      if (SHORTHAND_TYPE_PROPERTY.test(arg)) {
        const shorthandTypes = resolveShorthandTypeLiterals(source, m.index);
        if (shorthandTypes.length === 0) {
          throw new Error(
            `.mutate call in ${file} passes a shorthand 'type' this scanner cannot resolve`,
          );
        }
        sites.push({ file, types: shorthandTypes });
      }
    }
  }
  return sites;
}

const LABEL_CRITICAL_TYPES = new Set(['library_add', 'wrong_album']);
const CRITICAL_QUEUE_TYPES = new Set([...LABEL_CRITICAL_TYPES, 'acquisition_ui']);

describe('two-tier reliability: label-critical event types go through enqueueCritical, never the fire-and-forget hook', () => {
  const featureAndAppFiles = [...listSourceFiles(FEATURES_DIR), ...listSourceFiles(APP_DIR)];

  it('every enqueueCritical call site sends only library_add, wrong_album or acquisition_ui', () => {
    const sites = scanEnqueueCriticalCallSites(featureAndAppFiles);
    expect(sites.length).toBeGreaterThan(0);

    const offenders = sites.flatMap((s) => s.types.filter((t) => !CRITICAL_QUEUE_TYPES.has(t)));
    expect(offenders).toEqual([]);
  });

  it('no call through the useRecordEvent fire-and-forget hook ever sends library_add or wrong_album', () => {
    const sites = scanFireAndForgetCallSites(featureAndAppFiles);
    expect(sites.length).toBeGreaterThan(0);

    const offenders = sites.flatMap((s) => s.types.filter((t) => LABEL_CRITICAL_TYPES.has(t)));
    expect(offenders).toEqual([]);
  });
});

describe('no console.log in this slice', () => {
  it('every console call site in shared/telemetry is console.warn, never console.log', () => {
    const offenders: string[] = [];
    for (const file of listSourceFiles(TELEMETRY_DIR)) {
      const source = fs.readFileSync(file, 'utf8');
      if (CONSOLE_LOG_CALL.test(source)) offenders.push(path.basename(file));
    }
    expect(offenders).toEqual([]);
  });

  it('finds source files under apps/ios/src/shared/telemetry, so a broken walk cannot pass by finding nothing', () => {
    expect(listSourceFiles(TELEMETRY_DIR).length).toBeGreaterThan(0);
  });
});

const AUTH_HTTP_ADAPTER_PATH = /auth\/adapters\/http/;

describe('security: no auth material reaches this slice or the disk it writes to', () => {
  it('no file in shared/telemetry imports expo-secure-store, the auth HTTP adapter, or reads an access token', () => {
    const offenders: string[] = [];
    for (const file of listSourceFiles(TELEMETRY_DIR)) {
      const source = fs.readFileSync(file, 'utf8');
      const importsSecureStore = SECURE_STORE_IMPORT.test(source);
      const importsAuthHttpAdapter = AUTH_HTTP_ADAPTER_PATH.test(source);
      const readsAccessToken = ACCESS_TOKEN_READ.test(source);
      if (importsSecureStore || importsAuthHttpAdapter || readsAccessToken)
        offenders.push(path.basename(file));
    }
    expect(offenders).toEqual([]);
  });

  it('withEnvelope adds exactly event_id and client_occurred_at to the caller event, nothing else', () => {
    const event: DiscoveryEvent = { type: 'library_add', payload: { title: 'x' } };

    const entry = withEnvelope(event, 'id-1', '2026-01-01T00:00:00.000Z');

    expect(Object.keys(entry).sort()).toEqual([
      'client_occurred_at',
      'event_id',
      'payload',
      'type',
    ]);
  });

  it('the persisted entry never carries a key that looks like a token, header, or authorization field', () => {
    const entry = withEnvelope(
      { type: 'wrong_album', payload: { result_signature: 'sig' } },
      'id-1',
      '2026-01-01T00:00:00.000Z',
    );

    expect(Object.keys(entry).some((k) => SENSITIVE_KEY.test(k))).toBe(false);
  });

  it('the outbox event id is a v4 uuid, unpredictable to an observer of Math.random (#1774)', async () => {
    const store = createOutboxStore(createMemoryFileStore(), { warn });
    const telemetry = createAppTelemetry({
      store,
      send: sendTestTelemetry,
      session: testLifecycle,
      appState: testAppState,
      appVersion: testDevice.appVersion,
      clock: { random: () => PREDICTABLE_RANDOM },
    });
    __http.fail(EVENT_ROUTES);

    await telemetry.enqueueCritical({ type: 'library_add' });
    await telemetry.enqueueCritical({ type: 'library_add' });
    const ids = store.load().map((entry) => entry.event_id);

    telemetry.dispose();
    expect(new Set(ids).size).toBe(EVENTS_ENQUEUED);
    for (const id of ids) expect(id).toMatch(UUID_V4);
  });
});
