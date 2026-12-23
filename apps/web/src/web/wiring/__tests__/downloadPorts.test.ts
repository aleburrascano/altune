import type { DownloadsService } from '@features/download';
import { libraryKeys } from '@features/library';
import { createApiClient } from '@shared/apiClient';
import { QueryClient } from '@tanstack/react-query';
import { sseText } from '@testing/downloadFakes';
import {
  acquisitionCompletedFrameFactory,
  acquisitionFailedFrameFactory,
} from '@testing/factories';
import type { ScriptedReply } from '@testing/scriptedFetch';
import { scriptedFetch, stalledBodyReply } from '@testing/scriptedFetch';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { createAppDownloads } from '@/web/wiring/downloadPorts';

const OK = 200;
const TOO_MANY = 429;
const REFRESH_MS = 300;
const WAIT_MS = 45_000;
const TWO_SECONDS_MS = 2_000;
const SAVED_SONG_LISTS = [
  ['library songs', libraryKeys.tracks({ by: 'all' }, '', 'recent')],
  ['a playlist', libraryKeys.playlist('playlist-1')],
  ['search results', ['search', 'results', 'light']],
  ['an album in search', ['search', 'detail', 'album-tracks', 'deezer', '1']],
  ['unreleased songs', ['search', 'unreleased', 'light']],
  ['saved songs in search', ['search', 'detail', 'library', '']],
] as const;

function oneFrame(text: string): ScriptedReply {
  const body = new ReadableStream<Uint8Array>({
    start: (controller) => {
      controller.enqueue(new TextEncoder().encode(text));
    },
  });
  return new Response(body, { status: OK });
}

function downloadsOver(queries: QueryClient, frame: ScriptedReply, ...later: ScriptedReply[]) {
  const running = stalledBodyReply(OK);
  const status = stalledBodyReply(OK);
  const client = createApiClient(
    { baseUrl: 'https://altune.test' },
    {
      fetch: scriptedFetch([frame, running, status, ...later]).fetch,
      accessToken: () => Promise.resolve('access-1'),
      newCorrelationId: () => 'corr-1',
    },
  );
  return createAppDownloads({ client, queries, telemetry: recordingTelemetry().telemetry });
}

function msLeft(downloads: DownloadsService): number | null {
  const { items, now } = downloads.getState();
  const error = items[0]?.error;
  if (error?.kind !== 'download' || error.refusal === null) return null;
  return typeof error.refusal === 'string' ? null : error.refusal.endsAt - now;
}

describe('the downloads the app wires', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });
  afterEach(() => {
    vi.useRealTimers();
  });

  it('reloads every list that marks saved songs when a download ends, wherever it is', async () => {
    const queries = new QueryClient();
    for (const [, key] of SAVED_SONG_LISTS) queries.setQueryData(key, []);
    const downloads = downloadsOver(
      queries,
      oneFrame(sseText(acquisitionCompletedFrameFactory.build())),
    );

    const leave = downloads.connect();
    await vi.advanceTimersByTimeAsync(REFRESH_MS);

    const stale = SAVED_SONG_LISTS.filter(
      ([, key]) => queries.getQueryState(key)?.isInvalidated === true,
    );
    expect(stale.map(([name]) => name)).toEqual([
      'library songs',
      'a playlist',
      'search results',
      'an album in search',
      'unreleased songs',
      'saved songs in search',
    ]);
    leave();
  });

  it('counts the wait of a refused retry down on the clock of the app', async () => {
    const failed = acquisitionFailedFrameFactory.build();
    const downloads = downloadsOver(
      new QueryClient(),
      oneFrame(sseText(failed)),
      new Response(null, { status: TOO_MANY, headers: { 'Retry-After': '45' } }),
    );
    const leave = downloads.connect();
    await vi.advanceTimersByTimeAsync(REFRESH_MS);
    expect(downloads.getState().items).toHaveLength(1);

    await downloads.retry(failed.data.track_id);
    expect(msLeft(downloads)).toBe(WAIT_MS);
    await vi.advanceTimersByTimeAsync(TWO_SECONDS_MS);

    expect(msLeft(downloads)).toBe(WAIT_MS - TWO_SECONDS_MS);
    leave();
  });
});
