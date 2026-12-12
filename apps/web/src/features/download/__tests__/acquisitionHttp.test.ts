import { createHttpAcquisitionPort } from '@features/download';
import type { RetryRefusal } from '@features/download/core/retry';
import type { ApiFetch } from '@shared/apiClient';
import { createApiClient } from '@shared/apiClient';
import type { ScriptedReply } from '@testing/scriptedFetch';
import { acceptedReply, jsonReply, scriptedFetch } from '@testing/scriptedFetch';
import { afterEach, describe, expect, it, vi } from 'vitest';

const ORIGIN = 'https://altune.test';
const CONFLICT = 409;
const TOO_MANY = 429;
const UNAVAILABLE = 503;
const NOT_FOUND = 404;
const UNAUTHORIZED = 401;
const SERVER_ERROR = 500;
const TEAPOT = 418;
const BAD_GATEWAY = 502;
const API_TIMEOUT_MS = 15_000;

function portOver(fetch: ApiFetch) {
  const client = createApiClient(
    { baseUrl: ORIGIN },
    { fetch, accessToken: () => Promise.resolve('access-1'), newCorrelationId: () => 'corr-1' },
  );
  return createHttpAcquisitionPort(client);
}

function silentFetch(_url: string, init?: RequestInit): Promise<Response> {
  return new Promise((_resolve, reject) => {
    init?.signal?.addEventListener('abort', () => {
      reject(new DOMException('aborted', 'AbortError'));
    });
  });
}

function problem(status: number, code?: string): ScriptedReply {
  return jsonReply(
    status,
    code === undefined ? { detail: 'refused' } : { detail: 'refused', code },
  );
}

describe('createHttpAcquisitionPort retry', () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it('posts the retry for the track and reports it started on 202', async () => {
    const wire = scriptedFetch([acceptedReply()]);

    const outcome = await portOver(wire.fetch).retry('track/1');

    expect(outcome).toEqual({ kind: 'started' });
    expect(wire.requests[0]).toMatchObject({
      url: `${ORIGIN}/v1/tracks/track%2F1/retry`,
      method: 'POST',
    });
  });

  it.each<[number, string | undefined, RetryRefusal]>([
    [CONFLICT, 'acquisition.job_in_flight', 'already-running'],
    [CONFLICT, 'download.job_in_flight', 'already-running'],
    [CONFLICT, 'acquisition.retry_not_failed', 'not-failed'],
    [CONFLICT, 'download.retry_not_failed', 'not-failed'],
    [TOO_MANY, 'acquisition.cooldown_active', 'cooling-down'],
    [TOO_MANY, 'download.cooldown_active', 'cooling-down'],
    [TOO_MANY, 'auth.throttled', 'rate-limited'],
    [TOO_MANY, undefined, 'rate-limited'],
    [UNAVAILABLE, 'acquisition.paused', 'paused'],
    [UNAVAILABLE, 'download.shutting_down', 'paused'],
    [UNAVAILABLE, 'auth.unavailable', 'unavailable'],
    [UNAVAILABLE, undefined, 'server'],
    [NOT_FOUND, undefined, 'not-found'],
    [UNAUTHORIZED, undefined, 'signed-out'],
    [SERVER_ERROR, undefined, 'server'],
    [TEAPOT, undefined, 'unknown'],
  ])('refuses on %i %s as %s and does not throw', async (status, code, refusal) => {
    const wire = scriptedFetch([problem(status, code)]);

    const outcome = await portOver(wire.fetch).retry('track-1');

    expect(outcome).toEqual({ kind: 'refused', refusal });
  });

  it('refuses as offline when the network is down', async () => {
    const wire = scriptedFetch([new TypeError('Failed to fetch')]);

    const outcome = await portOver(wire.fetch).retry('track-1');

    expect(outcome).toEqual({ kind: 'refused', refusal: 'offline' });
  });

  it('refuses as timeout when the server never answers, and can be asked again', async () => {
    vi.useFakeTimers();
    const port = portOver(silentFetch);

    const pending = port.retry('track-1');
    await vi.advanceTimersByTimeAsync(API_TIMEOUT_MS);

    expect(await pending).toEqual({ kind: 'refused', refusal: 'timeout' });
    const again = portOver(scriptedFetch([acceptedReply()]).fetch).retry('track-1');
    expect(await again).toEqual({ kind: 'started' });
  });

  it('refuses as unknown when the reply is garbage', async () => {
    const wire = scriptedFetch([new Response('<html>', { status: BAD_GATEWAY })]);

    const outcome = await portOver(wire.fetch).retry('track-1');

    expect(outcome.kind).toBe('refused');
  });
});
