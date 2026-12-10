import { Platform } from 'react-native';
import { createApiClient, ApiError, NetworkError } from '@shared/apiClient';
import { recordLogs, type RecordedLogs } from '@testing/fakes/log/inMemoryLogger';
import { TEST_API_BASE, steppingRandom } from '@testing/test/api';
import {
  clearSessionExpired,
  getSessionExpired,
  renewSessionCredentials,
  runSignOutCleanups,
  testApiAuth,
  testDevice,
  testExpiry,
} from '@testing/test/services';
import {
  installSessionLookup,
  type SessionLookup,
} from '@shared/apiClient/__tests__/sessionLookup';
import { createDevice, deviceExpoRuntime, type Build } from '@shared/device';
import { ContractError, describeError, isNetworkError } from '@shared/failure';
import { instanceOrFail } from '@testing/typedDoubles';

const { __http, fakeFetch } = require('@testing/doubles/fetch.js');

const STATUS_ACCEPTED = 202;
const STATUS_NO_CONTENT = 204;
const STATUS_BAD_REQUEST = 400;
const STATUS_FORBIDDEN = 403;
const STATUS_NOT_FOUND = 404;
const STATUS_CONFLICT = 409;
const STATUS_TOO_MANY_REQUESTS = 429;
const STATUS_SERVER_ERROR = 500;
const STATUS_UNAVAILABLE = 503;
const MICROTASK_TURNS = 5;
const LOOKUP_DEADLINE_MS = 15_000;
const JUST_BEFORE_LOOKUP_DEADLINE_MS = LOOKUP_DEADLINE_MS - 1;

let duringRequest: (() => void) | undefined;

const { apiFetch } = createApiClient({
  baseUrl: TEST_API_BASE,
  random: steppingRandom(),
  auth: testApiAuth,
  expiry: testExpiry,
  device: testDevice,
  fetch: async (url, init) => {
    const response = await fakeFetch(url, init);
    duringRequest?.();
    return response;
  },
});

let getSession: SessionLookup;

function withSession(accessToken: string | null | undefined = 'tok') {
  getSession.mockResolvedValue({
    data: { session: accessToken == null ? null : { access_token: accessToken } },
    error: null,
  });
}

const originalOS = Platform.OS;

beforeEach(() => {
  clearSessionExpired();
  getSession = installSessionLookup();
});

afterEach(() => {
  Platform.OS = originalOS;
});

const TIMEOUT_MESSAGE_PATTERN = /timed out after 15000ms$/;
const BAD_REQUEST_STATUS = 400;
const SERVICE_UNAVAILABLE_STATUS = 503;

describe('authorization()', () => {
  it('throws NetworkError(transport) when the session refresh fails offline (AuthRetryableFetchError)', async () => {
    getSession.mockResolvedValue({
      data: { session: null },
      error: { name: 'AuthRetryableFetchError', message: 'network request failed' },
    });

    await expect(apiFetch('/v1/library/tracks')).rejects.toBeInstanceOf(NetworkError);
    expect(__http.requests.length).toBe(0);
  });

  it('throws ApiError(401) using the auth API error message when the refresh token is stale/malformed', async () => {
    getSession.mockResolvedValue({
      data: { session: null },
      error: { name: 'AuthApiError', message: 'refresh_token_not_found' },
    });

    await expect(apiFetch('/v1/library/tracks')).rejects.toMatchObject({
      status: 401,
      message: expect.stringContaining('refresh_token_not_found'),
    });
    expect(__http.requests.length).toBe(0);
  });

  it('throws ApiError(401) with "no active session" when signed out with no error (first launch)', async () => {
    getSession.mockResolvedValue({ data: { session: null }, error: null });

    await expect(apiFetch('/v1/library/tracks')).rejects.toMatchObject({
      status: 401,
      message: expect.stringContaining('no active session'),
    });
    expect(__http.requests.length).toBe(0);
  });

  it('throws ApiError(401) when the session object carries no access_token', async () => {
    getSession.mockResolvedValue({ data: { session: {} }, error: null });

    await expect(apiFetch('/v1/library/tracks')).rejects.toBeInstanceOf(ApiError);
    expect(__http.requests.length).toBe(0);
  });

  it('propagates a rejected getSession() instead of silently succeeding', async () => {
    getSession.mockRejectedValue(new Error('secure store unavailable'));

    await expect(apiFetch('/v1/library/tracks')).rejects.toThrow('secure store unavailable');
    expect(__http.requests.length).toBe(0);
  });

  it('never sends a request when there is no usable session', async () => {
    getSession.mockResolvedValue({ data: { session: null }, error: null });

    await expect(apiFetch('/v1/library/tracks')).rejects.toBeInstanceOf(ApiError);
    expect(__http.requests.length).toBe(0);
  });

  it('fails closed with ApiError(401) when error is set even though a session with an access_token is also present', async () => {
    getSession.mockResolvedValue({
      data: { session: { access_token: 'still-cached-token' } },
      error: { name: 'AuthApiError', message: 'signed out on another device' },
    });

    await expect(apiFetch('/v1/library/tracks')).rejects.toMatchObject({ status: 401 });
    expect(__http.requests.length).toBe(0);
  });
});

describe('apiFetch header merge', () => {
  it('sends ngrok-skip-browser-warning, the bearer token, then merges caller headers, with the token only in Authorization', async () => {
    withSession('secret-token-value');
    __http.reply('GET /v1/library/tracks', { status: 200, json: [] });

    await apiFetch('/v1/library/tracks', { headers: { 'Content-Type': 'application/json' } });

    const request = __http.last();
    expect(request.headers.Authorization).toBe('Bearer secret-token-value');
    expect(request.headers['ngrok-skip-browser-warning']).toBe('1');
    expect(request.headers['Content-Type']).toBe('application/json');
    expect(request.url).not.toContain('secret-token-value');
    expect(request.query).not.toContain('secret-token-value');
  });

  it('lets caller headers override the computed defaults', async () => {
    withSession();
    __http.reply('POST /v1/feedback/reports', { status: 202 });

    await apiFetch('/v1/feedback/reports', {
      method: 'POST',
      headers: { 'ngrok-skip-browser-warning': '0' },
    });

    expect(__http.last().headers['ngrok-skip-browser-warning']).toBe('0');
  });

  it('keeps the session bearer token when a caller supplies its own Authorization header', async () => {
    withSession('wrapper-computed-token');
    __http.reply('GET /v1/library/tracks', { status: 200, json: [] });

    await apiFetch('/v1/library/tracks', {
      headers: { Authorization: 'Bearer caller-supplied-token' },
    });

    expect(__http.last().headers.Authorization).toBe('Bearer wrapper-computed-token');
  });

  it('keeps the session bearer token when a caller forwards a whole header set that carries one', async () => {
    withSession('wrapper-computed-token');
    __http.reply('POST /v1/feedback/reports', { status: 202 });

    await apiFetch('/v1/feedback/reports', {
      method: 'POST',
      headers: {
        Authorization: 'Bearer forwarded-from-another-context',
        'Content-Type': 'application/json',
      },
    });

    expect(__http.last().headers.Authorization).toBe('Bearer wrapper-computed-token');
    expect(__http.last().headers['Content-Type']).toBe('application/json');
  });
});

describe('server-side 401 marks the session expired without signing out', () => {
  it('calls markSessionExpired on a server 401 (revoked/rotated token the SDK still trusted)', async () => {
    withSession();
    __http.reply('GET /v1/library/tracks', { status: 401, json: { message: 'revoked' } });

    await expect(apiFetch('/v1/library/tracks')).rejects.toMatchObject({ status: 401 });
    expect(getSessionExpired()).toBe(true);
  });

  it('does not mark the session expired on a 500 (backend fault, not an auth problem)', async () => {
    withSession();
    __http.reply('GET /v1/library/tracks', { status: 500, json: { message: 'boom' } });

    await expect(apiFetch('/v1/library/tracks')).rejects.toMatchObject({ status: 500 });
    expect(getSessionExpired()).toBe(false);
  });
});

describe('non-2xx status ladder throws ApiError(status)', () => {
  const cases: [number, string][] = [
    [STATUS_BAD_REQUEST, 'PATCH /v1/feedback/reports'],
    [STATUS_FORBIDDEN, 'GET /v1/library/tracks'],
    [STATUS_NOT_FOUND, 'DELETE /v1/library/playlists/p1'],
    [STATUS_CONFLICT, 'PATCH /v1/library/playlists/p1'],
    [STATUS_TOO_MANY_REQUESTS, 'GET /v1/library/tracks'],
    [STATUS_SERVER_ERROR, 'GET /v1/library/tracks'],
    [STATUS_UNAVAILABLE, 'GET /v1/library/tracks'],
  ];

  it.each(cases)('status %i throws ApiError with that status', async (status, spec) => {
    withSession();
    __http.reply(spec, { status, json: { message: 'nope' } });
    const [method = '', path = ''] = spec.split(' ');

    await expect(apiFetch(path, { method })).rejects.toMatchObject({ status });
  });

  it('only a 401 among the ladder marks the session expired', async () => {
    withSession();
    __http.reply('GET /v1/library/tracks', { status: 403, json: {} });

    await expect(apiFetch('/v1/library/tracks')).rejects.toMatchObject({ status: 403 });
    expect(getSessionExpired()).toBe(false);
  });
});

describe('the machine-readable error code (ADR-0021) surfaces on ApiError', () => {
  it('carries the error body code onto ApiError.code, and a caller can branch on it', async () => {
    withSession();
    __http.reply('GET /v1/tracks/t1', {
      status: 404,
      json: { detail: 'track not found', code: 'catalog.track_not_found' },
    });

    const error = await apiFetch('/v1/tracks/t1').catch((e: unknown) => e);

    expect(error).toBeInstanceOf(ApiError);
    expect(instanceOrFail(error, ApiError).code).toBe('library.track_not_found');

    const branch =
      error instanceof ApiError && error.code === 'library.track_not_found'
        ? 'missing-track'
        : 'other';
    expect(branch).toBe('missing-track');
  });

  it('keeps the raw code of a code this build does not know, leaving code undefined', async () => {
    withSession();
    __http.reply('GET /v1/tracks/t1', {
      status: 503,
      json: { detail: 'later', code: 'brand.new_code' },
    });

    const error = await apiFetch('/v1/tracks/t1').catch((e: unknown) => e);

    expect(error).toMatchObject({ status: 503, rawCode: 'brand.new_code', detail: 'later' });
    expect(instanceOrFail(error, ApiError).code).toBeUndefined();
  });

  it('carries the problem instance as the correlation id and Retry-After as milliseconds', async () => {
    withSession();
    __http.reply('GET /v1/tracks/t1', {
      status: 429,
      headers: { 'Retry-After': '7' },
      json: { detail: 'slow down', instance: 'abc123' },
    });

    const error = await apiFetch('/v1/tracks/t1').catch((e: unknown) => e);

    expect(error).toMatchObject({ status: 429, correlationId: 'abc123', retryAfterMs: 7000 });
  });

  it('leaves code undefined when the error body omits it, still yielding a usable ApiError', async () => {
    withSession();
    __http.reply('POST /v1/feedback/reports', {
      status: 400,
      json: { detail: 'message required' },
    });

    const error = await apiFetch('/v1/feedback/reports', { method: 'POST' }).catch(
      (e: unknown) => e,
    );

    expect(error).toBeInstanceOf(ApiError);
    expect(instanceOrFail(error, ApiError).status).toBe(BAD_REQUEST_STATUS);
    expect(instanceOrFail(error, ApiError).code).toBeUndefined();
  });

  it('leaves code undefined when the error body is not JSON, degrading to status-only branching', async () => {
    withSession();
    __http.reply('GET /v1/library/tracks', { status: 503, malformed: true });

    const error = await apiFetch('/v1/library/tracks').catch((e: unknown) => e);

    expect(error).toBeInstanceOf(ApiError);
    expect(instanceOrFail(error, ApiError).status).toBe(SERVICE_UNAVAILABLE_STATUS);
    expect(instanceOrFail(error, ApiError).code).toBeUndefined();
  });
});

describe('readBody status short-circuit (202/204 vs 200/201), and the unreachable 304 arm', () => {
  it.each([STATUS_ACCEPTED, STATUS_NO_CONTENT])(
    'returns undefined for status %i without parsing a body',
    async (status) => {
      withSession();
      __http.reply('DELETE /v1/library/playlists/p1/tracks/t1', { status, malformed: true });

      await expect(
        apiFetch('/v1/library/playlists/p1/tracks/t1', { method: 'DELETE' }),
      ).resolves.toBeUndefined();
    },
  );

  it('throws ApiError(304) and never parses a body, since 304 is outside response.ok', async () => {
    withSession();
    __http.reply('DELETE /v1/library/playlists/p1/tracks/t1', {
      status: 304,
      malformed: true,
    });

    await expect(
      apiFetch('/v1/library/playlists/p1/tracks/t1', { method: 'DELETE' }),
    ).rejects.toMatchObject({ status: 304 });
  });

  it('parses the body on 200', async () => {
    withSession();
    __http.reply('GET /v1/library/tracks', { status: 200, json: { id: 't1', title: 'A Track' } });

    await expect(apiFetch('/v1/library/tracks')).resolves.toEqual({ id: 't1', title: 'A Track' });
  });

  it('parses the body on 201', async () => {
    withSession();
    __http.reply('POST /v1/library/playlists', { status: 201, json: { id: 'p1' } });

    await expect(apiFetch('/v1/library/playlists', { method: 'POST' })).resolves.toEqual({
      id: 'p1',
    });
  });
});

describe('readBody adversarial payloads', () => {
  it('resolves a JSON null body as-is rather than throwing', async () => {
    withSession();
    __http.reply('GET /v1/library/tracks', { status: 200, json: null });

    await expect(apiFetch('/v1/library/tracks')).resolves.toBeNull();
  });

  it('resolves an array where a record was expected as-is (no shape validation)', async () => {
    withSession();
    __http.reply('GET /v1/library/tracks', { status: 200, json: ['a', 'b'] });

    await expect(apiFetch('/v1/library/tracks')).resolves.toEqual(['a', 'b']);
  });

  it('throws NetworkError(transport) for a truncated/malformed body (e.g. an ngrok warning page)', async () => {
    withSession();
    __http.reply('GET /v1/library/tracks', { status: 200, malformed: true });

    await expect(apiFetch('/v1/library/tracks')).rejects.toBeInstanceOf(NetworkError);
    await expect(apiFetch('/v1/library/tracks')).rejects.toMatchObject({ failure: 'transport' });
  });
});

describe('security: the access token never leaks off the Authorization header', () => {
  it('does not appear in the request URL, the query string, or any thrown error message', async () => {
    withSession('leak-check-token');
    __http.reply('GET /v1/library/tracks', { status: 500, json: {} });

    let thrown: unknown;
    try {
      await apiFetch('/v1/library/tracks?q=hello');
    } catch (error) {
      thrown = error;
    }

    expect(__http.last().url).not.toContain('leak-check-token');
    expect(__http.last().query).not.toContain('leak-check-token');
    expect(instanceOrFail(thrown, Error).message).not.toContain('leak-check-token');
    expect(instanceOrFail(thrown, Error).stack ?? '').not.toContain('leak-check-token');
  });

  it('does not appear in the ApiError message thrown on a pre-flight 401 (stale refresh token)', async () => {
    getSession.mockResolvedValue({
      data: { session: null },
      error: { name: 'AuthApiError', message: 'Invalid Refresh Token: Already Used' },
    });

    await expect(apiFetch('/v1/library/tracks')).rejects.toMatchObject({
      status: 401,
      message: expect.not.stringContaining('leak-check-token'),
    });
    expect(__http.requests.length).toBe(0);
  });
});

describe('deadline release on every path', () => {
  it('does not leave a dangling timer after a successful request', async () => {
    jest.useFakeTimers();
    withSession();
    __http.reply('GET /v1/library/tracks', { status: 200, json: {} });

    await apiFetch('/v1/library/tracks');

    expect(jest.getTimerCount()).toBe(0);
    jest.useRealTimers();
  });

  it('does not leave a dangling timer after a thrown ApiError (non-2xx)', async () => {
    jest.useFakeTimers();
    withSession();
    __http.reply('GET /v1/library/tracks', { status: 404, json: {} });

    await expect(apiFetch('/v1/library/tracks')).rejects.toBeInstanceOf(ApiError);

    expect(jest.getTimerCount()).toBe(0);
    jest.useRealTimers();
  });

  it('does not leave a dangling timer after a thrown NetworkError (truncated body)', async () => {
    jest.useFakeTimers();
    withSession();
    __http.reply('GET /v1/library/tracks', { status: 200, malformed: true });

    await expect(apiFetch('/v1/library/tracks')).rejects.toBeInstanceOf(NetworkError);

    expect(jest.getTimerCount()).toBe(0);
    jest.useRealTimers();
  });

  it('does not leave a dangling timer when authorization() throws before any fetch', async () => {
    jest.useFakeTimers();
    getSession.mockResolvedValue({ data: { session: null }, error: null });

    await expect(apiFetch('/v1/library/tracks')).rejects.toBeInstanceOf(ApiError);

    expect(jest.getTimerCount()).toBe(0);
    jest.useRealTimers();
  });
});

describe('baseUrl', () => {
  it('is used to build the request URL', async () => {
    withSession();
    __http.reply('GET /v1/library/tracks', { status: 200, json: {} });

    await apiFetch('/v1/library/tracks');

    expect(__http.last().url).toBe(`${TEST_API_BASE}/v1/library/tracks`);
  });

  it('is whatever the client was built with', async () => {
    withSession();
    __http.reply('GET /api/v1/library/tracks', { status: 200, json: {} });
    const other = createApiClient({
      baseUrl: 'https://altune.example.org/api',
      random: steppingRandom(),
      fetch: fakeFetch,
      auth: testApiAuth,
      expiry: testExpiry,
      device: testDevice,
    });

    await other.apiFetch('/v1/library/tracks');

    expect(__http.last().url).toBe('https://altune.example.org/api/v1/library/tracks');
  });
});

describe('token lookup deadline', () => {
  let logs: RecordedLogs;

  beforeEach(() => {
    jest.useFakeTimers();
    getSession.mockReset();
    getSession.mockReturnValue(new Promise(() => undefined));
    logs = recordLogs();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  async function flushMicrotasks(): Promise<void> {
    for (let i = 0; i < MICROTASK_TURNS; i += 1) await Promise.resolve();
  }

  describe('apiFetch() when the token lookup never settles', () => {
    it('is still pending at 14999ms and rejects with NetworkError(timeout) at 15000ms without sending', async () => {
      let settled = false;
      const caught = apiFetch('/v1/library/tracks').catch((error: unknown) => {
        settled = true;
        return error;
      });

      jest.advanceTimersByTime(JUST_BEFORE_LOOKUP_DEADLINE_MS);
      await flushMicrotasks();
      expect(settled).toBe(false);

      jest.advanceTimersByTime(1);
      const error = await caught;

      expect(error).toBeInstanceOf(NetworkError);
      expect(error).toMatchObject({ failure: 'timeout' });
      expect(__http.requests).toHaveLength(0);
      expect(jest.getTimerCount()).toBe(0);
    });

    it('logs the timeout as a redacted failure line', async () => {
      const caught = apiFetch('/v1/library/tracks?q=secret').catch(() => undefined);

      jest.advanceTimersByTime(LOOKUP_DEADLINE_MS);
      await caught;

      expect(logs.warnings).toContainEqual([
        '[api] request failed',
        expect.objectContaining({ path: '/v1/library/tracks', failure: 'timeout' }),
      ]);
    });
  });
});

describe('correlation id', () => {
  const SERVER_ACCEPTED_ID = /^[A-Za-z0-9_-]{1,64}$/;

  let logs: RecordedLogs;

  beforeEach(() => {
    getSession.mockReset();
    getSession.mockResolvedValue({ data: { session: { access_token: 'tok' } }, error: null });
    logs = recordLogs();
  });

  afterEach(() => {
    Platform.OS = originalOS;
  });

  function sentCorrelationId(): string | undefined {
    return __http.last().headers['X-Correlation-ID'];
  }

  describe('apiFetch correlation id', () => {
    it('sends an X-Correlation-ID the server accepts on every outgoing request', async () => {
      __http.reply('GET /v1/playlists', { status: 200, json: { items: [] } });

      await apiFetch('/v1/playlists');
      const first = sentCorrelationId();
      await apiFetch('/v1/playlists');
      const second = sentCorrelationId();

      expect(first).toMatch(SERVER_ACCEPTED_ID);
      expect(second).toMatch(SERVER_ACCEPTED_ID);
      expect(second).not.toBe(first);
    });

    it('draws the id from the Random the client was built with, for a request and for a bare id', async () => {
      const ZERO_ID = '0000000000000000';
      const fromZero = createApiClient({
        baseUrl: TEST_API_BASE,
        fetch: fakeFetch,
        auth: testApiAuth,
        expiry: testExpiry,
        device: testDevice,
        random: () => 0,
      });
      __http.reply('GET /v1/playlists', { status: 200, json: { items: [] } });

      await fromZero.apiFetch('/v1/playlists');

      expect(sentCorrelationId()).toBe(ZERO_ID);
      expect(fromZero.newCorrelationId()).toBe(ZERO_ID);
    });

    it('pairs a failed request with the id it sent, in the failure log line', async () => {
      __http.reply('GET /v1/playlists', { status: 503, json: { code: 'unavailable' } });

      await expect(apiFetch('/v1/playlists')).rejects.toMatchObject({ status: 503 });

      const sent = sentCorrelationId();
      expect(sent).toMatch(SERVER_ACCEPTED_ID);
      expect(logs.warnings).toContainEqual([
        '[api] request failed',
        expect.objectContaining({ corr_id: sent }),
      ]);
    });

    it('pairs a transport failure with the id it sent', async () => {
      __http.fail('GET /v1/playlists');

      await expect(apiFetch('/v1/playlists')).rejects.toMatchObject({ name: 'NetworkError' });

      expect(logs.warnings).toContainEqual([
        '[api] request failed',
        expect.objectContaining({ corr_id: sentCorrelationId() }),
      ]);
    });
  });

  describe('apiFetch hands the correlation id to the caller on the error it throws', () => {
    it('a non-2xx response throws an ApiError carrying the id that request sent', async () => {
      __http.reply('GET /v1/playlists', { status: 503, json: { code: 'unavailable' } });

      const thrown = await apiFetch('/v1/playlists').catch((error: unknown) => error);

      expect(thrown).toMatchObject({ status: 503, correlationId: sentCorrelationId() });
    });

    it('an unreachable server throws a NetworkError carrying the id that request sent', async () => {
      __http.fail('GET /v1/playlists');

      const thrown = await apiFetch('/v1/playlists').catch((error: unknown) => error);

      expect(thrown).toMatchObject({ name: 'NetworkError', correlationId: sentCorrelationId() });
    });

    it('a truncated response body throws a NetworkError carrying the id that request sent', async () => {
      __http.reply('GET /v1/playlists', { status: 200, malformed: true });

      const thrown = await apiFetch('/v1/playlists').catch((error: unknown) => error);

      expect(thrown).toMatchObject({ name: 'NetworkError', correlationId: sentCorrelationId() });
    });

    it('a request refused before it leaves the device still carries the id it would have sent', async () => {
      getSession.mockResolvedValue({ data: { session: null }, error: null });

      const thrown = await apiFetch('/v1/playlists').catch((error: unknown) => error);

      expect(thrown).toMatchObject({
        status: 401,
        correlationId: expect.stringMatching(SERVER_ACCEPTED_ID),
      });
    });
  });
});

describe('failure logging', () => {
  const SECRET_TOKEN = 'secret-access-token';

  let logs: RecordedLogs;

  beforeEach(() => {
    getSession.mockReset();
    getSession.mockResolvedValue({
      data: { session: { access_token: SECRET_TOKEN } },
      error: null,
    });
    logs = recordLogs();
  });
  function loggedText(): string {
    return logs.text();
  }

  describe('apiFetch logs every failure at the point it throws', () => {
    it('logs method, endpoint, status and error code for a non-2xx response (a failed add-tracks-to-playlist)', async () => {
      __http.reply('POST /v1/playlists/p1/tracks', {
        status: 409,
        json: { code: 'catalog.playlist_full', detail: 'Road Trip Mix is full' },
      });

      await expect(
        apiFetch('/v1/playlists/p1/tracks', {
          method: 'POST',
          body: JSON.stringify({ track_ids: ['t1'] }),
        }),
      ).rejects.toMatchObject({ status: 409 });

      expect(logs.warnings).toHaveLength(1);
      expect(logs.warnings).toContainEqual([
        '[api] request failed',
        {
          method: 'POST',
          path: '/v1/playlists/p1/tracks',
          corr_id: expect.any(String),
          status: 409,
          code: 'library.playlist_full',
        },
      ]);
    });

    it('logs the failure kind for a transport error', async () => {
      __http.fail('GET /v1/playlists');

      await expect(apiFetch('/v1/playlists')).rejects.toMatchObject({ name: 'NetworkError' });

      expect(logs.warnings).toContainEqual([
        '[api] request failed',
        {
          method: 'GET',
          path: '/v1/playlists',
          corr_id: expect.any(String),
          failure: 'transport',
        },
      ]);
    });

    it('logs a truncated success body as a transport failure', async () => {
      __http.reply('GET /v1/playlists', { status: 200, malformed: true });

      await expect(apiFetch('/v1/playlists')).rejects.toMatchObject({ name: 'NetworkError' });

      expect(logs.warnings).toContainEqual([
        '[api] request failed',
        {
          method: 'GET',
          path: '/v1/playlists',
          corr_id: expect.any(String),
          failure: 'transport',
        },
      ]);
    });

    it('logs a missing session as a 401 without calling the network', async () => {
      getSession.mockResolvedValue({ data: { session: null }, error: null });

      await expect(apiFetch('/v1/playlists')).rejects.toMatchObject({ status: 401 });

      expect(logs.warnings).toContainEqual([
        '[api] request failed',
        {
          method: 'GET',
          path: '/v1/playlists',
          corr_id: expect.any(String),
          status: 401,
        },
      ]);
    });

    it('never logs the query string, the request body, the server detail or the auth token', async () => {
      __http.reply('GET /v1/discovery/search', {
        status: 500,
        json: { code: 'internal', detail: 'boom for my private query' },
      });

      await expect(
        apiFetch('/v1/discovery/search?q=my%20private%20query', {
          headers: { 'X-Private': 'header-value' },
        }),
      ).rejects.toMatchObject({ status: 500 });

      const text = loggedText();
      expect(text).toContain('/v1/discovery/search');
      expect(text).not.toContain('private');
      expect(text).not.toContain('?q=');
      expect(text).not.toContain(SECRET_TOKEN);
      expect(text).not.toContain('Bearer');
      expect(text).not.toContain('header-value');
    });

    it('does not log a caller abort, which is a cancellation rather than a failure', async () => {
      __http.reply('GET /v1/playlists', { status: 200, json: {} });
      const controller = new AbortController();
      controller.abort();

      await expect(apiFetch('/v1/playlists', { signal: controller.signal })).rejects.toMatchObject({
        name: 'AbortError',
      });

      expect(logs.warnings).toEqual([]);
    });

    it('does not log a successful request', async () => {
      __http.reply('GET /v1/playlists', { status: 200, json: { items: [] } });

      await apiFetch('/v1/playlists');

      expect(logs.warnings).toEqual([]);
    });
  });

  describe('apiFetch logs a failure whose class it does not recognize', () => {
    it('logs the class and the schema path of a ContractError', async () => {
      getSession.mockRejectedValue(new ContractError('Session.access_token', 'expected a string'));

      await expect(apiFetch('/v1/playlists')).rejects.toMatchObject({ name: 'ContractError' });

      expect(logs.warnings).toContainEqual([
        '[api] request failed',
        {
          method: 'GET',
          path: '/v1/playlists',
          corr_id: expect.any(String),
          error: 'ContractError',
          at: 'Session.access_token',
        },
      ]);
    });

    it('logs the class but never the message of any other Error', async () => {
      getSession.mockRejectedValue(new TypeError('boom for my private query'));

      await expect(apiFetch('/v1/discovery/search?q=my%20private%20query')).rejects.toMatchObject({
        name: 'TypeError',
      });

      expect(logs.warnings).toContainEqual([
        '[api] request failed',
        {
          method: 'GET',
          path: '/v1/discovery/search',
          corr_id: expect.any(String),
          error: 'TypeError',
        },
      ]);
      expect(loggedText()).not.toContain('private');
    });

    it('logs the type of a thrown value that is not an Error at all', async () => {
      getSession.mockRejectedValue('the session store is unavailable');

      await expect(apiFetch('/v1/playlists')).rejects.toBe('the session store is unavailable');

      expect(logs.warnings).toContainEqual([
        '[api] request failed',
        {
          method: 'GET',
          path: '/v1/playlists',
          corr_id: expect.any(String),
          error: 'string',
        },
      ]);
    });
  });
});

describe('stale session', () => {
  function withSession(accessToken = 'tok-a') {
    getSession.mockResolvedValue({
      data: { session: { access_token: accessToken } },
      error: null,
    });
  }

  function whileTheRequestIsInFlight(sessionChange: () => void): void {
    duringRequest = sessionChange;
  }

  function switchAccounts(): void {
    runSignOutCleanups();
  }

  beforeEach(() => {
    clearSessionExpired();
    getSession.mockReset();
    __http.reset();
    recordLogs();
  });

  afterEach(() => {
    duringRequest = undefined;
  });

  describe('a 401 only expires the session whose credentials it was sent with', () => {
    it('a 401 that returns after a sign-out and a sign-in leaves the next user unblocked', async () => {
      withSession();
      __http.reply('GET /v1/library/tracks', { status: 401, json: { message: 'revoked' } });
      whileTheRequestIsInFlight(switchAccounts);

      await expect(apiFetch('/v1/library/tracks')).rejects.toMatchObject({ status: 401 });

      expect(getSessionExpired()).toBe(false);
    });

    it('a 401 for the pre-refresh token that returns after the same user refreshed leaves the session unblocked', async () => {
      withSession();
      __http.reply('GET /v1/library/tracks', { status: 401, json: { message: 'expired' } });
      whileTheRequestIsInFlight(renewSessionCredentials);

      await expect(apiFetch('/v1/library/tracks')).rejects.toMatchObject({ status: 401 });

      expect(getSessionExpired()).toBe(false);
    });

    it('a 401 for the credentials still in use expires the session', async () => {
      withSession();
      __http.reply('GET /v1/library/tracks', { status: 401, json: { message: 'revoked' } });

      await expect(apiFetch('/v1/library/tracks')).rejects.toMatchObject({ status: 401 });

      expect(getSessionExpired()).toBe(true);
    });

    it('a later 401 in the new session still expires it after a stale one was ignored', async () => {
      withSession();
      __http.reply('GET /v1/library/tracks', { status: 401, json: { message: 'revoked' } });
      whileTheRequestIsInFlight(switchAccounts);
      await expect(apiFetch('/v1/library/tracks')).rejects.toMatchObject({ status: 401 });
      duringRequest = undefined;

      await expect(apiFetch('/v1/library/tracks')).rejects.toMatchObject({ status: 401 });

      expect(getSessionExpired()).toBe(true);
    });
  });
});

describe('transport failures', () => {
  function withSession(accessToken = 'tok') {
    getSession.mockResolvedValue({
      data: { session: { access_token: accessToken } },
      error: null,
    });
  }

  beforeEach(() => {
    getSession.mockReset();
    withSession();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  describe('send(): a caller-supplied AbortController firing (component unmount mid-searchDiscovery)', () => {
    it('rethrows the caller abort untouched, not as a NetworkError', async () => {
      __http.hang('GET /v1/discovery/search');
      const controller = new AbortController();

      const pending = apiFetch('/v1/discovery/search', { signal: controller.signal });
      const caught = pending.catch((e: unknown) => e);
      await Promise.resolve();
      await Promise.resolve();
      await Promise.resolve();

      controller.abort();

      const error = await caught;
      expect(error).not.toBeInstanceOf(NetworkError);
      expect(instanceOrFail(error, Error).name).toBe('AbortError');
    });

    it('rethrows immediately when the caller signal was already aborted before the request even started (a stale page cancelled by type-ahead debounce)', async () => {
      __http.reply('GET /v1/discovery/search', { status: 200, json: {} });
      const controller = new AbortController();
      controller.abort();

      const error = await apiFetch('/v1/discovery/search', { signal: controller.signal }).catch(
        (e: unknown) => e,
      );

      expect(error).not.toBeInstanceOf(NetworkError);
      expect(instanceOrFail(error, Error).name).toBe('AbortError');
    });

    it('has no effect when the caller aborts after the request already completed and release() ran', async () => {
      __http.reply('GET /v1/discovery/search', { status: 200, json: {} });
      const controller = new AbortController();

      await apiFetch('/v1/discovery/search', { signal: controller.signal });

      expect(() => controller.abort()).not.toThrow();
    });
  });

  describe('send(): cancelled() is checked before expired() — the order is load-bearing', () => {
    it('reports the caller cancellation, not a timeout, even when the internal deadline timer also fires in the same tick', async () => {
      jest.useFakeTimers();
      __http.hang('GET /v1/discovery/search');
      const controller = new AbortController();

      const pending = apiFetch('/v1/discovery/search', { signal: controller.signal });
      const caught = pending.catch((e: unknown) => e);
      await Promise.resolve();
      await Promise.resolve();
      await Promise.resolve();

      jest.advanceTimersByTime(JUST_BEFORE_LOOKUP_DEADLINE_MS);
      controller.abort();
      jest.advanceTimersByTime(1);

      const error = await caught;
      expect(error).not.toMatchObject({ name: 'NetworkError', failure: 'timeout' });
      expect(instanceOrFail(error, Error).name).toBe('AbortError');
    });
  });

  describe('send(): deadline.expired() — no response within REQUEST_TIMEOUT_MS (15000ms)', () => {
    it('is still in flight at 14999ms, and only becomes NetworkError(timeout) at exactly 15000ms', async () => {
      jest.useFakeTimers();
      __http.hang('GET /v1/discovery/search');

      const pending = apiFetch('/v1/discovery/search');
      const caught = pending.catch((e: Error) => e);
      await Promise.resolve();
      await Promise.resolve();
      await Promise.resolve();

      jest.advanceTimersByTime(JUST_BEFORE_LOOKUP_DEADLINE_MS);
      let settled = false;
      caught.then(() => (settled = true));
      await Promise.resolve();
      await Promise.resolve();
      expect(settled).toBe(false);

      jest.advanceTimersByTime(1);
      await expect(caught).resolves.toMatchObject({ name: 'NetworkError', failure: 'timeout' });
    });
  });

  describe('send(): isAbort(cause) — an abort surfaced by the fetch implementation itself (e.g. iOS suspends the app and URLSession cancels the task)', () => {
    it('rethrows that residual AbortError untouched, when neither the deadline nor the caller triggered it', async () => {
      const residual = new Error('The operation was aborted');
      residual.name = 'AbortError';
      __http.fail('GET /v1/discovery/search', residual);

      await expect(apiFetch('/v1/discovery/search')).rejects.toBe(residual);
    });
  });

  describe('send(): a bare transport failure (DNS failure, airplane mode, connection refused)', () => {
    it('classifies it as NetworkError(transport)', async () => {
      __http.fail('GET /v1/discovery/search');

      await expect(apiFetch('/v1/discovery/search')).rejects.toMatchObject({
        name: 'NetworkError',
        failure: 'transport',
      });
    });
  });

  describe('deadline.release() runs on every send() failure branch, leaking no timer', () => {
    it('after a caller cancellation', async () => {
      jest.useFakeTimers();
      __http.hang('GET /v1/discovery/search');
      const controller = new AbortController();

      const caught = apiFetch('/v1/discovery/search', { signal: controller.signal }).catch(
        (e: unknown) => e,
      );
      await Promise.resolve();
      await Promise.resolve();
      await Promise.resolve();
      controller.abort();
      await caught;

      expect(jest.getTimerCount()).toBe(0);
    });

    it('after a deadline timeout', async () => {
      jest.useFakeTimers();
      __http.hang('GET /v1/discovery/search');

      const caught = apiFetch('/v1/discovery/search').catch((e: unknown) => e);
      await Promise.resolve();
      await Promise.resolve();
      await Promise.resolve();
      jest.advanceTimersByTime(LOOKUP_DEADLINE_MS);
      await caught;

      expect(jest.getTimerCount()).toBe(0);
    });

    it('after a residual AbortError from the fetch implementation', async () => {
      jest.useFakeTimers();
      const residual = new Error('aborted');
      residual.name = 'AbortError';
      __http.fail('GET /v1/discovery/search', residual);

      await apiFetch('/v1/discovery/search').catch(() => {});

      expect(jest.getTimerCount()).toBe(0);
    });

    it('after a bare transport failure', async () => {
      jest.useFakeTimers();
      __http.fail('GET /v1/discovery/search');

      await apiFetch('/v1/discovery/search').catch(() => {});

      expect(jest.getTimerCount()).toBe(0);
    });
  });
});

describe('NetworkError messages never carry the query string', () => {
  beforeEach(() => {
    recordLogs();
    withSession();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('names only the path when a request with ?q=secret times out', async () => {
    jest.useFakeTimers();
    __http.hang('GET /v1/discovery/search');

    const caught = apiFetch('/v1/discovery/search?q=secret').catch((error: unknown) => error);
    await Promise.resolve();
    await jest.advanceTimersByTimeAsync(LOOKUP_DEADLINE_MS);
    const error = await caught;

    expect(error).toMatchObject({ failure: 'timeout' });
    expect(instanceOrFail(error, Error).message).toContain('/v1/discovery/search');
    expect(instanceOrFail(error, Error).message).not.toContain('secret');
  });

  it('names only the path when a request with ?q=secret cannot reach the server', async () => {
    __http.fail('GET /v1/discovery/search');

    const error = await apiFetch('/v1/discovery/search?q=secret').catch((e: unknown) => e);

    expect(error).toMatchObject({ failure: 'transport' });
    expect(instanceOrFail(error, Error).message).toContain('/v1/discovery/search');
    expect(instanceOrFail(error, Error).message).not.toContain('secret');
  });

  it('names only the path in a non-2xx ApiError message', async () => {
    __http.reply('GET /v1/discovery/search', { status: 500 });

    const error = await apiFetch('/v1/discovery/search?q=secret').catch((e: unknown) => e);

    expect(instanceOrFail(error, Error).message).not.toContain('secret');
  });
});

describe('platform-dependent request headers', () => {
  beforeEach(() => {
    withSession();
    __http.reply('GET /v1/library/tracks', { status: 200, json: [] });
  });

  it.each(['ios', 'android'] as const)('sends both headers on %s', async (os) => {
    Platform.OS = os;

    await apiFetch('/v1/library/tracks');

    const { headers } = __http.last();
    expect(headers['ngrok-skip-browser-warning']).toBe('1');
    expect(headers['X-Correlation-ID']).toEqual(expect.any(String));
  });
});

const DEADLINE_MS = 15_000;
const LONGER_THAN_ANY_RETRY_BACKOFF_MS = 60_000;

describe('a failing call reaches the network exactly once', () => {
  beforeEach(() => {
    withSession();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it.each([
    ['a 503', () => __http.reply('GET /v1/library/tracks', { status: 503, json: {} })],
    ['a 500', () => __http.reply('GET /v1/library/tracks', { status: 500, json: {} })],
    ['a 429', () => __http.reply('GET /v1/library/tracks', { status: 429, json: {} })],
    ['a transport failure', () => __http.fail('GET /v1/library/tracks')],
    [
      'a truncated body',
      () => __http.reply('GET /v1/library/tracks', { status: 200, malformed: true }),
    ],
  ])(
    'sends one request for %s, and none after the retry backoff window',
    async (_label, arrange) => {
      jest.useFakeTimers();
      arrange();

      await apiFetch('/v1/library/tracks').catch(() => undefined);
      await jest.advanceTimersByTimeAsync(LONGER_THAN_ANY_RETRY_BACKOFF_MS);

      expect(__http.countFor('GET /v1/library/tracks')).toBe(1);
    },
  );

  it('sends one request for a call that times out, and none after', async () => {
    jest.useFakeTimers();
    __http.hang('GET /v1/library/tracks');

    const caught = apiFetch('/v1/library/tracks').catch((e: unknown) => e);
    await jest.advanceTimersByTimeAsync(DEADLINE_MS);
    await caught;
    await jest.advanceTimersByTimeAsync(LONGER_THAN_ANY_RETRY_BACKOFF_MS);

    expect(__http.countFor('GET /v1/library/tracks')).toBe(1);
  });
});

describe('a hung request is aborted at the deadline', () => {
  beforeEach(() => {
    withSession();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  it('leaves the in-flight request open until the 15000ms deadline, then aborts it', async () => {
    jest.useFakeTimers();
    __http.hang('GET /v1/library/tracks');

    const caught = apiFetch('/v1/library/tracks').catch((e: unknown) => e);
    await jest.advanceTimersByTimeAsync(DEADLINE_MS - 1);

    expect(__http.requests).toHaveLength(1);
    const { signal } = __http.last();
    expect(signal.aborted).toBe(false);

    await jest.advanceTimersByTimeAsync(1);

    expect(signal.aborted).toBe(true);
    await expect(caught).resolves.toMatchObject({ name: 'NetworkError', failure: 'timeout' });
  });
});

const DEV_VERSION_PATTERN = /^dev\//;

const SHORT_COMMIT_VERSION_PATTERN = /^0123456789ab\//;

function apiFetchBuiltFor(build: Build) {
  return createApiClient({
    baseUrl: TEST_API_BASE,
    random: steppingRandom(),
    auth: testApiAuth,
    expiry: testExpiry,
    fetch: fakeFetch,
    device: createDevice({ runtime: deviceExpoRuntime(), build }),
  }).apiFetch;
}

describe('telemetry headers', () => {
  beforeEach(() => {
    withSession();
    __http.reply('GET /v1/library/tracks', { status: 200, json: [] });
  });

  it('sends the platform and the build commit the app was built with', async () => {
    await apiFetchBuiltFor({ platform: 'android', commit: '0123456789abcdef' })(
      '/v1/library/tracks',
    );

    const { headers } = __http.last();
    expect(headers['X-Altune-Platform']).toBe('android');
    expect(headers['X-Altune-App-Version']).toMatch(SHORT_COMMIT_VERSION_PATTERN);
  });

  it('sends a dev-prefixed app version from a build with no commit', async () => {
    await apiFetchBuiltFor({ platform: 'android', commit: undefined })('/v1/library/tracks');

    expect(__http.last().headers['X-Altune-App-Version']).toMatch(DEV_VERSION_PATTERN);
  });

  it('never sends an analytics opt-out header', async () => {
    await apiFetch('/v1/library/tracks');

    expect(__http.last().headers).not.toHaveProperty('X-Altune-Analytics');
  });
});

describe('the NetworkError the apiClient throws', () => {
  beforeEach(() => {
    withSession();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  async function settle(promise: Promise<unknown>): Promise<unknown> {
    return promise.then(
      () => {
        throw new Error('expected apiFetch to reject');
      },
      (e: unknown) => e,
    );
  }

  describe('isNetworkError — the NetworkError the apiClient actually throws', () => {
    it('recognizes a NetworkError(transport) from an unreachable server, whose message names no keyword', async () => {
      __http.fail('GET /v1/library');

      const error = await settle(apiFetch('/v1/library'));

      expect(error).toBeInstanceOf(NetworkError);
      expect(instanceOrFail(error, Error).message).toBe('API /v1/library is unreachable');
      expect(isNetworkError(error)).toBe(true);
      expect(describeError(error).title).toBe('No connection');
    });

    it('recognizes a NetworkError(timeout) from a request past the deadline ("timed out", not "timeout")', async () => {
      jest.useFakeTimers();
      __http.hang('GET /v1/library');

      const caught = settle(apiFetch('/v1/library'));
      await Promise.resolve();
      await Promise.resolve();
      await Promise.resolve();
      jest.advanceTimersByTime(LOOKUP_DEADLINE_MS);
      const error = await caught;

      expect(error).toMatchObject({ name: 'NetworkError', failure: 'timeout' });
      expect(instanceOrFail(error, Error).message).toMatch(TIMEOUT_MESSAGE_PATTERN);
      expect(isNetworkError(error)).toBe(true);
    });

    it('recognizes a NetworkError(transport) when the session refresh cannot reach the auth server', async () => {
      const offline = new Error('Failed');
      offline.name = 'AuthRetryableFetchError';
      getSession.mockResolvedValue({ data: { session: null }, error: offline });

      const error = await settle(apiFetch('/v1/library'));

      expect(instanceOrFail(error, Error).message).toBe(
        'API /v1/library could not reach the auth server',
      );
      expect(isNetworkError(error)).toBe(true);
    });

    it.each([
      new NetworkError('transport', ''),
      new NetworkError('timeout', 'slow'),
      new NetworkError('transport', 'truncated response'),
    ])('classifies %p by its name, whatever its message says', (error) => {
      expect(isNetworkError(error)).toBe(true);
    });

    it('does not classify a non-Error object merely named NetworkError', () => {
      expect(isNetworkError({ name: 'NetworkError', message: 'x' })).toBe(false);
    });

    it('does not classify an Error with a different name and no transport wording', () => {
      const error = new Error('API /v1/library returned 500');
      error.name = 'ApiError';
      expect(isNetworkError(error)).toBe(false);
    });
  });
});
