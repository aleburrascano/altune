import { ContractError, fail, ok, type Result } from '@shared/failure';
import {
  asArray,
  asBoolean,
  asNumber,
  asRecord,
  asString,
  nullableNumber,
  nullableString,
} from '@shared/apiClient';
import { NO_PLAYLIST_ID, parsePlaylistId, parseTrackId } from '@shared/catalog';
import type {
  QueueSourceRequestWire,
  QueueSourceWire,
  QueueStateCurrentTrack,
  QueueStateResponse,
} from '@shared/apiClient';
import type { AcquisitionStatus } from '@shared/catalog';
import type { QueueSource, RepeatMode } from '@shared/playback';
import { warn } from '@shared/log';

export function toWireSource(source: QueueSource | null): QueueSourceRequestWire | null {
  if (!source) return null;
  if (source.kind === 'playlist') {
    return { kind: 'playlist', playlist_id: source.playlistId, name: source.name };
  }
  if (source.kind === 'search') return { kind: 'search', query: source.query };
  return { kind: 'library' };
}

export function fromWireSource(source: QueueSourceWire | null | undefined): QueueSource | null {
  if (!source) return null;
  switch (source.kind) {
    case 'playlist': {
      const parsed = parsePlaylistId(source.playlist_id);
      return {
        kind: 'playlist',
        playlistId: parsed.ok ? parsed.value : NO_PLAYLIST_ID,
        name: source.name ?? '',
      };
    }
    case 'search':
      return { kind: 'search', query: source.query ?? '' };
    case 'library':
      return { kind: 'library' };
    default:
      return dropUnrecognizedSource(source);
  }
}

function dropUnrecognizedSource(source: never): null {
  warn(`[playback] ignored a queue source with an unrecognized kind: ${JSON.stringify(source)}`);
  return null;
}

export function asRepeatMode(value: unknown): RepeatMode | null {
  return value === 'off' || value === 'all' || value === 'one' ? value : null;
}

function asAcquisitionStatus(value: unknown, at: string): AcquisitionStatus {
  const status = asString(value, at);
  return status === 'pending' || status === 'ready' ? status : 'failed';
}

export type QueueStateParseResult = Result<QueueStateResponse, ContractError>;

function asIndex(value: unknown, at: string): number {
  const n = asNumber(value, at);
  if (!Number.isInteger(n) || n < 0) throw new ContractError(at, 'expected a non-negative integer');
  return n;
}

function asStringArray(value: unknown, at: string): string[] {
  return asArray(value, at).map((item, i) => asString(item, `${at}[${i}]`));
}

function optionalString(value: unknown, at: string): string | undefined {
  return value === undefined ? undefined : asString(value, at);
}

function parseSource(value: unknown, at: string): QueueSourceWire | null {
  if (value == null) return null;
  const r = asRecord(value, at);
  switch (r.kind) {
    case 'library':
      return { kind: 'library' };
    case 'playlist': {
      const name = optionalString(r.name, `${at}.name`);
      const playlist = {
        kind: 'playlist',
        playlist_id: asString(r.playlist_id, `${at}.playlist_id`),
      } as const;
      return name === undefined ? playlist : { ...playlist, name };
    }
    case 'search': {
      const query = optionalString(r.query, `${at}.query`);
      const search = { kind: 'search' } as const;
      return query === undefined ? search : { ...search, query };
    }
    default:
      warn(`[playback] dropped ${at}: an unrecognized kind`);
      return null;
  }
}

function safeId(value: unknown, at: string): string {
  const id = asString(value, at);
  if (!parseTrackId(id).ok) throw new ContractError(at, 'not a valid id shape');
  return id;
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

function buildQueueState(value: unknown, at: string): QueueStateResponse {
  const r = asRecord(value, at);
  return {
    track_ids: asStringArray(r.track_ids, `${at}.track_ids`),
    current_index: asIndex(r.current_index, `${at}.current_index`),
    position_ms: asIndex(r.position_ms, `${at}.position_ms`),
    shuffled: asBoolean(r.shuffled, `${at}.shuffled`),
    repeat_mode: asString(r.repeat_mode, `${at}.repeat_mode`),
    source: parseSource(r.source, `${at}.source`),
    natural_order:
      r.natural_order == null ? [] : asStringArray(r.natural_order, `${at}.natural_order`),
    ...(r.current_track != null
      ? { current_track: parseCurrentTrack(r.current_track, `${at}.current_track`) }
      : {}),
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
