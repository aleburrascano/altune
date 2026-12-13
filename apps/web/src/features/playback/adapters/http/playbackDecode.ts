import type { AudioUrl } from '@features/playback/core/audioUrls';
import type { Lyrics, SyncedLine } from '@features/playback/core/lyrics';
import type { RepeatMode } from '@features/playback/core/queue';
import type { QueueTrack } from '@features/playback/core/track';
import { libraryQueueTrack } from '@features/playback/core/track';
import type {
  AudioUrlBatch,
  LibraryTracks,
  SavedQueue,
  SavedSource,
} from '@features/playback/ports/playbackPorts';
import {
  fieldsOf,
  flagOf,
  flagOrNull,
  listOf,
  listOrNone,
  numberOf,
  numberOrNull,
  oneOf,
  textOf,
  textOrNull,
} from '@shared/apiClient';
import { ContractError } from '@shared/failure';
import { webUrlOrNull } from '@shared/ui';

const REPEAT_MODES: readonly RepeatMode[] = ['off', 'all', 'one'];
const PLAYABLE_STATUSES: readonly string[] = ['ready', 'unknown'];

function audioUrlOf(value: unknown, at: string): AudioUrl {
  const fields = fieldsOf(value, at);
  const url = webUrlOrNull(textOf(fields.url, `${at}.url`));
  const expiresAt = Date.parse(textOf(fields.expires_at, `${at}.expires_at`));
  if (url === null) throw new ContractError(`${at}.url`, 'expected an http or https url');
  if (Number.isNaN(expiresAt)) throw new ContractError(`${at}.expires_at`, 'expected a time');
  return {
    trackId: textOf(fields.track_id, `${at}.track_id`),
    url,
    expiresAt,
    version: textOf(fields.version, `${at}.version`),
  };
}

export function parseAudioUrls(value: unknown): AudioUrlBatch {
  const fields = fieldsOf(value, 'audio-urls');
  return {
    urls: listOf(fields.urls, 'audio-urls.urls', audioUrlOf),
    prefetchEnabled: flagOrNull(fields.prefetch_enabled, 'audio-urls.prefetch_enabled') ?? true,
  };
}

function trackOf(value: unknown, at: string): QueueTrack {
  const fields = fieldsOf(value, at);
  return libraryQueueTrack({
    trackId: textOf(fields.id, `${at}.id`),
    title: textOf(fields.title, `${at}.title`),
    artist: textOf(fields.artist, `${at}.artist`),
    artworkUrl: webUrlOrNull(textOrNull(fields.artwork_url, `${at}.artwork_url`)),
    durationSeconds: numberOrNull(fields.duration_seconds, `${at}.duration_seconds`),
  });
}

function isPlayable(value: unknown): boolean {
  const status = fieldsOf(value, 'track').acquisition_status;
  return typeof status === 'string' && PLAYABLE_STATUSES.includes(status);
}

export interface LibraryPage {
  readonly tracks: readonly QueueTrack[];
  readonly hasMore: boolean;
}

export function parseLibraryPage(value: unknown): LibraryPage {
  const fields = fieldsOf(value, 'tracks');
  const rows = listOf(fields.items, 'tracks.items', (row) => row);
  return {
    tracks: rows
      .filter(isPlayable)
      .map((row, index) => trackOf(row, `tracks.items[${String(index)}]`)),
    hasMore: flagOf(fields.has_more, 'tracks.has_more'),
  };
}

export function joinPages(pages: readonly LibraryPage[], truncated: boolean): LibraryTracks {
  return { tracks: pages.flatMap((page) => page.tracks), truncated };
}

function sourceOf(value: unknown): SavedSource | null {
  if (value === null || value === undefined) return null;
  const kind = fieldsOf(value, 'queue-state.source').kind;
  switch (kind) {
    case 'library':
      return { kind: 'library' };
    case 'search': {
      const fields = fieldsOf(value, 'queue-state.source');
      return { kind: 'search', query: textOrNull(fields.query, 'source.query') ?? '' };
    }
    case 'playlist': {
      const fields = fieldsOf(value, 'queue-state.source');
      return {
        kind: 'playlist',
        playlistId: textOf(fields.playlist_id, 'source.playlist_id'),
        name: textOrNull(fields.name, 'source.name') ?? '',
      };
    }
    default:
      return null;
  }
}

function currentTrackOf(value: unknown): QueueTrack | null {
  if (value === null || value === undefined) return null;
  if (!isPlayable(value)) return null;
  return trackOf(value, 'queue-state.current_track');
}

function syncedLineOf(value: unknown, at: string): SyncedLine {
  const fields = fieldsOf(value, at);
  return {
    line: textOf(fields.line, `${at}.line`),
    milliseconds: numberOf(fields.milliseconds, `${at}.milliseconds`),
    durationMs: numberOrNull(fields.duration, `${at}.duration`) ?? 0,
  };
}

export function parseLyrics(value: unknown): Lyrics {
  const fields = fieldsOf(value, 'lyrics');
  return {
    plain: textOf(fields.plain, 'lyrics.plain'),
    syncedLines: listOrNone(fields.synced_lines, 'lyrics.synced_lines', syncedLineOf),
    writers: listOrNone(fields.writers, 'lyrics.writers', textOf),
    copyright: textOf(fields.copyright, 'lyrics.copyright'),
    degraded: flagOrNull(fields.degraded, 'lyrics.degraded') ?? false,
  };
}

function idsOf(value: unknown, at: string): readonly string[] {
  return listOrNone(value, at, textOf);
}

export function parseQueueState(value: unknown): SavedQueue | null {
  const fields = fieldsOf(value, 'queue-state');
  const trackIds = idsOf(fields.track_ids, 'queue-state.track_ids');
  if (trackIds.length === 0) return null;
  return {
    trackIds,
    naturalOrder: idsOf(fields.natural_order, 'queue-state.natural_order'),
    currentIndex: numberOf(fields.current_index, 'queue-state.current_index'),
    positionMs: numberOf(fields.position_ms, 'queue-state.position_ms'),
    shuffled: flagOf(fields.shuffled, 'queue-state.shuffled'),
    repeat: oneOf(fields.repeat_mode, REPEAT_MODES, 'off'),
    source: sourceOf(fields.source),
    currentTrack: currentTrackOf(fields.current_track),
    currentUnavailable:
      flagOrNull(fields.current_track_unavailable, 'queue-state.current_track_unavailable') ??
      false,
  };
}
