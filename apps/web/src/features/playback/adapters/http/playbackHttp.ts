import type { LibraryPage } from '@features/playback/adapters/http/playbackDecode';
import {
  joinPages,
  parseAudioUrls,
  parseLibraryPage,
  parseLyrics,
  parseQueueState,
} from '@features/playback/adapters/http/playbackDecode';
import type {
  AudioRecoveryPort,
  AudioUrlsPort,
  LyricsPort,
  QueueStatePort,
  QueueToSave,
  SavedSource,
  TelemetryPort,
} from '@features/playback/ports/playbackPorts';
import { buildPlayStart } from '@generated/events.generated';
import type { components } from '@generated/wire.generated';
import type { ApiClient } from '@shared/apiClient';
import { route } from '@shared/apiClient';

const LIBRARY_PAGE_SIZE = 2000;
const MAX_LIBRARY_PAGES = 5;
const WEB_PLATFORM_HEADERS = { 'X-Altune-Platform': 'web' };

export function createHttpAudioFetch(
  client: ApiClient,
): (trackId: string, signal: AbortSignal) => Promise<Response> {
  return (trackId, signal) =>
    client.request({
      method: 'GET',
      path: route('/v1/tracks/{trackId}/audio', { trackId }),
      headers: { Accept: '*/*' },
      signal,
      deadline: 'caller',
    });
}

function wireSource(source: SavedSource | null): unknown {
  if (source === null) return undefined;
  switch (source.kind) {
    case 'library':
      return { kind: 'library' };
    case 'search':
      return { kind: 'search', query: source.query };
    case 'playlist':
      return { kind: 'playlist', playlist_id: source.playlistId, name: source.name };
  }
}

function wireQueue(queue: QueueToSave): unknown {
  return {
    track_ids: queue.trackIds,
    natural_order: queue.naturalOrder,
    current_index: queue.currentIndex,
    position_ms: queue.positionMs,
    shuffled: queue.shuffled,
    repeat_mode: queue.repeat,
    source: wireSource(queue.source),
  };
}

export function createHttpAudioUrlsPort(client: ApiClient): AudioUrlsPort {
  return {
    resolve: async (trackIds) =>
      parseAudioUrls(await client.send('POST', route('/v1/audio-urls'), { track_ids: trackIds })),
  };
}

export function createHttpAudioRecoveryPort(client: ApiClient): AudioRecoveryPort {
  return {
    recover: async (trackId) => {
      await client.send('POST', route('/v1/tracks/{trackId}/audio/recover', { trackId }));
    },
  };
}

export function createHttpLyricsPort(client: ApiClient): LyricsPort {
  return {
    get: async (request, signal) =>
      parseLyrics(
        await client.get(
          route('/v1/discovery/lyrics'),
          {
            kind: 'track',
            title: request.title,
            subtitle: request.artist.length > 0 ? request.artist : undefined,
          },
          signal,
        ),
      ),
  };
}

async function readPages(client: ApiClient, signal: AbortSignal | undefined) {
  const pages: LibraryPage[] = [];
  while (pages.length < MAX_LIBRARY_PAGES) {
    const offset = pages.length * LIBRARY_PAGE_SIZE;
    const page = parseLibraryPage(
      await client.get(route('/v1/tracks'), { limit: LIBRARY_PAGE_SIZE, offset }, signal),
    );
    pages.push(page);
    if (!page.hasMore) return joinPages(pages, false);
  }
  return joinPages(pages, true);
}

export function createHttpQueueStatePort(client: ApiClient): QueueStatePort {
  return {
    load: async (signal) =>
      parseQueueState(await client.get(route('/v1/playback/queue-state'), {}, signal)),
    save: async (queue) => {
      await client.send('PUT', route('/v1/playback/queue-state'), wireQueue(queue));
    },
    libraryTracks: (signal) => readPages(client, signal),
  };
}

export function createHttpTelemetryPort(
  client: ApiClient,
  now: () => number,
  newId: () => string,
): TelemetryPort {
  return {
    recordPlayStart: async (payload) => {
      const body: components['schemas']['ClientEventRequest'] = {
        ...buildPlayStart(payload),
        event_id: newId(),
        client_occurred_at: new Date(now()).toISOString(),
      };
      await client.send('POST', route('/v1/telemetry/events'), body, WEB_PLATFORM_HEADERS);
    },
  };
}
