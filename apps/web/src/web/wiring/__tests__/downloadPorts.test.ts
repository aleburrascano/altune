import { libraryKeys } from '@features/library';
import { createApiClient } from '@shared/apiClient';
import { QueryClient } from '@tanstack/react-query';
import { sseText } from '@testing/downloadFakes';
import { acquisitionCompletedFrameFactory } from '@testing/factories';
import type { ScriptedReply } from '@testing/scriptedFetch';
import { scriptedFetch, stalledBodyReply } from '@testing/scriptedFetch';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { createAppDownloads } from '@/web/wiring/downloadPorts';

const OK = 200;
const REFRESH_MS = 300;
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

function downloadsOver(queries: QueryClient, frame: ScriptedReply) {
  const client = createApiClient(
    { baseUrl: 'https://altune.test' },
    {
      fetch: scriptedFetch([frame, stalledBodyReply(OK)]).fetch,
      accessToken: () => Promise.resolve('access-1'),
      newCorrelationId: () => 'corr-1',
    },
  );
  return createAppDownloads({ client, queries, telemetry: recordingTelemetry().telemetry });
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
});
