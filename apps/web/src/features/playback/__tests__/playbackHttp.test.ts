import { describe, expect, it } from 'vitest';
import { createApiClient } from '@shared/apiClient';
import { ContractError } from '@shared/failure';
import {
  createHttpAudioUrlsPort,
  createHttpQueueStatePort,
  createHttpTelemetryPort,
} from '@features/playback/adapters/http/playbackHttp';
import {
  audioUrlFactory,
  listTracksResponseFactory,
  queueStateFactory,
  resolveAudioUrlsFactory,
  trackDtoFactory,
} from '@testing/factories';
import { emptyReply, jsonReply, scriptedFetch } from '@testing/scriptedFetch';
import type { ScriptedReply } from '@testing/scriptedFetch';

const STATUS_OK = 200;
const BASE = 'https://api.example.com';
const NOW = Date.parse('2026-06-01T00:00:00Z');
const POSITION_MS = 61_000;

function wired(replies: readonly ScriptedReply[]) {
  const script = scriptedFetch(replies);
  const client = createApiClient(
    { baseUrl: BASE },
    { fetch: script.fetch, accessToken: () => Promise.resolve('tok') },
  );
  return {
    script,
    urls: createHttpAudioUrlsPort(client),
    queue: createHttpQueueStatePort(client),
    telemetry: createHttpTelemetryPort(client, () => NOW),
  };
}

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
        source: null,
      },
    });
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
  it('sends a play_start event tagged as the web client', async () => {
    const { script, telemetry } = wired([emptyReply()]);

    await telemetry.recordPlayStart({ cache_hit: true, url_prefetched: false });

    expect(script.requests[0]).toMatchObject({
      url: `${BASE}/v1/telemetry/events`,
      method: 'POST',
      headers: { 'x-altune-platform': 'web' },
      body: {
        type: 'play_start',
        payload: { cache_hit: true, url_prefetched: false },
        client_occurred_at: new Date(NOW).toISOString(),
      },
    });
  });
});
