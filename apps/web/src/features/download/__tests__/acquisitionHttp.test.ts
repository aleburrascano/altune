import { createHttpAcquisitionPort } from '@features/download';
import type { RetryRefusal } from '@features/download/core/retry';
import type { ApiFetch } from '@shared/apiClient';
import { createApiClient } from '@shared/apiClient';
import { trackStatusFactory } from '@testing/factories';
import type { ScriptedReply } from '@testing/scriptedFetch';
import { acceptedReply, jsonReply, scriptedFetch } from '@testing/scriptedFetch';
import { afterEach, describe, expect, it, vi } from 'vitest';

const ORIGIN = 'https://altune.test';
const OK = 200;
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

describe('createHttpAcquisitionPort status', () => {
  it('gets the status of the track and reads the server timings', async () => {
    const wire = scriptedFetch([jsonReply(OK, trackStatusFactory.build())]);

    const report = await portOver(wire.fetch).status('track/1');

    expect(wire.requests[0]).toMatchObject({
      url: `${ORIGIN}/v1/tracks/track%2F1/status`,
      method: 'GET',
    });
    expect(report).toMatchObject({
      status: 'ready',
      failureReason: null,
      facts: { queueWaitMs: 11, searchMs: 12, selectMs: null, downloadMs: 14, storeMs: 17 },
    });
  });

  it('reads each of the eight server timings into its own field', async () => {
    const body = trackStatusFactory.build({
      server_facts: {
        completed_at: '2026-12-10T08:00:00Z',
        elapsed_ms: 9_000,
        queue_wait_ms: 11,
        search_ms: 12,
        select_ms: 13,
        download_ms: 14,
        verify_ms: 15,
        tag_ms: 16,
        store_ms: 17,
        update_track_ms: 18,
      },
    });
    const wire = scriptedFetch([jsonReply(OK, body)]);

    const report = await portOver(wire.fetch).status('track-1');

    expect(report.facts).toEqual({
      queueWaitMs: 11,
      searchMs: 12,
      selectMs: 13,
      downloadMs: 14,
      verifyMs: 15,
      tagMs: 16,
      storeMs: 17,
      updateTrackMs: 18,
    });
  });

  it('reads a failed track with its reason and no timings', async () => {
    const body = trackStatusFactory.build({
      acquisition_status: 'failed',
      failure_reason: 'no_match_found',
    });
    const bare = Object.fromEntries(Object.entries(body).filter(([key]) => key !== 'server_facts'));
    const wire = scriptedFetch([jsonReply(OK, bare)]);

    expect(await portOver(wire.fetch).status('track-1')).toEqual({
      status: 'failed',
      failureReason: 'no_match_found',
      facts: null,
    });
  });

  it('reads an unknown status as unknown, and throws when the server refuses', async () => {
    const odd = scriptedFetch([
      jsonReply(OK, { ...trackStatusFactory.build(), acquisition_status: 'paused' }),
    ]);
    const refused = scriptedFetch([problem(SERVER_ERROR)]);

    expect(await portOver(odd.fetch).status('track-1')).toMatchObject({ status: 'unknown' });
    await expect(portOver(refused.fetch).status('track-1')).rejects.toBeInstanceOf(Error);
  });
});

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
    [UNAVAILABLE, 'download.paused', 'paused'],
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
