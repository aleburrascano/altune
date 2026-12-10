import { signInTestUser } from '@testing/signInTestUser';
import { ApiError } from '@shared/failure';
import { createAppTelemetry, type Telemetry } from '@shared/telemetry';
import type { WireSchemas } from '@shared/wire';
import { sendTestTelemetry, testApiClient } from '@testing/test/api';
import { testAppState, testLifecycle } from '@testing/test/services';
import { memoryOutboxStore } from '@testing/fakes/telemetry/memoryOutbox';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';
import { flushPromises } from '@testing/flushPromises';
import { isEventPath } from '@testing/eventRoutes';
import { parseJson, presentOrFail, readGlobal, setGlobal } from '@testing/typedDoubles';

const { __http } = require('@testing/doubles/fetch.js');

const chainUncaughtErrors = jest.fn<void, [(error: unknown) => void]>();
const chainUnhandledRejections = jest.fn<void, [(reason: unknown) => void]>();

const mockEnableRejectionTracking = jest.fn<
  void,
  [{ onUnhandled: (id: number, error: unknown) => void; onHandled: (id: number) => void }]
>();
const devMode = readGlobal('__DEV__');

const START = 1_000_000;
const HTTP_SERVER_ERROR = 500;
const OVERLONG_MESSAGE_LENGTH = 1000;
const MESSAGE_LENGTH_LIMIT = 600;
const BURST_REPORTS = 5;
const REPEATED_REPORTS = 4;
const SUPPRESSED_REPEATS = 3;
const HOT_ERRORS = 50;
const ONE_HOUR_MS = 3_600_000;
let now = START;
let configuredVersion: string | undefined = '1.2.3';
let telemetry: Telemetry;

function reportClientError(error: unknown, source: Parameters<Telemetry['reportClientError']>[1]) {
  telemetry.reportClientError(error, source);
}

function installGlobalErrorReporting(
  chain: Parameters<Telemetry['installGlobalErrorReporting']>[0],
  rejections: Parameters<Telemetry['installGlobalErrorReporting']>[1],
) {
  telemetry.installGlobalErrorReporting(chain, rejections);
}

type DeliveredEvent = Pick<WireSchemas['ClientEventRequest'], 'correlation_id'> & {
  type: string;
  payload: Record<string, unknown>;
};

function delivered(): DeliveredEvent[] {
  const requests: { method: string; path: string; body: string }[] = __http.requests;
  return requests
    .filter((request) => request.method === 'POST' && isEventPath(request.path))
    .map((request): DeliveredEvent => parseJson<DeliveredEvent>(request.body))
    .filter((event) => event.type === 'client_error');
}

function lastPayload(): Record<string, unknown> {
  const last = delivered().at(-1);
  if (last === undefined) throw new Error('no client_error was delivered');
  return last.payload;
}

const DISTINCT_ERRORS = 120;
const TWO_REPORTS = 2;
const THREE_REPORTS = 3;

async function settle(): Promise<void> {
  await flushPromises();
}

async function forgetDelivered(): Promise<void> {
  await settle();
  __http.requests.length = 0;
}

const FAKE_TIMERS: { doNotFake: ('Date' | 'setImmediate' | 'nextTick')[] } = {
  doNotFake: ['Date', 'setImmediate', 'nextTick'],
};

beforeEach(async () => {
  __http.replyAll({ status: 202 });
  await signInTestUser();
  chainUncaughtErrors.mockReset();
  chainUnhandledRejections.mockReset();
  mockEnableRejectionTracking.mockReset();
  setGlobal('HermesInternal', { enablePromiseRejectionTracker: mockEnableRejectionTracking });
  setGlobal('__DEV__', false);
  configuredVersion = '1.2.3';
  now = START;
  telemetry = createAppTelemetry({
    store: memoryOutboxStore(),
    send: sendTestTelemetry,
    session: testLifecycle,
    appState: testAppState,
    clock: { now: () => now },
    appVersion: () => configuredVersion ?? 'dev',
  });
});

afterEach(() => {
  telemetry.dispose();
  Reflect.deleteProperty(globalThis, 'HermesInternal');
  setGlobal('__DEV__', devMode);
});

describe('reportClientError', () => {
  it('carries a trimmed message, stack and the app version', async () => {
    reportClientError(new Error('boom'), 'uncaught');

    await settle();
    expect(delivered()).toEqual([expect.objectContaining({ type: 'client_error' })]);
    const payload = lastPayload();
    expect(payload['source']).toBe('uncaught');
    expect(payload['message']).toBe('boom');
    expect(typeof payload['stack']).toBe('string');
    expect(payload['app_version']).toEqual(expect.any(String));
  });

  it('trims a message past the size cap', async () => {
    reportClientError(new Error('x'.repeat(OVERLONG_MESSAGE_LENGTH)), 'boundary');

    await settle();
    const message = String(lastPayload()['message']);
    expect(message.length).toBeLessThan(MESSAGE_LENGTH_LIMIT);
    expect(message.endsWith('…')).toBe(true);
  });

  it('stringifies a non-Error thrown value, with no stack', async () => {
    reportClientError('a plain string throw', 'unhandled_rejection');

    await settle();
    const payload = lastPayload();
    expect(payload['message']).toBe('a plain string throw');
    expect('stack' in payload).toBe(false);
  });

  it('carries the correlation id of a failed request so the report joins the server log', async () => {
    reportClientError(
      new ApiError(HTTP_SERVER_ERROR, 'server error', undefined, 'abc123'),
      'query',
    );

    await settle();
    expect(delivered().at(-1)?.correlation_id).toBe('abc123');
    expect('correlation_id' in lastPayload()).toBe(false);
  });

  it('leaves correlation_id out when the error has none', async () => {
    reportClientError(new Error('boom'), 'uncaught');

    await settle();
    expect(delivered().at(-1)).not.toHaveProperty('correlation_id');
  });

  it('carries the configured app version', async () => {
    reportClientError(new Error('boom'), 'uncaught');

    await settle();
    expect(lastPayload()['app_version']).toBe('1.2.3');
  });

  it('falls back to "dev" when no app version is configured', async () => {
    configuredVersion = undefined;

    reportClientError(new Error('boom'), 'uncaught');

    await settle();
    expect(lastPayload()['app_version']).toBe('dev');
  });
});

describe('reportClientError dedupe', () => {
  const WINDOW_MS = 60_000;

  it('enqueues one client_error for the same error repeated inside the window', async () => {
    const error = new Error('render loop');
    for (let i = 0; i < BURST_REPORTS; i += 1) reportClientError(error, 'boundary');

    await settle();
    expect(delivered()).toHaveLength(1);
  });

  it('enqueues distinct errors and the same message from another source', async () => {
    reportClientError(new Error('first'), 'boundary');
    reportClientError(new Error('second'), 'boundary');
    reportClientError(new Error('first'), 'uncaught');

    await settle();
    expect(delivered()).toHaveLength(THREE_REPORTS);
  });

  it('reports again after the window, carrying the count of suppressed repeats', async () => {
    const error = new Error('render loop');
    for (let i = 0; i < REPEATED_REPORTS; i += 1) reportClientError(error, 'boundary');
    now += WINDOW_MS;
    reportClientError(error, 'boundary');

    await settle();
    expect(delivered()).toHaveLength(TWO_REPORTS);
    expect(lastPayload()['suppressed_repeats']).toBe(SUPPRESSED_REPEATS);
  });

  it('omits the count when nothing was suppressed', async () => {
    reportClientError(new Error('once'), 'boundary');

    await settle();
    expect('suppressed_repeats' in lastPayload()).toBe(false);
  });

  it('keeps reporting every distinct error past the tracking cap', async () => {
    for (let i = 0; i < DISTINCT_ERRORS; i += 1) {
      reportClientError(new Error(`distinct ${i}`), 'boundary');
      await settle();
    }

    await settle();
    expect(delivered()).toHaveLength(DISTINCT_ERRORS);
  });

  it('reports again when the clock is moved backwards', async () => {
    const error = new Error('render loop');
    reportClientError(error, 'boundary');
    now -= ONE_HOUR_MS;
    reportClientError(error, 'boundary');

    await settle();
    expect(delivered()).toHaveLength(TWO_REPORTS);
  });

  it('delivers the count of a burst that stops inside the window when the window ends', async () => {
    jest.useFakeTimers(FAKE_TIMERS);
    const error = new Error('render loop');
    for (let i = 0; i < REPEATED_REPORTS; i += 1) reportClientError(error, 'boundary');
    await forgetDelivered();

    now += WINDOW_MS;
    jest.advanceTimersByTime(WINDOW_MS);

    await settle();
    expect(delivered()).toHaveLength(1);
    expect(lastPayload()['suppressed_repeats']).toBe(SUPPRESSED_REPEATS);
    jest.useRealTimers();
  });

  it('does not report a burst count twice', async () => {
    jest.useFakeTimers(FAKE_TIMERS);
    const error = new Error('render loop');
    for (let i = 0; i < REPEATED_REPORTS; i += 1) reportClientError(error, 'boundary');
    now += WINDOW_MS;
    reportClientError(error, 'boundary');
    await forgetDelivered();

    jest.advanceTimersByTime(WINDOW_MS);

    await settle();
    expect(delivered()).toHaveLength(0);
    jest.useRealTimers();
  });

  it('keeps the hot repeating error suppressed while distinct errors fill the cap', async () => {
    const hot = new Error('hot');
    reportClientError(hot, 'boundary');
    reportClientError(hot, 'boundary');
    for (let i = 0; i < DISTINCT_ERRORS; i += 1) {
      reportClientError(new Error(`distinct ${i}`), 'boundary');
      await settle();
    }
    await forgetDelivered();

    reportClientError(hot, 'boundary');

    await settle();
    expect(delivered()).toHaveLength(0);
  });

  it('flushes the suppressed count of an expired error when a different error arrives', async () => {
    const stale = new Error('stale');
    reportClientError(stale, 'boundary');
    reportClientError(stale, 'boundary');
    reportClientError(stale, 'boundary');
    await forgetDelivered();

    now += WINDOW_MS;
    reportClientError(new Error('fresh'), 'boundary');

    await settle();
    expect(delivered()).toHaveLength(TWO_REPORTS);
    const [flushed, fresh] = delivered().map((event) => event.payload);
    expect(flushed).toMatchObject({ message: 'stale', suppressed_repeats: 2 });
    expect(fresh?.['message']).toBe('fresh');
    expect(fresh).not.toHaveProperty('suppressed_repeats');
  });

  it('when the table is full of repeating errors, evicts the oldest and flushes its count', async () => {
    for (let i = 0; i < HOT_ERRORS; i += 1) {
      const error = new Error(`hot ${i}`);
      reportClientError(error, 'boundary');
      reportClientError(error, 'boundary');
      await settle();
    }
    await forgetDelivered();

    reportClientError(new Error('newcomer'), 'boundary');

    await settle();
    expect(delivered()).toHaveLength(TWO_REPORTS);
    expect(delivered()[0]?.payload).toMatchObject({
      message: 'hot 0',
      suppressed_repeats: 1,
    });
    await settle();
    expect(lastPayload()['message']).toBe('newcomer');
  });

  it('treats messages that differ only past the size cap as the same error', async () => {
    reportClientError(new Error(`${'x'.repeat(MESSAGE_LENGTH_LIMIT)}a`), 'boundary');
    reportClientError(new Error(`${'x'.repeat(MESSAGE_LENGTH_LIMIT)}b`), 'boundary');

    await settle();
    expect(delivered()).toHaveLength(1);
  });

  it('tells apart errors that differ only in their stack head', async () => {
    const first = new Error('same');
    first.stack = 'Error: same\n    at first (a.js:1:1)';
    const second = new Error('same');
    second.stack = 'Error: same\n    at second (b.js:2:2)';
    reportClientError(first, 'boundary');
    reportClientError(second, 'boundary');

    await settle();
    expect(delivered()).toHaveLength(TWO_REPORTS);
  });
});

describe('installGlobalErrorReporting', () => {
  it('wires the global handler and rejection tracking exactly once', () => {
    installGlobalErrorReporting(chainUncaughtErrors, chainUnhandledRejections);
    installGlobalErrorReporting(chainUncaughtErrors, chainUnhandledRejections);

    expect(chainUncaughtErrors).toHaveBeenCalledTimes(1);
    expect(mockEnableRejectionTracking).toHaveBeenCalledTimes(1);
  });

  it('reports an uncaught error', async () => {
    installGlobalErrorReporting(chainUncaughtErrors, chainUnhandledRejections);
    const onUncaught = chainUncaughtErrors.mock.calls[0]?.[0];

    onUncaught?.(new Error('native crash'));

    await settle();
    expect(lastPayload()['source']).toBe('uncaught');
  });

  it('reports an unhandled rejection', async () => {
    installGlobalErrorReporting(chainUncaughtErrors, chainUnhandledRejections);
    const { onUnhandled } = presentOrFail(mockEnableRejectionTracking.mock.calls[0]?.[0]);

    onUnhandled(1, new Error('dropped promise'));

    await settle();
    expect(lastPayload()['source']).toBe('unhandled_rejection');
  });

  it('reports an unhandled rejection the platform delivers through its own listener', async () => {
    Reflect.deleteProperty(globalThis, 'HermesInternal');
    installGlobalErrorReporting(chainUncaughtErrors, chainUnhandledRejections);
    const onRejection = chainUnhandledRejections.mock.calls[0]?.[0];

    onRejection?.(new Error('web dropped promise'));

    await settle();
    expect(lastPayload()['source']).toBe('unhandled_rejection');
    expect(lastPayload()['message']).toBe('web dropped promise');
  });

  it('reports nothing when a rejection is handled late', async () => {
    installGlobalErrorReporting(chainUncaughtErrors, chainUnhandledRejections);
    const { onHandled } = presentOrFail(mockEnableRejectionTracking.mock.calls[0]?.[0]);

    onHandled(1);

    await settle();
    expect(delivered()).toHaveLength(0);
  });

  it('leaves dev builds on the built-in rejection warnings', () => {
    setGlobal('__DEV__', true);

    installGlobalErrorReporting(chainUncaughtErrors, chainUnhandledRejections);

    expect(mockEnableRejectionTracking).not.toHaveBeenCalled();
    expect(chainUnhandledRejections).not.toHaveBeenCalled();
    expect(chainUncaughtErrors).toHaveBeenCalledTimes(1);
  });

  it('skips rejection tracking when the runtime is not Hermes', () => {
    Reflect.deleteProperty(globalThis, 'HermesInternal');

    expect(() =>
      installGlobalErrorReporting(chainUncaughtErrors, chainUnhandledRejections),
    ).not.toThrow();
    expect(chainUncaughtErrors).toHaveBeenCalledTimes(1);
  });
});

describe('reportClientError with a failed search request', () => {
  it('ships a payload that carries no search text', async () => {
    recordLogs();
    __http.fail('GET /v1/discovery/search');

    const error = await testApiClient
      .apiFetch('/v1/discovery/search?q=secret')
      .catch((e: unknown) => e);
    reportClientError(error, 'unhandled_rejection');

    await settle();
    expect(delivered()).toHaveLength(1);
    expect(JSON.stringify(lastPayload())).not.toContain('secret');
  });
});
