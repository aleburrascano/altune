import type { WireComponents } from '@shared/apiClient';
import type { TrackId, WireTrackStatus } from '@shared/catalog';
import type { EventCache } from '@shared/events/core/eventCache';
import type { ServerEvent } from '@shared/events/core/sseFrames';

export type ServerEventType = WireComponents['schemas']['StreamFrame']['event'];

const PUBLISHED: Record<ServerEventType, true> = {
  resync: true,
  track_added_to_library: true,
  track_deleted: true,
  track_acquisition_started: true,
  track_acquisition_progress: true,
  track_acquisition_completed: true,
  track_acquisition_failed: true,
  track_replace_failed: true,
  track_added_to_playlist: true,
  tracks_added_to_playlist: true,
  track_removed_from_playlist: true,
  tracks_removed_from_playlist: true,
  playlist_created: true,
  playlist_deleted: true,
  playlist_renamed: true,
  playlist_reordered: true,
};

export const SERVER_EVENT_TYPES = Object.keys(PUBLISHED) as readonly ServerEventType[];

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
