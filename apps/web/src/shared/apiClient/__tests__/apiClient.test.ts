import type { ApiClient } from '@shared/apiClient';
import { createApiClient } from '@shared/apiClient';
import {
  ApiError,
  ContractError,
  failureKindOf,
  HTTP_UNAUTHORIZED,
  isAbort,
  NetworkFailure,
} from '@shared/failure';
import type { ScriptedReply } from '@testing/scriptedFetch';
import {
  emptyReply,
  jsonReply,
  scriptedFetch,
  silentReply,
  textReply,
} from '@testing/scriptedFetch';
import { afterEach, describe, expect, it, vi } from 'vitest';

const STATUS_OK = 200;
const STATUS_BAD_REQUEST = 400;
const STATUS_SERVER_ERROR = 503;
const BASE = 'https://api.example.com';
const API_TIMEOUT_MS = 15_000;
const AN_HOUR_MS = 3_600_000;

afterEach(() => {
  vi.useRealTimers();
});

function clientOver(replies: readonly ScriptedReply[], token: string | null = 'tok-1') {
  const script = scriptedFetch(replies);
  const client: ApiClient = createApiClient(
    { baseUrl: BASE },
    {
      fetch: script.fetch,
      accessToken: () => Promise.resolve(token),
      newCorrelationId: () => 'minted-1',
    },
  );
  return { client, script };
}

describe('the correlation id of a call', () => {
  it('is minted for a read and a write that name none', async () => {
    const { client, script } = clientOver([emptyReply(), emptyReply()]);

    await client.get('/v1/x', {});
    await client.send('POST', '/v1/y');

    expect(script.requests.map((request) => request.headers['x-correlation-id'])).toEqual([
      'minted-1',
      'minted-1',
    ]);
  });

  it('is the one the caller gives, on a read and on a write', async () => {
    const { client, script } = clientOver([emptyReply(), emptyReply()]);

    await client.get('/v1/x', {}, undefined, 'journey-9');
    await client.send('PUT', '/v1/y', { a: 1 }, undefined, 'journey-9');

    expect(script.requests.map((request) => request.headers['x-correlation-id'])).toEqual([
      'journey-9',
      'journey-9',
    ]);
  });
});

describe('createApiClient', () => {
  it('sends the token and the query, and returns the decoded reply', async () => {
    const { client, script } = clientOver([jsonReply(STATUS_OK, { ok: true })]);

    const reply = await client.get('/v1/x', { q: 'a b', skip: undefined, limit: 5 });

    expect(reply).toEqual({ ok: true });
    expect(script.requests[0]?.url).toBe(`${BASE}/v1/x?q=a+b&limit=5`);
    expect(script.requests[0]?.headers.authorization).toBe('Bearer tok-1');
  });

  it('sends a JSON body and answers null for an empty reply', async () => {
    const { client, script } = clientOver([emptyReply()]);

    const reply = await client.send('PUT', '/v1/y', { a: 1 });

    expect(reply).toBeNull();
    expect(script.requests[0]).toMatchObject({ method: 'PUT', body: { a: 1 } });
    expect(script.requests[0]?.headers['content-type']).toBe('application/json');
  });

  it('sends a PATCH with extra headers beside the token and the content type', async () => {
    const { client, script } = clientOver([jsonReply(STATUS_OK, { ok: true })]);

    await client.send('PATCH', '/v1/z', { name: 'n' }, { 'Idempotency-Key': 'key-1' });

    expect(script.requests[0]).toMatchObject({ method: 'PATCH', body: { name: 'n' } });
    expect(script.requests[0]?.headers['idempotency-key']).toBe('key-1');
    expect(script.requests[0]?.headers['content-type']).toBe('application/json');
    expect(script.requests[0]?.headers.authorization).toBe('Bearer tok-1');
  });

  it('sends a header on a call with no body', async () => {
    const { client, script } = clientOver([emptyReply()]);

    await client.send('POST', '/v1/q', undefined, { 'Idempotency-Key': 'key-2' });

    expect(script.requests[0]?.headers['idempotency-key']).toBe('key-2');
  });

  it('refuses before sending anything when nobody is signed in', async () => {
    const { client, script } = clientOver([], null);

    await expect(client.get('/v1/x', {})).rejects.toBeInstanceOf(ApiError);
    expect(script.requests).toHaveLength(0);
  });

  it('turns a problem reply into an ApiError with its code and kind', async () => {
    const { client } = clientOver([
      jsonReply(STATUS_BAD_REQUEST, { code: 'discovery.q_required', detail: 'q is required' }),
    ]);

    const failure = await client.get('/v1/x', {}).catch((error: unknown) => error);

    expect(failure).toBeInstanceOf(ApiError);
    expect(failure).toMatchObject({ status: STATUS_BAD_REQUEST, code: 'discovery.q_required' });
    expect(failureKindOf(failure)).toBe('rejected');
  });

  it('keeps the title of a problem reply on the ApiError', async () => {
    const { client } = clientOver([
      jsonReply(STATUS_BAD_REQUEST, { code: 'discovery.q_required', title: 'Bad query' }),
    ]);

    const failure = await client.get('/v1/x', {}).catch((error: unknown) => error);

    expect(failure).toMatchObject({ title: 'Bad query' });
  });

  it('carries the correlation id of a refused reply, whether or not its body is readable', async () => {
    const stamped = { headers: { 'X-Correlation-ID': 'c0ffee01' } };
    const { client } = clientOver([
      new Response(JSON.stringify({ detail: 'nope' }), { status: STATUS_BAD_REQUEST, ...stamped }),
      new Response('oops', { status: STATUS_SERVER_ERROR, ...stamped }),
      textReply(STATUS_SERVER_ERROR, 'oops'),
    ]);

    const readable = await client.get('/v1/x', {}).catch((error: unknown) => error);
    const unreadable = await client.get('/v1/x', {}).catch((error: unknown) => error);
    const unstamped = await client.get('/v1/x', {}).catch((error: unknown) => error);

    expect(readable).toMatchObject({ correlationId: 'c0ffee01' });
    expect(unreadable).toMatchObject({ correlationId: 'c0ffee01' });
    expect(unstamped).toMatchObject({ correlationId: undefined });
  });

  it('carries the wait of a refused reply in ms, whether or not its body is readable', async () => {
    const waiting = { status: STATUS_SERVER_ERROR, headers: { 'Retry-After': '45' } };
    const { client } = clientOver([
      new Response(JSON.stringify({ detail: 'later' }), waiting),
      new Response('oops', waiting),
      textReply(STATUS_SERVER_ERROR, 'oops'),
    ]);

    const readable = await client.get('/v1/x', {}).catch((error: unknown) => error);
    const unreadable = await client.get('/v1/x', {}).catch((error: unknown) => error);
    const without = await client.get('/v1/x', {}).catch((error: unknown) => error);

    expect(readable).toMatchObject({ waitMs: 45_000 });
    expect(unreadable).toMatchObject({ waitMs: 45_000 });
    expect(without).toMatchObject({ waitMs: undefined });
  });

  it('classifies an unreadable error body by its status', async () => {
    const { client } = clientOver([textReply(STATUS_SERVER_ERROR, 'oops')]);

    const failure = await client.get('/v1/x', {}).catch((error: unknown) => error);

    expect(failureKindOf(failure)).toBe('server');
  });

  it('reports a reply that is not JSON as a contract error', async () => {
    const { client } = clientOver([textReply(STATUS_OK, 'not json')]);

    await expect(client.get('/v1/x', {})).rejects.toBeInstanceOf(ContractError);
  });

  it('reports no network as offline', async () => {
    const { client } = clientOver([new Error('down')]);

    const failure = await client.get('/v1/x', {}).catch((error: unknown) => error);

    expect(failure).toBeInstanceOf(NetworkFailure);
    expect(failureKindOf(failure)).toBe('offline');
  });

  it('passes the caller abort through untouched', async () => {
    const abort = new AbortController();
    abort.abort();
    const { client } = clientOver([Object.assign(new Error('stop'), { name: 'AbortError' })]);

    const failure = await client.get('/v1/x', {}, abort.signal).catch((error: unknown) => error);

    expect(isAbort(failure)).toBe(true);
  });
});

describe('how long a call may run', () => {
  it('ends a bounded call as a timeout at 15 seconds, and not before', async () => {
    vi.useFakeTimers();
    const { client } = clientOver([silentReply()]);
    const settled = vi.fn();
    client.call({ method: 'GET', path: '/v1/x' }).catch(settled);

    await vi.advanceTimersByTimeAsync(API_TIMEOUT_MS - 1);
    expect(settled).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(1);

    expect(settled).toHaveBeenCalledWith(expect.any(NetworkFailure));
    expect(failureKindOf(settled.mock.calls[0]?.[0])).toBe('timeout');
  });

  it('lets a raw request run until its caller stops it', async () => {
    vi.useFakeTimers();
    const { client } = clientOver([silentReply()]);
    const abort = new AbortController();
    const settled = vi.fn();
    client.request({ method: 'GET', path: '/v1/x', signal: abort.signal }).catch(settled);

    await vi.advanceTimersByTimeAsync(AN_HOUR_MS);
    expect(settled).not.toHaveBeenCalled();
    abort.abort();
    await vi.advanceTimersByTimeAsync(0);

    expect(isAbort(settled.mock.calls[0]?.[0])).toBe(true);
  });
});

describe('a call that names its own headers and access', () => {
  it('sends an open call with no token, even with no session', async () => {
    const { client, script } = clientOver([emptyReply()], null);

    await client.call({ method: 'POST', path: '/v1/public/x', body: '{}', access: 'open' });

    expect(script.requests[0]?.headers.authorization).toBeUndefined();
    expect(script.requests[0]?.headers['x-correlation-id']).toBe('minted-1');
  });

  it('throws the refusal, unlike a raw request', async () => {
    const { client } = clientOver([textReply(STATUS_SERVER_ERROR, 'down')]);

    await expect(client.call({ method: 'GET', path: '/v1/x' })).rejects.toMatchObject({
      status: STATUS_SERVER_ERROR,
    });
  });
});

describe('a raw request', () => {
  const { signal } = new AbortController();

  it('hands back a refused reply instead of throwing, so the caller reads its headers', async () => {
    const { client } = clientOver([textReply(STATUS_SERVER_ERROR, 'down')]);

    const reply = await client.request({ method: 'GET', path: '/v1/events', signal });

    expect(reply.status).toBe(STATUS_SERVER_ERROR);
  });

  it('carries the token and a correlation id, and lets the caller name what it accepts', async () => {
    const { client, script } = clientOver([emptyReply()]);

    await client.request({
      method: 'GET',
      path: '/v1/events',
      headers: { Accept: 'text/event-stream' },
      signal,
    });

    expect(script.requests[0]?.headers).toMatchObject({
      authorization: 'Bearer tok-1',
      accept: 'text/event-stream',
      'x-correlation-id': 'minted-1',
    });
  });

  it('never lets a caller header replace the token', async () => {
    const { client, script } = clientOver([emptyReply()]);

    await client.request({
      method: 'GET',
      path: '/v1/x',
      headers: { Authorization: 'Bearer forged' },
      signal,
    });

    expect(script.requests[0]?.headers.authorization).toBe('Bearer tok-1');
  });

  it('refuses a signed-in request with no session before anything leaves the page', async () => {
    const { client, script } = clientOver([], null);

    const failure = await client
      .request({ method: 'GET', path: '/v1/x', signal })
      .catch((error: unknown) => error);

    expect(failure).toMatchObject({ status: HTTP_UNAUTHORIZED });
    expect(script.requests).toEqual([]);
  });
});
