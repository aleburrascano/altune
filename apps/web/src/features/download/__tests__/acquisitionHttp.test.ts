import { createHttpAcquisitionPort } from '@features/download';
import { READY_REPORT } from '@features/download/__tests__/connectedDownloads';
import { namedCases } from '@features/download/__tests__/sharedCases';
import type { AcquisitionPort } from '@features/download/ports/downloadPorts';
import type { ApiFetch } from '@shared/apiClient';
import { createApiClient, fieldsOf } from '@shared/apiClient';
import { ContractError, failureKindOf } from '@shared/failure';
import { problemFactory, runningDownloadFactory, trackStatusFactory } from '@testing/factories';
import { acceptedReply, jsonReply, scriptedFetch, textReply } from '@testing/scriptedFetch';
import { afterEach, describe, expect, it, vi } from 'vitest';

const ORIGIN = 'https://altune.test';
const OK = 200;
const TOO_MANY = 429;
const UNAVAILABLE = 503;
const BAD_GATEWAY = 502;
const API_TIMEOUT_MS = 15_000;

interface Logged {
  readonly message: string;
  readonly details: readonly unknown[];
}

function heardBy(port: AcquisitionPort, isOver: () => boolean) {
  return {
    retry: (trackId: string) => port.retry(trackId, isOver),
    status: (trackId: string) => port.status(trackId, isOver),
    running: () => port.running(),
  };
}

function loggingPortOver(fetch: ApiFetch) {
  const logged: Logged[] = [];
  const client = createApiClient(
    { baseUrl: ORIGIN },
    { fetch, accessToken: () => Promise.resolve('access-1'), newCorrelationId: () => 'corr-1' },
  );
  const log = {
    warn: (message: string, ...details: readonly unknown[]) => {
      logged.push({ message, details });
    },
  };
  const http = createHttpAcquisitionPort({ client, log });
  return {
    port: heardBy(http, () => false),
    portOfOneWhoLeft: heardBy(http, () => true),
    logged,
  };
}

function portOver(fetch: ApiFetch) {
  return loggingPortOver(fetch).port;
}

function silentFetch(_url: string, init?: RequestInit): Promise<Response> {
  return new Promise((_resolve, reject) => {
    init?.signal?.addEventListener('abort', () => {
      reject(new DOMException('aborted', 'AbortError'));
    });
  });
}

afterEach(() => {
  vi.useRealTimers();
});

describe('asking the server for the status of a song', () => {
  it('asks for the status of the track, also when its id holds a slash', async () => {
    const wire = scriptedFetch([jsonReply(OK, trackStatusFactory.build())]);

    await portOver(wire.fetch).status('track/1');

    expect(wire.requests[0]).toMatchObject({
      url: `${ORIGIN}/v1/tracks/track%2F1/status`,
      method: 'GET',
    });
  });

  it('reads a timing the server leaves out as not known', async () => {
    const wire = scriptedFetch([jsonReply(OK, trackStatusFactory.build())]);

    expect(await portOver(wire.fetch).status('track-1')).toMatchObject({
      status: 'ready',
      facts: { queueWaitMs: 11, selectMs: null, verifyMs: null, tagMs: null, updateTrackMs: null },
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

    expect(report).toEqual(READY_REPORT);
  });

  it('reads a track that is still on its way as pending', async () => {
    const body = trackStatusFactory.build({ acquisition_status: 'pending' });
    const wire = scriptedFetch([jsonReply(OK, body)]);

    expect(await portOver(wire.fetch).status('track-1')).toEqual({ status: 'pending' });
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
      attempt: null,
      reason: 'no_match_found',
      facts: null,
    });
  });

  it('reads a failed track as failed for an unknown reason when the server gives none', async () => {
    const body = trackStatusFactory.build({ acquisition_status: 'failed' });
    const bare = Object.fromEntries(
      Object.entries(body).filter(([key]) => key !== 'failure_reason'),
    );
    const wire = scriptedFetch([jsonReply(OK, bare)]);

    expect(await portOver(wire.fetch).status('track-1')).toMatchObject({
      status: 'failed',
      reason: 'unknown',
    });
  });

  it('reads a status it does not know as unknown', async () => {
    const odd = scriptedFetch([
      jsonReply(OK, { ...trackStatusFactory.build(), acquisition_status: 'paused' }),
    ]);

    expect(await portOver(odd.fetch).status('track-1')).toEqual({ status: 'unknown' });
  });

  it('rejects as timeout when the server never answers, so the song can be asked about again', async () => {
    vi.useFakeTimers();
    const answer = portOver(silentFetch)
      .status('track-1')
      .catch((error: unknown) => failureKindOf(error));

    await vi.advanceTimersByTimeAsync(API_TIMEOUT_MS);

    expect(await answer).toBe('timeout');
  });
});

describe('what a status answer means: the shared cases', () => {
  const shapes = [['name', 'answer', 'expect']];

  it.each(namedCases('signals.json', { key: 'statusCases', shapes }))('%s', async (_name, test) => {
    const body = { id: 'track-1', ...fieldsOf(test.answer, 'answer') };
    const wire = scriptedFetch([jsonReply(OK, body)]);

    const report = await portOver(wire.fetch).status('track-1');

    expect(report).toMatchObject(fieldsOf(test.expect, 'expect'));
  });

  it.each(['ready', 'failed'])('names the attempt that ended as %s', async (status) => {
    const body = { id: 'track-1', acquisition_status: status, attempt: 5 };
    const wire = scriptedFetch([jsonReply(OK, body)]);

    expect(await portOver(wire.fetch).status('track-1')).toMatchObject({ status, attempt: 5 });
  });
});

describe('asking the server which songs run', () => {
  it('reads each song with its names and its step, and a queued one as looking for a source', async () => {
    const running = runningDownloadFactory.build();
    const items = [
      running,
      { track_id: 'track-2', title: 'Second Wind', artist: 'Ada Artist' },
      { ...running, track_id: 'track-3', stage: 'polish' },
    ];
    const wire = scriptedFetch([jsonReply(OK, { items, has_more: true })]);

    const found = await portOver(wire.fetch).running();

    expect(wire.requests[0]).toMatchObject({ url: `${ORIGIN}/v1/downloads`, method: 'GET' });
    const names = { title: 'First Light', artist: 'Ada Artist' };
    expect(found.tracks).toEqual([
      { trackId: 'track-1', phase: 'downloading', names },
      { trackId: 'track-2', phase: 'finding', names: { ...names, title: 'Second Wind' } },
      { trackId: 'track-3', phase: 'finding', names },
    ]);
  });

  it.each([true, false])('says whether the server runs more than it lists: %s', async (hasMore) => {
    const wire = scriptedFetch([jsonReply(OK, { items: [], has_more: hasMore, total: 7 })]);

    expect(await portOver(wire.fetch).running()).toEqual({ tracks: [], hasMore, total: 7 });
  });

  it('reads the list of a server that does not send the total yet', async () => {
    const wire = scriptedFetch([jsonReply(OK, { items: [], has_more: true })]);

    expect(await portOver(wire.fetch).running()).toEqual({
      tracks: [],
      hasMore: true,
      total: null,
    });
  });

  it.each([
    ['is not a list', { has_more: false }],
    ['does not say whether there are more', { items: [] }],
  ])('rejects an answer that %s, instead of guessing', async (_what, body) => {
    const wire = scriptedFetch([jsonReply(OK, body)]);

    await expect(portOver(wire.fetch).running()).rejects.toBeInstanceOf(ContractError);
  });
});

describe('what is logged when a status or a retry goes wrong', () => {
  it('names the track, the code and the correlation id of a refused retry, once', async () => {
    const paused = problemFactory.build({ status: UNAVAILABLE, code: 'download.paused' });
    const reply = new Response(JSON.stringify(paused), {
      status: UNAVAILABLE,
      headers: { 'X-Correlation-ID': 'corr-9' },
    });
    const { port, logged } = loggingPortOver(scriptedFetch([reply]).fetch);

    await port.retry('track-7');

    expect(logged).toHaveLength(1);
    expect(logged[0]?.message).toContain('track-7');
    expect(logged[0]?.details).toMatchObject([
      { code: 'download.paused', correlationId: 'corr-9' },
    ]);
  });

  it('says once which status it does not know, however often it is asked', async () => {
    const odd = { ...trackStatusFactory.build(), acquisition_status: 'paused' };
    const replies = [jsonReply(OK, odd), jsonReply(OK, odd), jsonReply(OK, odd)];
    const wire = scriptedFetch(replies);
    const { port, logged } = loggingPortOver(wire.fetch);

    await port.status('track-7');
    await port.status('track-7');
    await port.status('track-8');

    expect(wire.requests).toHaveLength(replies.length);
    expect(logged).toHaveLength(1);
    expect(logged[0]?.message).toContain('track-7');
    expect(logged[0]?.details).toEqual(['paused']);
  });

  async function askedFor(statuses: readonly string[]): Promise<readonly unknown[]> {
    const replies = statuses.map((status) =>
      jsonReply(OK, { ...trackStatusFactory.build(), acquisition_status: status }),
    );
    const { port, logged } = loggingPortOver(scriptedFetch(replies).fetch);
    for (const status of statuses) await port.status(`track-${status}`);
    return logged.flatMap(({ details }) => details);
  }

  it('says each unknown status once when two of them take turns', async () => {
    expect(await askedFor(['paused', 'queued', 'paused', 'queued'])).toEqual(['paused', 'queued']);
  });

  it('remembers the last 16 unknown statuses and no more', async () => {
    const sixteen = Array.from({ length: 16 }, (_unused, index) => `odd-${String(index)}`);

    expect(await askedFor([...sixteen, 'odd-0'])).toEqual(sixteen);
    expect(await askedFor([...sixteen, 'one-more', 'odd-0'])).toEqual([
      ...sixteen,
      'one-more',
      'odd-0',
    ]);
  });

  it('still says an unknown status that came before for someone who had left', async () => {
    const odd = { ...trackStatusFactory.build(), acquisition_status: 'paused' };
    const replies = [jsonReply(OK, odd), jsonReply(OK, odd)];
    const { port, portOfOneWhoLeft, logged } = loggingPortOver(scriptedFetch(replies).fetch);

    expect(await portOfOneWhoLeft.status('track-7')).toEqual({ status: 'unknown' });
    expect(logged).toEqual([]);
    await port.status('track-8');

    expect(logged).toMatchObject([{ details: ['paused'] }]);
  });

  it('says nothing about a status it knows', async () => {
    const { port, logged } = loggingPortOver(
      scriptedFetch([jsonReply(OK, trackStatusFactory.build())]).fetch,
    );

    expect(await port.status('track-7')).toMatchObject({ status: 'ready' });

    expect(logged).toEqual([]);
  });
});

describe('asking the server to retry a song', () => {
  it('lets a bug through, unlogged, instead of calling it a refusal', async () => {
    const { port, logged } = loggingPortOver(() => Promise.reject(new ContractError('x', 'bug')));

    await expect(port.retry('track-1')).rejects.toBeInstanceOf(ContractError);

    expect(logged).toEqual([]);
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

  it('refuses with the wait in ms that the server sends in seconds, and names the refusal in the log', async () => {
    const cooling = problemFactory.build({ status: TOO_MANY, code: 'download.cooldown_active' });
    const reply = new Response(JSON.stringify(cooling), {
      status: TOO_MANY,
      headers: { 'Retry-After': '45' },
    });
    const { port, logged } = loggingPortOver(scriptedFetch([reply]).fetch);

    const outcome = await port.retry('track-1');

    expect(outcome).toEqual({
      kind: 'refused',
      refusal: { kind: 'cooling-down', waitMs: 45_000 },
    });
    expect(logged[0]?.message).toContain('(cooling-down)');
  });

  it('refuses as offline when the network is down', async () => {
    const wire = scriptedFetch([new TypeError('Failed to fetch')]);

    const outcome = await portOver(wire.fetch).retry('track-1');

    expect(outcome).toEqual({ kind: 'refused', refusal: 'offline' });
  });

  it('refuses as timeout when the server never answers', async () => {
    vi.useFakeTimers();

    const pending = portOver(silentFetch).retry('track-1');
    await vi.advanceTimersByTimeAsync(API_TIMEOUT_MS);

    expect(await pending).toEqual({ kind: 'refused', refusal: 'timeout' });
  });

  it('refuses as server when the error page is not JSON', async () => {
    const wire = scriptedFetch([textReply(BAD_GATEWAY, '<html>')]);

    const outcome = await portOver(wire.fetch).retry('track-1');

    expect(outcome).toEqual({ kind: 'refused', refusal: 'server' });
  });
});
