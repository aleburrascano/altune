import type { ServerEvent } from '@shared/events';
import { instanceOrFail } from '@testing/typedDoubles';
import { SSEClient, type StreamIO, type StreamRequest } from '@shared/events/shell/sseClient';
import {
  clearSessionExpired,
  getSessionExpired,
  renewSessionCredentials,
  testExpiry,
  testTelemetry,
} from '@testing/test/services';

import { signInTestUser } from '@testing/signInTestUser';
import { testApiClient } from '@testing/test/api';
import { EVENT_ROUTES, isEventPath } from '@testing/eventRoutes';

const { __http } = require('@testing/doubles/fetch.js');

const HEARTBEAT_WATCHDOG_MS = 60_000;
const PAST_FIRST_BACKOFF_MS = 2_000;
const BOTH_REQUESTS = 2;
const TOKEN_RETRY_MS = 30_000;
const FIRST_BACKOFF_MS = 1_000;
const TWELVE_SECONDS_MS = 12_000;
const FIVE_MINUTES_MS = 300_000;
const MULTIPLE_CHOICES = 300;
const TOO_MANY_REQUESTS = 429;
const PAST_SECOND_BACKOFF_MS = 10_000;
const PAST_WATCHDOG_MS = 120_000;
const MAX_RESPONSE_BYTES = 524_288;
const CORRELATION_ID_PATTERN = /^[A-Za-z0-9_-]{1,64}$/;
const MIDDLE_JITTER = 0.5;
const NEAR_FULL_JITTER = 0.99;
const BACKOFF_CAP_MS = 30_000;
const SECOND_BACKOFF_MS = 2_000;
const THIRD_BACKOFF_MS = 4_000;
const FOURTH_BACKOFF_MS = 8_000;
const FIFTH_BACKOFF_MS = 16_000;
const POLL_STEP_MS = 100;
const GIVE_UP_AFTER_MS = 600_000;
const RETRY_AFTER_DATE_MS = 7_000;
const RETRY_AFTER_SECONDS_MS = 12_000;
const SHORT_OF_BACKOFF_MS = 10;
const NEARLY_FIRST_BACKOFF_MS = FIRST_BACKOFF_MS - SHORT_OF_BACKOFF_MS;
const THREE_REQUESTS = 3;
const FOUR_REQUESTS = 4;
const SIX_REQUESTS = 6;
const SEVEN_REQUESTS = 7;
const TWO_EVENTS = 2;
const THREE_EVENTS = 3;
const SECOND_REQUEST_INDEX = 2;
const SIXTH_REQUEST_INDEX = 5;
const CAP_REACHING_ATTEMPTS = 5;
const DELAY_SERIES_ATTEMPTS = 7;
const STATUS_OK = 200;
const STATUS_UNAUTHORIZED = 401;
const STATUS_FORBIDDEN = 403;
const STATUS_INTERNAL_ERROR = 500;
const STATUS_BAD_GATEWAY = 502;
const STATUS_UNAVAILABLE = 503;

interface SentRequest {
  path: string;
}

let jitter = MIDDLE_JITTER;
let warnings: [string, unknown][] = [];

function streamIO(openRequest: () => StreamRequest): StreamIO {
  return {
    openRequest,
    random: () => jitter,
    newCorrelationId: testApiClient.newCorrelationId,
    expiry: testExpiry,
    warn: (message, error) => warnings.push([message, error]),
    recordEvent: (event) => testTelemetry.recordEvent(event),
  };
}

beforeEach(() => {
  jitter = MIDDLE_JITTER;
  warnings = [];
});

function reconnectEventsSent(): number {
  return __http.requests.filter((r: SentRequest) => isEventPath(r.path)).length;
}

type Handler = () => void;

class FakeXHR {
  static instances: FakeXHR[] = [];

  responseText = '';
  status = 0;
  method = '';
  url = '';
  requestHeaders: Record<string, string> = {};
  aborted = false;
  sent = false;

  onprogress: Handler | null = null;
  onerror: Handler | null = null;
  onloadend: Handler | null = null;

  constructor() {
    FakeXHR.instances.push(this);
  }

  open(method: string, url: string): void {
    this.method = method;
    this.url = url;
  }

  setRequestHeader(name: string, value: string): void {
    this.requestHeaders[name] = value;
  }

  getResponseHeader(): string | null {
    return null;
  }

  send(): void {
    this.sent = true;
  }

  abort(): void {
    this.aborted = true;
  }

  emit(chunk: string): void {
    this.responseText += chunk;
    this.onprogress?.();
  }

  triggerError(): void {
    this.onerror?.();
  }

  triggerLoadEnd(): void {
    this.onloadend?.();
  }
}

function xhrAt(index: number): FakeXHR {
  const xhr = FakeXHR.instances[index];
  if (!xhr) throw new Error(`no FakeXHR instance at index ${index}`);
  return xhr;
}

interface BlockOptions {
  readonly id?: string;
  readonly type?: string;
  readonly data: unknown;
}

function block({ id = '', type = '', data }: BlockOptions): string {
  const lines: string[] = [];
  if (id) lines.push(`id: ${id}`);
  if (type) lines.push(`event: ${type}`);
  lines.push(`data: ${JSON.stringify(data)}`);
  return `${lines.join('\n')}\n\n`;
}

async function flush(): Promise<void> {
  await Promise.resolve();
  await Promise.resolve();
}

function makeClient(getToken = jest.fn<Promise<string | null>, []>().mockResolvedValue('token-1')) {
  const onEvent = jest.fn<void, [ServerEvent]>();
  const onError = jest.fn<void, [unknown]>();
  const client = new SSEClient(
    'https://api.example.com/v1/events',
    getToken,
    onEvent,
    onError,
    streamIO(() => new FakeXHR()),
  );
  return { client, onEvent, onError, getToken };
}

describe('SSEClient', () => {
  beforeEach(() => {
    FakeXHR.instances = [];
    jest.useFakeTimers();
  });

  afterEach(() => {
    jest.useRealTimers();
    jest.restoreAllMocks();
  });

  describe('request contract', () => {
    it('opens a GET and sends the bearer token and SSE Accept header', async () => {
      const { client } = makeClient();
      await client.connect();

      const xhr = xhrAt(0);
      expect(xhr.method).toBe('GET');
      expect(xhr.url).toBe('https://api.example.com/v1/events');
      expect(xhr.requestHeaders.Authorization).toBe('Bearer token-1');
      expect(xhr.requestHeaders.Accept).toBe('text/event-stream');
      expect(xhr.sent).toBe(true);
    });

    it('sends a server-acceptable X-Correlation-ID, fresh for each connection', async () => {
      const { client } = makeClient();
      await client.connect();
      xhrAt(0).triggerError();
      await jest.advanceTimersByTimeAsync(BACKOFF_CAP_MS);

      const first = xhrAt(0).requestHeaders['X-Correlation-ID'];
      const second = xhrAt(1).requestHeaders['X-Correlation-ID'];
      expect(first).toMatch(CORRELATION_ID_PATTERN);
      expect(second).toMatch(CORRELATION_ID_PATTERN);
      expect(second).not.toBe(first);
    });

    it('carries the connection correlation id on a connection error', async () => {
      const { client, onError } = makeClient();
      await client.connect();

      xhrAt(0).triggerError();

      const sent = xhrAt(0).requestHeaders['X-Correlation-ID'];
      expect(sent).toMatch(CORRELATION_ID_PATTERN);
      expect(onError).toHaveBeenCalledWith(
        expect.objectContaining({
          name: 'SSEConnectionError',
          correlationId: sent,
          message: `SSE connection error (corr_id=${sent})`,
        }),
      );
    });
  });

  describe('framing', () => {
    it('dispatches a well-formed event with id, type and data', async () => {
      const { client, onEvent } = makeClient();
      await client.connect();

      xhrAt(0).emit(block({ id: '1', type: 'track_added_to_library', data: { a: 1 } }));

      expect(onEvent).toHaveBeenCalledTimes(1);
      expect(onEvent).toHaveBeenCalledWith({
        id: '1',
        type: 'track_added_to_library',
        data: { a: 1 },
      });
    });

    it('defaults the event type to message when no event line is present', async () => {
      const { client, onEvent } = makeClient();
      await client.connect();

      xhrAt(0).emit(`id: 1\ndata: {"a":1}\n\n`);

      expect(onEvent).toHaveBeenCalledWith({ id: '1', type: 'message', data: { a: 1 } });
    });

    it('defaults id to empty string when no id line is present', async () => {
      const { client, onEvent } = makeClient();
      await client.connect();

      xhrAt(0).emit(`event: resync\ndata: {}\n\n`);

      expect(onEvent).toHaveBeenCalledWith({ id: '', type: 'resync', data: {} });
    });

    it('dispatches multiple events found in a single chunk, in order', async () => {
      const { client, onEvent } = makeClient();
      await client.connect();

      xhrAt(0).emit(block({ id: '1', data: { seq: 1 } }) + block({ id: '2', data: { seq: 2 } }));

      expect(onEvent).toHaveBeenCalledTimes(TWO_EVENTS);
      expect(onEvent.mock.calls[0]?.[0]?.data).toEqual({ seq: 1 });
      expect(onEvent.mock.calls[1]?.[0]?.data).toEqual({ seq: 2 });
    });

    it('reassembles a block split across a chunk boundary mid-data-line', async () => {
      const { client, onEvent } = makeClient();
      await client.connect();
      const xhr = xhrAt(0);

      xhr.emit('id: 1\ndata: {"a":1');
      expect(onEvent).not.toHaveBeenCalled();

      xhr.emit('}\n\n');
      expect(onEvent).toHaveBeenCalledTimes(1);
      expect(onEvent).toHaveBeenCalledWith({ id: '1', type: 'message', data: { a: 1 } });
    });

    it('reassembles a block delivered byte-by-byte', async () => {
      const { client, onEvent } = makeClient();
      await client.connect();
      const xhr = xhrAt(0);
      const full = block({ id: '9', type: 'resync', data: { deep: { nested: true } } });

      for (const char of full) {
        xhr.emit(char);
      }

      expect(onEvent).toHaveBeenCalledTimes(1);
      expect(onEvent).toHaveBeenCalledWith({
        id: '9',
        type: 'resync',
        data: { deep: { nested: true } },
      });
    });
  });

  describe('adversarial frames', () => {
    it('drops a block with no data line, without dispatching or throwing', async () => {
      const { client, onEvent } = makeClient();
      await client.connect();

      expect(() => xhrAt(0).emit('id: 1\nevent: ping\n\n')).not.toThrow();
      expect(onEvent).not.toHaveBeenCalled();
    });

    it('dispatches an event of an unrecognized type unchanged', async () => {
      const { client, onEvent } = makeClient();
      await client.connect();

      xhrAt(0).emit(block({ id: '1', type: 'a_type_nobody_declared', data: { x: 1 } }));

      expect(onEvent).toHaveBeenCalledWith({
        id: '1',
        type: 'a_type_nobody_declared',
        data: { x: 1 },
      });
    });

    it('drops a block whose data is not valid JSON but still dispatches a valid block in the same chunk', async () => {
      const { client, onEvent } = makeClient();
      await client.connect();

      xhrAt(0).emit('id: 1\ndata: not-json\n\nid: 2\ndata: {"ok":true}\n\n');

      expect(onEvent).toHaveBeenCalledTimes(1);
      expect(onEvent).toHaveBeenCalledWith({ id: '2', type: 'message', data: { ok: true } });
    });

    it('reports a block whose data is not valid JSON through onError, naming the event but not its payload', async () => {
      const { client, onEvent, onError } = makeClient();
      await client.connect();

      xhrAt(0).emit('id: 7\nevent: track_added_to_library\ndata: {"token":"secret-abc"\n\n');

      expect(onEvent).not.toHaveBeenCalled();
      expect(onError).toHaveBeenCalledTimes(1);
      const error = onError.mock.calls[0]?.[0];
      expect(error).toMatchObject({
        name: 'MalformedSSEEventError',
        eventId: '7',
        eventType: 'track_added_to_library',
        payloadLength: 21,
      });
      expect(instanceOrFail(error, Error).message).not.toContain('secret-abc');
      expect(instanceOrFail(error, Error).cause).toBeUndefined();
    });

    it('dispatches the rest of a chunk after one handler throws', async () => {
      const { client, onEvent } = makeClient();
      await client.connect();
      onEvent.mockImplementationOnce(() => {
        throw new Error('handler bug');
      });

      xhrAt(0).emit(
        block({ id: '1', type: 'resync', data: { seq: 1 } }) +
          block({ id: '2', data: { seq: 2 } }) +
          block({ id: '3', data: { seq: 3 } }),
      );

      expect(onEvent).toHaveBeenCalledTimes(THREE_EVENTS);
      expect(onEvent.mock.calls[1]?.[0]?.data).toEqual({ seq: 2 });
      expect(onEvent.mock.calls[2]?.[0]?.data).toEqual({ seq: 3 });
    });

    it('reports a throwing handler through onError, naming the event it was applying', async () => {
      const { client, onEvent, onError } = makeClient();
      await client.connect();
      const thrown = new Error('handler bug');
      onEvent.mockImplementationOnce(() => {
        throw thrown;
      });

      xhrAt(0).emit(block({ id: '7', type: 'resync', data: { seq: 1 } }));

      expect(onError).toHaveBeenCalledTimes(1);
      const error = onError.mock.calls[0]?.[0];
      expect(error).toMatchObject({
        name: 'ServerEventHandlerError',
        eventId: '7',
        eventType: 'resync',
      });
      expect(instanceOrFail(error, Error).cause).toBe(thrown);
      expect(instanceOrFail(error, Error).message).toBe(
        'SSE event handler threw (type=resync, id=7)',
      );
    });

    it('names an id-less event <none> when its handler throws', async () => {
      const { client, onEvent, onError } = makeClient();
      await client.connect();
      onEvent.mockImplementationOnce(() => {
        throw new Error('handler bug');
      });

      xhrAt(0).emit(block({ type: 'resync', data: { seq: 1 } }));

      expect(onError.mock.calls[0]?.[0]).toMatchObject({
        eventId: '',
        message: 'SSE event handler threw (type=resync, id=<none>)',
      });
    });

    it('does not report a well-formed block through onError', async () => {
      const { client, onError } = makeClient();
      await client.connect();

      xhrAt(0).emit(block({ id: '1', data: { a: 1 } }));

      expect(onError).not.toHaveBeenCalled();
    });

    it('ignores blank blocks (heartbeat padding) between real events', async () => {
      const { client, onEvent } = makeClient();
      await client.connect();

      xhrAt(0).emit(`\n\n${block({ id: '1', data: { a: 1 } })}`);

      expect(onEvent).toHaveBeenCalledTimes(1);
    });

    it('ignores unrecognized field lines such as SSE comments or retry:', async () => {
      const { client, onEvent } = makeClient();
      await client.connect();

      xhrAt(0).emit(': keepalive\nretry: 5000\nid: 1\ndata: {"a":1}\n\n');

      expect(onEvent).toHaveBeenCalledWith({ id: '1', type: 'message', data: { a: 1 } });
    });

    it('joins multiple data: lines with a newline, per the SSE spec', async () => {
      const { client, onEvent } = makeClient();
      await client.connect();

      xhrAt(0).emit('id: 1\ndata: {"split":\ndata: 2}\n\n');

      expect(onEvent).toHaveBeenCalledTimes(1);
      expect(onEvent).toHaveBeenCalledWith({ id: '1', type: 'message', data: { split: 2 } });
    });

    it('flushes a block terminated by CRLF CRLF', async () => {
      const { client, onEvent } = makeClient();
      await client.connect();

      xhrAt(0).emit('id: 1\r\nevent: message\r\ndata: {"a":1}\r\n\r\n');

      expect(onEvent).toHaveBeenCalledWith({ id: '1', type: 'message', data: { a: 1 } });
    });

    it('accepts a data line that omits the optional space after the colon', async () => {
      const { client, onEvent } = makeClient();
      await client.connect();

      xhrAt(0).emit('id: 1\nevent: message\ndata:{"a":1}\n\n');

      expect(onEvent).toHaveBeenCalledWith({ id: '1', type: 'message', data: { a: 1 } });
    });

    it('does not treat a comment line as a field', async () => {
      const { client, onEvent } = makeClient();
      await client.connect();

      xhrAt(0).emit(': keep-alive\nid: 1\ndata: {"a":1}\n\n');

      expect(onEvent).toHaveBeenCalledWith({ id: '1', type: 'message', data: { a: 1 } });
    });
  });

  describe('failure injection', () => {
    it('invokes onError and schedules a reconnect when the transport reports an error', async () => {
      const { client, onError } = makeClient();
      await client.connect();

      xhrAt(0).triggerError();

      expect(onError).toHaveBeenCalledTimes(1);
      expect(onError.mock.calls[0]?.[0]).toBeInstanceOf(Error);

      await jest.advanceTimersByTimeAsync(BACKOFF_CAP_MS);
      expect(FakeXHR.instances.length).toBe(BOTH_REQUESTS);
    });

    it('schedules a reconnect when the stream ends without an error firing', async () => {
      const { client } = makeClient();
      await client.connect();

      xhrAt(0).triggerLoadEnd();

      await jest.advanceTimersByTimeAsync(BACKOFF_CAP_MS);
      expect(FakeXHR.instances.length).toBe(BOTH_REQUESTS);
    });

    it('does not double-schedule a reconnect when error and loadend both fire for one failure', async () => {
      jitter = 0;
      const { client } = makeClient();
      await client.connect();

      const first = xhrAt(0);
      first.triggerError();
      first.triggerLoadEnd();

      await jest.advanceTimersByTimeAsync(FIRST_BACKOFF_MS - 1);
      expect(FakeXHR.instances.length).toBe(1);
      await jest.advanceTimersByTimeAsync(1);
      expect(FakeXHR.instances.length).toBe(BOTH_REQUESTS);

      const second = xhrAt(1);
      second.triggerError();
      await jest.advanceTimersByTimeAsync(SECOND_BACKOFF_MS - 1);
      expect(FakeXHR.instances.length).toBe(BOTH_REQUESTS);
      await jest.advanceTimersByTimeAsync(1);
      expect(FakeXHR.instances.length).toBe(THREE_REQUESTS);
    });

    it('reconnects after a backoff delay, not immediately, when the buffered response exceeds MAX_RESPONSE_BYTES without lastEventId progress', async () => {
      jitter = 0;
      const { client } = makeClient();
      await client.connect();

      xhrAt(0).emit('x'.repeat(MAX_RESPONSE_BYTES));
      await flush();
      expect(FakeXHR.instances.length).toBe(1);

      await jest.advanceTimersByTimeAsync(FIRST_BACKOFF_MS - 1);
      expect(FakeXHR.instances.length).toBe(1);
      await jest.advanceTimersByTimeAsync(1);
      expect(FakeXHR.instances.length).toBe(BOTH_REQUESTS);
    });

    it('retries after a null token so a sign-in during the session still connects', async () => {
      const getToken = jest.fn<Promise<string | null>, []>().mockResolvedValue(null);
      const { client } = makeClient(getToken);

      await client.connect();
      expect(FakeXHR.instances.length).toBe(0);

      getToken.mockResolvedValue('token-after-sign-in');
      await jest.advanceTimersByTimeAsync(BACKOFF_CAP_MS);

      expect(FakeXHR.instances.length).toBe(1);
    });

    it('retries after an empty token instead of connecting without credentials', async () => {
      const getToken = jest.fn<Promise<string | null>, []>().mockResolvedValue('');
      const { client } = makeClient(getToken);

      await client.connect();
      expect(FakeXHR.instances.length).toBe(0);

      getToken.mockResolvedValue('token-after-sign-in');
      await jest.advanceTimersByTimeAsync(TOKEN_RETRY_MS);

      expect(FakeXHR.instances.length).toBe(1);
    });

    it('reports a rejected getToken() and schedules a retry instead of rejecting', async () => {
      const getToken = jest
        .fn<Promise<string | null>, []>()
        .mockRejectedValue(new Error('secure store unavailable'));
      const { client, onError } = makeClient(getToken);

      await expect(client.connect()).resolves.toBeUndefined();

      expect(onError).toHaveBeenCalledWith(
        expect.objectContaining({ message: 'secure store unavailable' }),
      );
      expect(FakeXHR.instances.length).toBe(0);

      getToken.mockResolvedValue('token-after-recovery');
      await jest.advanceTimersByTimeAsync(BACKOFF_CAP_MS);

      expect(FakeXHR.instances.length).toBe(1);
    });
  });

  describe('concurrency and ordering', () => {
    it('opens exactly one live socket when two connect() calls overlap', async () => {
      const { client, onEvent } = makeClient();

      const first = client.connect();
      const second = client.connect();
      await Promise.all([first, second]);

      expect(FakeXHR.instances.length).toBe(1);
      const socket = xhrAt(0);
      expect(socket.sent).toBe(true);
      expect(socket.aborted).toBe(false);

      socket.emit(block({ id: '1', data: { from: 'active' } }));
      expect(onEvent).toHaveBeenCalledTimes(1);
      expect(onEvent).toHaveBeenCalledWith({ id: '1', type: 'message', data: { from: 'active' } });
    });

    it('coalesces a connect() fired while the first is still fetching its token', async () => {
      let resolveToken!: (value: string | null) => void;
      const getToken = jest.fn<Promise<string | null>, []>(
        () => new Promise<string | null>((resolve) => (resolveToken = resolve)),
      );
      const { client } = makeClient(getToken);

      const first = client.connect();
      const second = client.connect();
      expect(getToken).toHaveBeenCalledTimes(1);

      resolveToken('token-1');
      await Promise.all([first, second]);

      expect(FakeXHR.instances.length).toBe(1);
    });

    it('delivers no more events after disconnect(), even if the network still emits', async () => {
      const { client, onEvent } = makeClient();
      await client.connect();
      const xhr = xhrAt(0);

      client.disconnect();
      xhr.emit(block({ id: '1', data: { a: 1 } }));

      expect(onEvent).not.toHaveBeenCalled();
    });

    it('clears a pending reconnect timer on disconnect(), so a teardown never races a reconnect', async () => {
      const { client } = makeClient();
      await client.connect();
      xhrAt(0).triggerError();

      client.disconnect();
      await jest.advanceTimersByTimeAsync(HEARTBEAT_WATCHDOG_MS);

      expect(FakeXHR.instances.length).toBe(1);
    });

    it('aborts the open request on disconnect()', async () => {
      const { client } = makeClient();
      await client.connect();

      client.disconnect();

      expect(xhrAt(0).aborted).toBe(true);
    });

    it('aborts the open request on dispose()', async () => {
      const { client } = makeClient();
      await client.connect();

      client.dispose();

      expect(xhrAt(0).aborted).toBe(true);
    });

    it('stays closed past the watchdog timeout after disconnect()', async () => {
      const { client } = makeClient();
      await client.connect();

      client.disconnect();
      await jest.advanceTimersByTimeAsync(PAST_WATCHDOG_MS);

      expect(FakeXHR.instances.length).toBe(1);
    });

    it('detaches a replaced request, so its late end schedules nothing', async () => {
      const { client } = makeClient();
      await client.connect();
      xhrAt(0).triggerError();
      await jest.advanceTimersByTimeAsync(PAST_FIRST_BACKOFF_MS);

      xhrAt(0).triggerLoadEnd();
      await jest.advanceTimersByTimeAsync(PAST_SECOND_BACKOFF_MS);

      expect(xhrAt(0).aborted).toBe(true);
      expect(FakeXHR.instances.length).toBe(BOTH_REQUESTS);
    });

    it('aborts the silent request as soon as the watchdog fires, before the next token arrives', async () => {
      const getToken = jest
        .fn<Promise<string | null>, []>()
        .mockResolvedValueOnce('token-1')
        .mockReturnValue(new Promise<string | null>(() => undefined));
      const { client } = makeClient(getToken);
      await client.connect();

      await jest.advanceTimersByTimeAsync(HEARTBEAT_WATCHDOG_MS);

      expect(xhrAt(0).aborted).toBe(true);
    });

    it('does not connect when dispose() happens while the token fetch is still in flight', async () => {
      let resolveToken!: (value: string | null) => void;
      const getToken = jest.fn<Promise<string | null>, []>(
        () => new Promise<string | null>((resolve) => (resolveToken = resolve)),
      );
      const { client } = makeClient(getToken);

      const connectPromise = client.connect();
      client.dispose();
      resolveToken('token-1');
      await connectPromise;

      expect(FakeXHR.instances.length).toBe(0);
    });

    it('does not connect when disconnect() happens while the token fetch is still in flight', async () => {
      let resolveToken!: (value: string | null) => void;
      const getToken = jest.fn<Promise<string | null>, []>(
        () => new Promise<string | null>((resolve) => (resolveToken = resolve)),
      );
      const { client } = makeClient(getToken);

      const connectPromise = client.connect();
      client.disconnect();
      resolveToken('token-1');
      await connectPromise;

      expect(FakeXHR.instances.length).toBe(0);
    });

    it('neither reports nor retries a token failure that lands after disconnect()', async () => {
      let rejectToken!: (reason: Error) => void;
      const getToken = jest.fn<Promise<string | null>, []>(
        () => new Promise<string | null>((_resolve, reject) => (rejectToken = reject)),
      );
      const { client, onError } = makeClient(getToken);

      const connectPromise = client.connect();
      client.disconnect();
      rejectToken(new Error('secure store unavailable'));
      await connectPromise;
      await jest.advanceTimersByTimeAsync(HEARTBEAT_WATCHDOG_MS);

      expect(onError).not.toHaveBeenCalled();
      expect(FakeXHR.instances.length).toBe(0);
    });

    it('connects when a connect() lands after disconnect() but before the token resolves', async () => {
      let resolveToken!: (value: string | null) => void;
      const getToken = jest.fn<Promise<string | null>, []>(
        () => new Promise<string | null>((resolve) => (resolveToken = resolve)),
      );
      const { client } = makeClient(getToken);

      const connectPromise = client.connect();
      client.disconnect();
      const reconnectPromise = client.connect();
      resolveToken('token-1');
      await Promise.all([connectPromise, reconnectPromise]);

      expect(FakeXHR.instances.length).toBe(1);
      expect(xhrAt(0).sent).toBe(true);
    });

    it('ignores connect() after dispose()', async () => {
      const { client, getToken } = makeClient();

      client.dispose();
      await client.connect();

      expect(getToken).not.toHaveBeenCalled();
      expect(FakeXHR.instances.length).toBe(0);
    });
  });

  describe('timing and dwell', () => {
    it('jitters the reconnect delay into [base, 2*base) rather than firing at base', async () => {
      jitter = NEAR_FULL_JITTER;
      const { client } = makeClient();
      await client.connect();

      xhrAt(0).triggerError();

      await jest.advanceTimersByTimeAsync(FIRST_BACKOFF_MS);
      expect(FakeXHR.instances.length).toBe(1);

      await jest.advanceTimersByTimeAsync(NEARLY_FIRST_BACKOFF_MS);
      expect(FakeXHR.instances.length).toBe(BOTH_REQUESTS);
    });

    it('does not re-arm the watchdog on a progress event that carried no bytes', async () => {
      const { client } = makeClient();
      await client.connect();

      await jest.advanceTimersByTimeAsync(HEARTBEAT_WATCHDOG_MS - FIRST_BACKOFF_MS);
      xhrAt(0).emit('');

      await jest.advanceTimersByTimeAsync(FIRST_BACKOFF_MS);

      expect(FakeXHR.instances.length).toBe(BOTH_REQUESTS);
    });

    it('forces a reconnect exactly at the watchdog timeout, not before', async () => {
      const { client } = makeClient();
      await client.connect();

      await jest.advanceTimersByTimeAsync(HEARTBEAT_WATCHDOG_MS - 1);
      expect(FakeXHR.instances.length).toBe(1);

      await jest.advanceTimersByTimeAsync(1);
      expect(FakeXHR.instances.length).toBe(BOTH_REQUESTS);
    });

    it('resets the watchdog window on data receipt, deferring the forced reconnect', async () => {
      const { client } = makeClient();
      await client.connect();

      await jest.advanceTimersByTimeAsync(HEARTBEAT_WATCHDOG_MS - FIRST_BACKOFF_MS);
      expect(FakeXHR.instances.length).toBe(1);

      xhrAt(0).emit(block({ id: '1', data: { a: 1 } }));

      await jest.advanceTimersByTimeAsync(HEARTBEAT_WATCHDOG_MS - FIRST_BACKOFF_MS);
      expect(FakeXHR.instances.length).toBe(1);

      await jest.advanceTimersByTimeAsync(FIRST_BACKOFF_MS);
      expect(FakeXHR.instances.length).toBe(BOTH_REQUESTS);
    });

    it('reconnects at the exact base backoff delay after the first failure', async () => {
      jitter = 0;
      const { client } = makeClient();
      await client.connect();

      xhrAt(0).triggerError();

      await jest.advanceTimersByTimeAsync(FIRST_BACKOFF_MS - 1);
      expect(FakeXHR.instances.length).toBe(1);
      await jest.advanceTimersByTimeAsync(1);
      expect(FakeXHR.instances.length).toBe(BOTH_REQUESTS);
    });

    it('doubles the backoff on consecutive failures and resets it after a successful data receipt', async () => {
      jitter = 0;
      const { client } = makeClient();
      await client.connect();

      xhrAt(0).triggerError();
      await jest.advanceTimersByTimeAsync(FIRST_BACKOFF_MS);
      expect(FakeXHR.instances.length).toBe(BOTH_REQUESTS);

      xhrAt(1).triggerError();
      await jest.advanceTimersByTimeAsync(SECOND_BACKOFF_MS - 1);
      expect(FakeXHR.instances.length).toBe(BOTH_REQUESTS);
      await jest.advanceTimersByTimeAsync(1);
      expect(FakeXHR.instances.length).toBe(THREE_REQUESTS);

      xhrAt(SECOND_REQUEST_INDEX).emit(block({ id: '1', data: { a: 1 } }));
      xhrAt(SECOND_REQUEST_INDEX).triggerError();
      await jest.advanceTimersByTimeAsync(FIRST_BACKOFF_MS - 1);
      expect(FakeXHR.instances.length).toBe(THREE_REQUESTS);
      await jest.advanceTimersByTimeAsync(1);
      expect(FakeXHR.instances.length).toBe(FOUR_REQUESTS);
    });

    it('caps the backoff delay at MAX_RECONNECT_MS after repeated failures', async () => {
      jitter = 0;
      const { client } = makeClient();
      await client.connect();

      for (let i = 0; i < CAP_REACHING_ATTEMPTS; i++) {
        xhrAt(FakeXHR.instances.length - 1).triggerError();
        await jest.advanceTimersByTimeAsync(BACKOFF_CAP_MS);
      }
      expect(FakeXHR.instances.length).toBe(SIX_REQUESTS);

      xhrAt(SIXTH_REQUEST_INDEX).triggerError();
      await jest.advanceTimersByTimeAsync(BACKOFF_CAP_MS - 1);
      expect(FakeXHR.instances.length).toBe(SIX_REQUESTS);
      await jest.advanceTimersByTimeAsync(1);
      expect(FakeXHR.instances.length).toBe(SEVEN_REQUESTS);
    });
  });

  describe('resume via Last-Event-ID', () => {
    it('sends no Last-Event-ID header before any id has been seen', async () => {
      const { client } = makeClient();
      await client.connect();

      expect(xhrAt(0).requestHeaders['Last-Event-ID']).toBeUndefined();
    });

    it('sends the last seen id as Last-Event-ID on reconnect', async () => {
      jitter = 0;
      const { client } = makeClient();
      await client.connect();

      xhrAt(0).emit(block({ id: 'evt-42', data: { a: 1 } }));
      xhrAt(0).triggerError();

      await jest.advanceTimersByTimeAsync(FIRST_BACKOFF_MS);
      expect(xhrAt(1).requestHeaders['Last-Event-ID']).toBe('evt-42');
    });
  });
});

describe('response cap reconnect', () => {
  type Handler = () => void;

  class CapXHR {
    static instances: CapXHR[] = [];

    responseText = '';
    status = STATUS_OK;
    aborted = false;
    onprogress: Handler | null = null;
    onerror: Handler | null = null;
    onloadend: Handler | null = null;

    constructor() {
      CapXHR.instances.push(this);
    }

    open(): void {}
    setRequestHeader(): void {}
    getResponseHeader(): string | null {
      return null;
    }
    send(): void {}
    abort(): void {
      this.aborted = true;
    }

    emit(chunk: string): void {
      this.responseText += chunk;
      this.onprogress?.();
    }
  }

  function makeClient() {
    return new SSEClient(
      'https://api.example.com/v1/events',
      jest.fn<Promise<string | null>, []>().mockResolvedValue('token-1'),
      jest.fn(),
      jest.fn(),
      streamIO(() => new CapXHR()),
    );
  }

  function opened(index: number): CapXHR {
    const xhr = CapXHR.instances[index];
    if (!xhr) throw new Error(`no CapXHR at ${index}`);
    return xhr;
  }

  describe('SSEClient response cap reconnect', () => {
    beforeEach(() => {
      CapXHR.instances = [];
      jest.useFakeTimers();
      jitter = 0;
    });

    afterEach(() => {
      jest.useRealTimers();
      jest.restoreAllMocks();
    });

    it('does not reconnect synchronously when the cap is hit without a terminator', async () => {
      const client = makeClient();
      await client.connect();

      opened(0).emit('x'.repeat(MAX_RESPONSE_BYTES));
      await Promise.resolve();

      expect(CapXHR.instances.length).toBe(1);
      await jest.advanceTimersByTimeAsync(FIRST_BACKOFF_MS);
      expect(CapXHR.instances.length).toBe(BOTH_REQUESTS);
    });

    it('closes the stalled request at the cap while it waits to reconnect', async () => {
      const client = makeClient();
      await client.connect();

      opened(0).emit('x'.repeat(MAX_RESPONSE_BYTES));

      expect(opened(0).aborted).toBe(true);
      expect(CapXHR.instances.length).toBe(1);
    });

    it('grows the delay while the same oversized block keeps stalling', async () => {
      const client = makeClient();
      await client.connect();

      opened(0).emit('x'.repeat(MAX_RESPONSE_BYTES));
      await jest.advanceTimersByTimeAsync(FIRST_BACKOFF_MS);
      opened(1).emit('x'.repeat(MAX_RESPONSE_BYTES));

      await jest.advanceTimersByTimeAsync(SECOND_BACKOFF_MS - 1);
      expect(CapXHR.instances.length).toBe(BOTH_REQUESTS);
      await jest.advanceTimersByTimeAsync(1);
      expect(CapXHR.instances.length).toBe(THREE_REQUESTS);
    });

    it('reconnects immediately when the stream advanced lastEventId', async () => {
      const client = makeClient();
      await client.connect();

      opened(0).emit(`id: 5\ndata: {}\n\n:${'x'.repeat(MAX_RESPONSE_BYTES)}`);
      await Promise.resolve();
      await Promise.resolve();

      expect(CapXHR.instances.length).toBe(BOTH_REQUESTS);
    });
  });
});

describe('HTTP status handling', () => {
  type Handler = () => void;

  class StatusXHR {
    static instances: StatusXHR[] = [];

    responseText = '';
    status = 0;
    requestHeaders: Record<string, string> = {};
    responseHeaders: Record<string, string> = {};

    onprogress: Handler | null = null;
    onerror: Handler | null = null;
    onloadend: Handler | null = null;

    constructor() {
      StatusXHR.instances.push(this);
    }

    open(): void {}

    setRequestHeader(name: string, value: string): void {
      this.requestHeaders[name] = value;
    }

    getResponseHeader(name: string): string | null {
      return this.responseHeaders[name] ?? null;
    }

    send(): void {}

    abort(): void {}

    respond(status: number, body: string, headers: Record<string, string> = {}): void {
      this.status = status;
      this.responseHeaders = headers;
      this.responseText += body;
      this.onprogress?.();
      this.onloadend?.();
    }

    stream(chunk: string): void {
      this.status = 200;
      this.responseText += chunk;
      this.onprogress?.();
    }
  }

  const ERROR_BODY = '{"error":"rate_limited","message":"slow down"}\n\n';

  function latest(): StatusXHR {
    const xhr = StatusXHR.instances[StatusXHR.instances.length - 1];
    if (!xhr) throw new Error('no StatusXHR opened');
    return xhr;
  }

  function makeClient() {
    const onEvent = jest.fn<void, [ServerEvent]>();
    const onError = jest.fn<void, [unknown]>();
    const client = new SSEClient(
      'https://api.example.com/v1/events',
      jest.fn<Promise<string | null>, []>().mockResolvedValue('token-1'),
      onEvent,
      onError,
      streamIO(() => new StatusXHR()),
    );
    return { client, onEvent, onError };
  }

  async function msUntilNextOpen(): Promise<number> {
    const before = StatusXHR.instances.length;
    let waited = 0;
    while (StatusXHR.instances.length === before) {
      await jest.advanceTimersByTimeAsync(POLL_STEP_MS);
      waited += POLL_STEP_MS;
      if (waited > GIVE_UP_AFTER_MS) throw new Error('client never reconnected');
    }
    return waited;
  }

  describe('SSEClient HTTP status handling', () => {
    beforeEach(() => {
      StatusXHR.instances = [];
      jest.useFakeTimers();
      jitter = 0;
      clearSessionExpired();
    });

    afterEach(() => {
      jest.useRealTimers();
      jest.restoreAllMocks();
      clearSessionExpired();
    });

    it.each([TOO_MANY_REQUESTS, STATUS_BAD_GATEWAY])(
      'grows the backoff to the cap when every %i response carries a body',
      async (status) => {
        const { client } = makeClient();
        await client.connect();

        const delays: number[] = [];
        for (let attempt = 0; attempt < DELAY_SERIES_ATTEMPTS; attempt++) {
          latest().respond(status, ERROR_BODY);
          delays.push(await msUntilNextOpen());
        }

        expect(delays).toEqual([
          FIRST_BACKOFF_MS,
          SECOND_BACKOFF_MS,
          THIRD_BACKOFF_MS,
          FOURTH_BACKOFF_MS,
          FIFTH_BACKOFF_MS,
          BACKOFF_CAP_MS,
          BACKOFF_CAP_MS,
        ]);
      },
    );

    it('reports a refused stream through onError with its status and correlation id', async () => {
      const { client, onError } = makeClient();
      await client.connect();
      const sent = latest().requestHeaders['X-Correlation-ID'] ?? null;

      latest().respond(STATUS_BAD_GATEWAY, ERROR_BODY);

      expect(onError).toHaveBeenCalledTimes(1);
      const error = onError.mock.calls[0]?.[0];
      expect(error).toMatchObject({ name: 'SSEHttpError', status: 502, correlationId: sent });
      expect(instanceOrFail(error, Error).message).toBe(
        `SSE stream refused (status=502, corr_id=${sent})`,
      );
    });

    it('does not feed an error body to the event parser', async () => {
      const { client, onEvent, onError } = makeClient();
      await client.connect();

      latest().respond(STATUS_INTERNAL_ERROR, 'id: 9\ndata: {"leak":true}\n\n');

      expect(onEvent).not.toHaveBeenCalled();
      expect(onError.mock.calls.map(([error]) => error)).toEqual([
        expect.objectContaining({ name: 'SSEHttpError' }),
      ]);
    });

    it('marks the session expired on a 401', async () => {
      const { client } = makeClient();
      await client.connect();

      latest().respond(STATUS_UNAUTHORIZED, '{"error":"unauthorized"}');

      expect(getSessionExpired()).toBe(true);
    });

    it('leaves the session alone on a refusal that is not a 401', async () => {
      const { client } = makeClient();
      await client.connect();

      latest().respond(STATUS_FORBIDDEN, '{"error":"forbidden"}');

      expect(getSessionExpired()).toBe(false);
    });

    it('does not expire credentials renewed after the refused stream was opened', async () => {
      const { client } = makeClient();
      await client.connect();

      renewSessionCredentials();
      latest().respond(STATUS_UNAUTHORIZED, '{"error":"unauthorized"}');

      expect(getSessionExpired()).toBe(false);
    });

    it('waits at least the Retry-After seconds before reconnecting', async () => {
      const { client } = makeClient();
      await client.connect();

      latest().respond(TOO_MANY_REQUESTS, ERROR_BODY, { 'Retry-After': '12' });

      expect(await msUntilNextOpen()).toBe(RETRY_AFTER_SECONDS_MS);
    });

    it('honours a Retry-After given as an HTTP date', async () => {
      const { client } = makeClient();
      await client.connect();

      const at = new Date(Date.now() + RETRY_AFTER_DATE_MS).toUTCString();
      latest().respond(STATUS_UNAVAILABLE, ERROR_BODY, { 'Retry-After': at });

      const waited = await msUntilNextOpen();
      expect(waited).toBeGreaterThanOrEqual(RETRY_AFTER_DATE_MS - FIRST_BACKOFF_MS);
      expect(waited).toBeLessThanOrEqual(RETRY_AFTER_DATE_MS);
    });

    it('bounds a hostile Retry-After to five minutes', async () => {
      const { client } = makeClient();
      await client.connect();

      latest().respond(TOO_MANY_REQUESTS, ERROR_BODY, { 'Retry-After': '999999999' });

      expect(await msUntilNextOpen()).toBe(FIVE_MINUTES_MS);
    });

    it('falls back to the backoff when Retry-After is unparseable', async () => {
      const { client } = makeClient();
      await client.connect();

      latest().respond(TOO_MANY_REQUESTS, ERROR_BODY, { 'Retry-After': 'soon' });

      expect(await msUntilNextOpen()).toBe(FIRST_BACKOFF_MS);
    });

    it('reconnects without reporting an error when a 200 stream ends', async () => {
      const { client, onError } = makeClient();
      await client.connect();

      latest().stream('id: 1\ndata: {"a":1}\n\n');
      latest().onloadend?.();

      expect(onError).not.toHaveBeenCalled();
      expect(await msUntilNextOpen()).toBe(FIRST_BACKOFF_MS);
    });

    it('treats a 300 as a refusal', async () => {
      const { client, onError } = makeClient();
      await client.connect();

      latest().respond(MULTIPLE_CHOICES, ERROR_BODY);

      expect(onError.mock.calls[0]?.[0]).toMatchObject({
        name: 'SSEHttpError',
        status: MULTIPLE_CHOICES,
      });
    });

    it('reads a Retry-After padded with whitespace', async () => {
      const { client } = makeClient();
      await client.connect();

      latest().respond(TOO_MANY_REQUESTS, ERROR_BODY, { 'Retry-After': ' 12 ' });

      expect(await msUntilNextOpen()).toBe(TWELVE_SECONDS_MS);
    });

    it('reads a Retry-After date that starts and ends with digits as a date', async () => {
      const { client } = makeClient();
      await client.connect();

      latest().respond(TOO_MANY_REQUESTS, ERROR_BODY, { 'Retry-After': '2099-01-01T00:00:00' });

      expect(await msUntilNextOpen()).toBe(FIVE_MINUTES_MS);
    });

    it('resets the backoff once a 200 stream delivers bytes after refusals', async () => {
      const { client, onEvent } = makeClient();
      await client.connect();

      latest().respond(STATUS_BAD_GATEWAY, ERROR_BODY);
      await msUntilNextOpen();
      latest().respond(STATUS_BAD_GATEWAY, ERROR_BODY);
      await msUntilNextOpen();

      latest().stream('id: 1\ndata: {"a":1}\n\n');
      latest().onloadend?.();

      expect(onEvent).toHaveBeenCalledTimes(1);
      expect(await msUntilNextOpen()).toBe(FIRST_BACKOFF_MS);
    });
  });
});

describe('SSEClient reconnect telemetry', () => {
  beforeEach(async () => {
    FakeXHR.instances = [];
    jest.useFakeTimers();
    await signInTestUser();
    __http.reply(EVENT_ROUTES, { status: 202 });
  });

  afterEach(() => {
    jest.useRealTimers();
    jest.restoreAllMocks();
  });

  it('reports one sse_reconnect per episode and a new one after data resets it', async () => {
    const { client } = makeClient();
    await client.connect();

    xhrAt(0).triggerError();
    await jest.advanceTimersByTimeAsync(BACKOFF_CAP_MS);
    xhrAt(1).triggerError();
    await jest.advanceTimersByTimeAsync(BACKOFF_CAP_MS);
    const afterFirstEpisode = reconnectEventsSent();
    expect(afterFirstEpisode).toBe(1);
    expect(JSON.parse(__http.last().body)).toMatchObject({ type: 'sse_reconnect' });

    xhrAt(SECOND_REQUEST_INDEX).emit(block({ id: '1', type: 'x', data: {} }));
    xhrAt(SECOND_REQUEST_INDEX).triggerError();
    await jest.advanceTimersByTimeAsync(0);

    expect(reconnectEventsSent()).toBe(afterFirstEpisode + 1);
  });

  it('swallows a failed telemetry send so the reconnect still happens', async () => {
    __http.fail(EVENT_ROUTES, __http.transportError());
    const { client } = makeClient();
    await client.connect();

    xhrAt(0).triggerError();
    await jest.advanceTimersByTimeAsync(BACKOFF_CAP_MS);

    expect(FakeXHR.instances.length).toBe(BOTH_REQUESTS);
  });
});

describe('SSEClient reconnect telemetry while signed out', () => {
  beforeEach(() => {
    FakeXHR.instances = [];
    jest.useFakeTimers();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('warns that the reconnect event was not recorded, and still reconnects', async () => {
    const { client } = makeClient();
    await client.connect();

    xhrAt(0).triggerError();
    await jest.advanceTimersByTimeAsync(PAST_FIRST_BACKOFF_MS);

    expect(FakeXHR.instances.length).toBe(BOTH_REQUESTS);
    expect(warnings).toEqual([['[sse] recording reconnect event failed', expect.any(Error)]]);
  });
});
