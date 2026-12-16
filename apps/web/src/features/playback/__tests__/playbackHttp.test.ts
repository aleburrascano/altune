import {
  createHttpAudioFetch,
  createHttpAudioRecoveryPort,
  createHttpAudioUrlsPort,
  createHttpLyricsPort,
  createHttpQueueStatePort,
  createHttpTelemetryPort,
} from '@features/playback/adapters/http/playbackHttp';
import { createApiClient } from '@shared/apiClient';
import { ApiError, ContractError, HTTP_UNAUTHORIZED, isAbort } from '@shared/failure';
import {
  audioUrlFactory,
  listTracksResponseFactory,
  lyricsFactory,
  queueStateFactory,
  resolveAudioUrlsFactory,
  syncedLineFactory,
  trackDtoFactory,
} from '@testing/factories';
import type { ScriptedReply } from '@testing/scriptedFetch';
import {
  acceptedReply,
  emptyReply,
  jsonReply,
  scriptedFetch,
  silentReply,
  textReply,
} from '@testing/scriptedFetch';
import { afterEach, describe, expect, it, vi } from 'vitest';

const STATUS_OK = 200;
const STATUS_NOT_FOUND = 404;
const BASE = 'https://api.example.com';
const NOW = Date.parse('2026-06-01T00:00:00Z');
const PLAY_START_EVENT_ID = '3f2b8c1e-9a4d-4e6f-b1c2-7d8e9f0a1b2c';
const POSITION_MS = 61_000;
const SECOND_LINE_MS = 5000;
const LINE_DURATION_MS = 2000;
const AN_HOUR_MS = 3_600_000;

afterEach(() => {
  vi.useRealTimers();
});

function wired(replies: readonly ScriptedReply[]) {
  const script = scriptedFetch(replies);
  const client = createApiClient(
    { baseUrl: BASE },
    {
      fetch: script.fetch,
      accessToken: () => Promise.resolve('tok'),
      newCorrelationId: () => 'corr-1',
    },
  );
  return {
    script,
    urls: createHttpAudioUrlsPort(client),
    queue: createHttpQueueStatePort(client),
    telemetry: createHttpTelemetryPort(
      client,
      () => NOW,
      () => PLAY_START_EVENT_ID,
    ),
    lyrics: createHttpLyricsPort(client),
  };
}

function audioFetchOver(replies: readonly ScriptedReply[], token: string | null) {
  const script = scriptedFetch(replies);
  const client = createApiClient(
    { baseUrl: BASE },
    {
      fetch: script.fetch,
      accessToken: () => Promise.resolve(token),
      newCorrelationId: () => 'corr-1',
    },
  );
  return { script, fetchAudio: createHttpAudioFetch(client) };
}

describe('the audio fetch', () => {
  it('asks for the track audio with the token and a correlation id', async () => {
    const { script, fetchAudio } = audioFetchOver([new Response('bytes')], 'tok');

    const reply = await fetchAudio('t 1', new AbortController().signal);

    expect(await reply.text()).toBe('bytes');
    expect(script.requests[0]?.url).toBe(`${BASE}/v1/tracks/t%201/audio`);
    expect(script.requests[0]?.headers).toMatchObject({
      authorization: 'Bearer tok',
      'x-correlation-id': 'corr-1',
    });
  });

  it('lets a slow file load past the 15 seconds other calls get, until the player stops it', async () => {
    vi.useFakeTimers();
    const { fetchAudio } = audioFetchOver([silentReply()], 'tok');
    const abort = new AbortController();
    const settled = vi.fn();
    fetchAudio('t1', abort.signal).catch(settled);

    await vi.advanceTimersByTimeAsync(AN_HOUR_MS);
    expect(settled).not.toHaveBeenCalled();
    abort.abort();
    await vi.advanceTimersByTimeAsync(0);

    expect(isAbort(settled.mock.calls[0]?.[0])).toBe(true);
  });

  it('hands back a refusal for the cache to judge', async () => {
    const { fetchAudio } = audioFetchOver([textReply(STATUS_NOT_FOUND, 'gone')], 'tok');

    const reply = await fetchAudio('t1', new AbortController().signal);

    expect(reply.status).toBe(STATUS_NOT_FOUND);
  });

  it('sends nothing when no one is signed in', async () => {
    const { script, fetchAudio } = audioFetchOver([], null);

    const failure = await fetchAudio('t1', new AbortController().signal).catch(
      (error: unknown) => error,
    );

    expect(failure).toBeInstanceOf(ApiError);
    expect(failure).toMatchObject({ status: HTTP_UNAUTHORIZED });
    expect(script.requests).toEqual([]);
  });
});

describe('the audio recovery port', () => {
  it('posts the recovery request for the track', async () => {
    const script = scriptedFetch([acceptedReply()]);
    const client = createApiClient(
      { baseUrl: BASE },
      {
        fetch: script.fetch,
        accessToken: () => Promise.resolve('tok'),
        newCorrelationId: () => 'corr-1',
      },
    );

    await createHttpAudioRecoveryPort(client).recover('t-1');

    expect(script.requests[0]).toMatchObject({
      url: `${BASE}/v1/tracks/t-1/audio/recover`,
      method: 'POST',
    });
  });

  it('rejects when the server refuses, so the caller can log it', async () => {
    const script = scriptedFetch([jsonReply(STATUS_NOT_FOUND, { detail: 'gone' })]);
    const client = createApiClient(
      { baseUrl: BASE },
      {
        fetch: script.fetch,
        accessToken: () => Promise.resolve('tok'),
        newCorrelationId: () => 'corr-1',
      },
    );

    await expect(createHttpAudioRecoveryPort(client).recover('t-1')).rejects.toThrow();
  });
});

describe('the audio url port', () => {
  it('asks for the urls of the tracks and reads when each expires', async () => {
    const { script, urls } = wired([
      jsonReply(
        STATUS_OK,
        resolveAudioUrlsFactory.build({ urls: [audioUrlFactory.build({ track_id: 't-1' })] }),
      ),
    ]);

    const batch = await urls.resolve(['t-1']);

    expect(script.requests[0]).toMatchObject({
      url: `${BASE}/v1/audio-urls`,
      method: 'POST',
      body: { track_ids: ['t-1'] },
    });
    expect(batch.urls).toEqual([
      {
        trackId: 't-1',
        url: 'https://audio.example.com/track-1.m4a',
        expiresAt: Date.parse('2030-01-01T01:00:00Z'),
        version: 'v1',
      },
    ]);
    expect(batch.prefetchEnabled).toBe(true);
  });

  it('refuses a url that is not http or https', async () => {
    const { urls } = wired([
      jsonReply(
        STATUS_OK,
        resolveAudioUrlsFactory.build({ urls: [audioUrlFactory.build({ url: 'javascript:x' })] }),
      ),
    ]);

    await expect(urls.resolve(['t-1'])).rejects.toBeInstanceOf(ContractError);
  });
});

describe('the queue state port', () => {
  it('reads a saved queue, and nothing when there is none', async () => {
    const { queue } = wired([
      jsonReply(
        STATUS_OK,
        queueStateFactory.build({
          track_ids: ['a', 'b'],
          natural_order: ['a', 'b'],
          current_index: 1,
          position_ms: POSITION_MS,
          repeat_mode: 'all',
        }),
      ),
      jsonReply(STATUS_OK, queueStateFactory.build({ track_ids: [], natural_order: [] })),
    ]);

    expect(await queue.load()).toMatchObject({
      trackIds: ['a', 'b'],
      currentIndex: 1,
      positionMs: POSITION_MS,
      repeat: 'all',
    });
    expect(await queue.load()).toBeNull();
  });

  it('reads where the queue is from and whether the current song cannot play', async () => {
    const { queue } = wired([
      jsonReply(
        STATUS_OK,
        queueStateFactory.build({
          track_ids: ['a'],
          natural_order: ['a'],
          source: { kind: 'playlist', playlist_id: 'p-1', name: 'Road trip' },
          current_track_unavailable: true,
        }),
      ),
      jsonReply(
        STATUS_OK,
        queueStateFactory.build({
          track_ids: ['a'],
          natural_order: ['a'],
          source: { kind: 'library' },
        }),
      ),
    ]);

    expect(await queue.load()).toMatchObject({
      source: { kind: 'playlist', playlistId: 'p-1', name: 'Road trip' },
      currentUnavailable: true,
    });
    expect(await queue.load()).toMatchObject({
      source: { kind: 'library' },
      currentUnavailable: false,
    });
  });

  it('saves the queue in the shape the server expects', async () => {
    const { script, queue } = wired([emptyReply()]);

    await queue.save({
      trackIds: ['a'],
      naturalOrder: ['a'],
      currentIndex: 0,
      positionMs: POSITION_MS,
      shuffled: true,
      repeat: 'one',
      source: null,
    });

    expect(script.requests[0]).toMatchObject({
      method: 'PUT',
      url: `${BASE}/v1/playback/queue-state`,
      body: {
        track_ids: ['a'],
        position_ms: POSITION_MS,
        shuffled: true,
        repeat_mode: 'one',
      },
    });
    expect(script.requests[0]?.body).not.toHaveProperty('source');
  });

  it('reads an absent or a null source as no source', async () => {
    const base = queueStateFactory.build({ track_ids: ['a'], natural_order: ['a'] });
    const { queue } = wired([
      jsonReply(STATUS_OK, { ...base, source: undefined }),
      jsonReply(STATUS_OK, { ...base, source: null }),
    ]);

    expect(await queue.load()).toMatchObject({ source: null });
    expect(await queue.load()).toMatchObject({ source: null });
  });

  it('lists the library tracks that can be played and says when the list was cut short', async () => {
    const { queue } = wired([
      jsonReply(
        STATUS_OK,
        listTracksResponseFactory.build({
          items: [
            trackDtoFactory.build({ id: 'ok' }),
            trackDtoFactory.build({ id: 'wait', acquisition_status: 'pending' }),
          ],
        }),
      ),
    ]);

    const page = await queue.libraryTracks();

    expect(page.tracks.map((track) => track.key)).toEqual(['ok']);
    expect(page.truncated).toBe(false);
  });
});

describe('the telemetry port', () => {
  it('sends a play_start event with an event id, tagged as the web client', async () => {
    const { script, telemetry } = wired([emptyReply()]);

    await telemetry.recordPlayStart({ cache_hit: true, url_prefetched: false });

    expect(script.requests[0]).toMatchObject({
      url: `${BASE}/v1/telemetry/events`,
      method: 'POST',
      headers: { 'x-altune-platform': 'web' },
      body: {
        type: 'play_start',
        event_id: PLAY_START_EVENT_ID,
        payload: { cache_hit: true, url_prefetched: false },
        client_occurred_at: new Date(NOW).toISOString(),
      },
    });
  });
});

describe('the lyrics port', () => {
  it('asks for the lyrics by title and artist and reads the lines, writers and copyright', async () => {
    const { script, lyrics } = wired([
      jsonReply(
        STATUS_OK,
        lyricsFactory.build({
          plain: 'one\ntwo',
          copyright: '(c) Example',
          writers: ['Ada'],
          synced_lines: [
            syncedLineFactory.build({ line: 'one', milliseconds: 1000 }),
            syncedLineFactory.build({ line: 'two', milliseconds: SECOND_LINE_MS }),
          ],
        }),
      ),
    ]);

    const found = await lyrics.get({ title: 'Song & Dance', artist: 'Ada Artist' });

    const url = new URL(script.requests[0]?.url ?? '');
    expect(url.pathname).toBe('/v1/discovery/lyrics');
    expect(Object.fromEntries(url.searchParams)).toEqual({
      kind: 'track',
      title: 'Song & Dance',
      subtitle: 'Ada Artist',
    });
    expect(found).toEqual({
      plain: 'one\ntwo',
      copyright: '(c) Example',
      writers: ['Ada'],
      syncedLines: [
        { line: 'one', milliseconds: 1000, durationMs: LINE_DURATION_MS },
        { line: 'two', milliseconds: SECOND_LINE_MS, durationMs: LINE_DURATION_MS },
      ],
      degraded: false,
    });
  });

  it('reads the degraded mark and each line duration', async () => {
    const { lyrics } = wired([
      jsonReply(
        STATUS_OK,
        lyricsFactory.build({
          degraded: true,
          synced_lines: [syncedLineFactory.build({ duration: LINE_DURATION_MS })],
        }),
      ),
    ]);

    const found = await lyrics.get({ title: 'Song', artist: 'Ada' });

    expect(found.degraded).toBe(true);
    expect(found.syncedLines[0]?.durationMs).toBe(LINE_DURATION_MS);
  });

  it('leaves out the artist when there is none', async () => {
    const { script, lyrics } = wired([jsonReply(STATUS_OK, lyricsFactory.build())]);

    await lyrics.get({ title: 'Song', artist: '' });

    expect(new URL(script.requests[0]?.url ?? '').searchParams.has('subtitle')).toBe(false);
  });

  it('reads missing lists as empty', async () => {
    const { lyrics } = wired([
      jsonReply(STATUS_OK, { plain: 'la', copyright: '', synced_lines: null, writers: null }),
    ]);

    const found = await lyrics.get({ title: 'Song', artist: 'Ada' });

    expect(found.syncedLines).toEqual([]);
    expect(found.writers).toEqual([]);
  });

  it('rejects an answer that is not lyrics', async () => {
    const { lyrics } = wired([jsonReply(STATUS_OK, { plain: 5 })]);

    await expect(lyrics.get({ title: 'Song', artist: 'Ada' })).rejects.toBeInstanceOf(
      ContractError,
    );
  });
});
