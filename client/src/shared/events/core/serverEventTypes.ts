import type { TrackId, WireTrackStatus } from '@shared/catalog';
import type { EventCache } from '@shared/events/core/eventCache';
import type { ServerEvent } from '@shared/events/core/sseFrames';

export const SERVER_EVENT_TYPES = [
  'resync',
  'track_added_to_library',
  'track_deleted',
  'track_acquisition_started',
  'track_acquisition_progress',
  'track_acquisition_completed',
  'track_acquisition_failed',
  'track_replace_failed',
  'track_added_to_playlist',
  'tracks_added_to_playlist',
  'track_removed_from_playlist',
  'tracks_removed_from_playlist',
  'playlist_created',
  'playlist_deleted',
  'playlist_renamed',
  'playlist_reordered',
] as const;

export type ServerEventType = (typeof SERVER_EVENT_TYPES)[number];

const KNOWN = new Set<string>(SERVER_EVENT_TYPES);

export function isServerEventType(value: string): value is ServerEventType {
  return KNOWN.has(value);
}

export interface DownloadEventMeta {
  title?: string | null;
  artist?: string | null;
  artworkUrl?: string | null;
}

export interface EventEffects {
  audioReplaced: (trackId: TrackId) => void;
  audioInvalidated: (trackId: TrackId) => void;
  isStaleStart: (trackId: TrackId) => boolean;
  statusReported: (trackId: TrackId, status: WireTrackStatus) => void;
  trackIdentified: (trackId: TrackId, identity: string | null) => void;
  trackForgotten: (trackId: TrackId) => void;
  downloadMetaKnown: (trackId: TrackId, meta: DownloadEventMeta) => void;
  downloadStarted: (trackId: TrackId, meta: DownloadEventMeta) => void;
  downloadProgressed: (trackId: TrackId, stage: string | null, meta: DownloadEventMeta) => void;
  downloadCompleted: (trackId: TrackId) => void;
  downloadFailed: (trackId: TrackId) => void;
}

export type ServerEventHandler = (cache: EventCache, event: ServerEvent) => void;

export type ServerEventHandlers<K extends ServerEventType> = Record<K, ServerEventHandler>;

export function asString(value: unknown): string | null {
  return typeof value === 'string' ? value : null;
}

export function asStringArray(value: unknown): string[] | null {
  return Array.isArray(value) ? value.filter((v): v is string => typeof v === 'string') : null;
}
