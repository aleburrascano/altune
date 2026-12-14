import { ApiError, ContractError, fail, ok, type Result } from '@shared/failure';
import {
  asBoolean,
  asNumber,
  asOptionalString,
  asRecord,
  asString,
  asStringArray,
  nullableNumber,
  nullableString,
  type QueueSourceRequestWire,
  type QueueSourceWire,
  type QueueStateCurrentTrack,
  type QueueStateResponse,
  type SaveQueueStateRequest,
} from '@shared/apiClient';
import type { WireComponents } from '@shared/wire';
import {
  type AcquisitionStatus,
  asTrackId,
  parseAcquisitionStatus,
  parsePlaylistId,
  parseTrackId,
  parseTrackIds,
} from '@shared/catalog';
import { warn } from '@shared/log';

import { QueueRejectedError } from '@features/playback/core/errors';
import type { QueueSource } from '@features/playback/core/queueTypes';
import type { LibraryTrack, QueueToSave, SavedQueue } from '@features/playback/core/savedQueue';

type LibraryWireTrack = Pick<
  WireComponents['schemas']['TrackDTO'],
  | 'id'
  | 'acquisition_status'
  | 'title'
  | 'artist'
  | 'artwork_url'
  | 'duration_seconds'
  | 'featured_artists'
>;

const HTTP_BAD_REQUEST = 400;
const HTTP_UNPROCESSABLE = 422;
const VALIDATION_STATUSES: ReadonlySet<number> = new Set([HTTP_BAD_REQUEST, HTTP_UNPROCESSABLE]);

function toWireSource(source: QueueSource | null): QueueSourceRequestWire | undefined {
  if (!source) return undefined;
  if (source.kind === 'playlist') {
    return { kind: 'playlist', playlist_id: source.playlistId, name: source.name };
  }
  if (source.kind === 'search') return { kind: 'search', query: source.query };
  return { kind: 'library' };
}

function fromWireSource(source: QueueSourceWire | null | undefined): QueueSource | null {
  if (!source) return null;
  switch (source.kind) {
    case 'playlist': {
      const parsed = parsePlaylistId(source.playlist_id);
      if (!parsed.ok) return dropMalformedPlaylistSource();
      return { kind: 'playlist', playlistId: parsed.value, name: source.name ?? '' };
    }
    case 'search':
      return { kind: 'search', query: source.query ?? '' };
    case 'library':
      return { kind: 'library' };
    default:
      return dropUnrecognizedSource(source);
  }
}

function dropMalformedPlaylistSource(): null {
  warn('[playback] ignored a playlist queue source with a malformed playlist id');
  return null;
}

function dropUnrecognizedSource(source: never): null {
  warn(`[playback] ignored a queue source with an unrecognized kind: ${JSON.stringify(source)}`);
  return null;
}

export function toSavedQueue(wire: QueueStateResponse): SavedQueue {
  const track = wire.current_track;
  const queue: SavedQueue = {
    trackIds: parseTrackIds(wire.track_ids),
    currentIndex: wire.current_index,
    positionMs: wire.position_ms,
    shuffled: wire.shuffled,
    repeatMode: wire.repeat_mode,
    source: fromWireSource(wire.source),
    naturalOrder: parseTrackIds(wire.natural_order),
  };
  if (track) {
    queue.currentTrack = {
      id: asTrackId(track.id),
      title: track.title,
      artist: track.artist,
      artworkUrl: track.artwork_url,
      durationSeconds: track.duration_seconds,
      acquisitionStatus: track.acquisition_status,
    };
  }
  return queue;
}

export function toLibraryTrack(t: LibraryWireTrack): LibraryTrack {
  return {
    id: t.id,
    acquisitionStatus: t.acquisition_status,
    playback: {
      source: { kind: 'library', trackId: asTrackId(t.id) },
      title: t.title,
      artist: t.artist,
      artworkUrl: t.artwork_url ?? null,
      durationSeconds: t.duration_seconds ?? undefined,
      featuredArtists: t.featured_artists?.map((a) => ({
        name: a.name,
        mbid: a.mbid ?? null,
        deezer_id: a.deezer_id ?? null,
      })),
    },
  };
}

export function queueRejection(err: unknown): QueueRejectedError | null {
  if (!(err instanceof ApiError)) return null;
  if (err.code === undefined || !VALIDATION_STATUSES.has(err.status)) return null;
  return new QueueRejectedError(err.code, { cause: err });
}

export function toWireQueue(queue: QueueToSave): SaveQueueStateRequest {
  const source = toWireSource(queue.source);
  return {
    track_ids: queue.trackIds,
    natural_order: queue.naturalOrder,
    current_index: queue.currentIndex,
    position_ms: queue.positionMs,
    shuffled: queue.shuffled,
    repeat_mode: queue.repeatMode,
    ...(source ? { source } : undefined),
  };
}

function asAcquisitionStatus(value: unknown, at: string): AcquisitionStatus {
  const status = parseAcquisitionStatus(asString(value, at));
  return status === 'pending' || status === 'ready' ? status : 'failed';
}

export type QueueStateParseResult = Result<QueueStateResponse, ContractError>;

function asIndex(value: unknown, at: string): number {
  const n = asNumber(value, at);
  if (!Number.isInteger(n) || n < 0) throw new ContractError(at, 'expected a non-negative integer');
  return n;
}

function parseSource(value: unknown, at: string): QueueSourceWire | undefined {
  if (value == null) return undefined;
  const r = asRecord(value, at);
  switch (r.kind) {
    case 'library':
      return { kind: 'library' };
    case 'playlist': {
      const name = asOptionalString(r.name, `${at}.name`);
      const playlist = {
        kind: 'playlist',
        playlist_id: asString(r.playlist_id, `${at}.playlist_id`),
      } as const;
      return name === undefined ? playlist : { ...playlist, name };
    }
    case 'search': {
      const query = asOptionalString(r.query, `${at}.query`);
      const search = { kind: 'search' } as const;
      return query === undefined ? search : { ...search, query };
    }
    default:
      warn(`[playback] dropped ${at}: an unrecognized kind`);
      return undefined;
  }
}

function safeId(value: unknown, at: string): string {
  const id = asString(value, at);
  if (!parseTrackId(id).ok) throw new ContractError(at, 'not a valid id shape');
  return id;
}

function safeIds(value: unknown, at: string): string[] {
  return asStringArray(value, at).map((id, index) => safeId(id, `${at}[${index}]`));
}

function parseCurrentTrack(value: unknown, at: string): QueueStateCurrentTrack {
  const r = asRecord(value, at);
  return {
    id: safeId(r.id, `${at}.id`),
    title: asString(r.title, `${at}.title`),
    artist: asString(r.artist, `${at}.artist`),
    artwork_url: nullableString(r.artwork_url, `${at}.artwork_url`),
    duration_seconds: nullableNumber(r.duration_seconds, `${at}.duration_seconds`),
    acquisition_status: asAcquisitionStatus(r.acquisition_status, `${at}.acquisition_status`),
  };
}

const REPEAT_MODES: readonly QueueStateResponse['repeat_mode'][] = ['off', 'all', 'one'];

function asRepeatMode(value: unknown, at: string): QueueStateResponse['repeat_mode'] {
  const text = asString(value, at);
  return REPEAT_MODES.find((mode) => mode === text) ?? 'off';
}

function buildQueueState(value: unknown, at: string): QueueStateResponse {
  const r = asRecord(value, at);
  const source = parseSource(r.source, `${at}.source`);
  return {
    track_ids: safeIds(r.track_ids, `${at}.track_ids`),
    current_index: asIndex(r.current_index, `${at}.current_index`),
    position_ms: asIndex(r.position_ms, `${at}.position_ms`),
    shuffled: asBoolean(r.shuffled, `${at}.shuffled`),
    repeat_mode: asRepeatMode(r.repeat_mode, `${at}.repeat_mode`),
    ...(source ? { source } : undefined),
    natural_order:
      r.natural_order == null
        ? Array.of<string>()
        : safeIds(r.natural_order, `${at}.natural_order`),
    ...(r.current_track != null
      ? { current_track: parseCurrentTrack(r.current_track, `${at}.current_track`) }
      : undefined),
  };
}

export function parseQueueState(value: unknown): QueueStateParseResult {
  try {
    return ok(buildQueueState(value, 'QueueStateResponse'));
  } catch (error) {
    if (error instanceof ContractError) return fail(error);
    throw error;
  }
}
