import { parseTrackResponseLenient, textOrNull } from '@shared/apiClient';
import {
  acquisitionOf,
  trackIdentityKey,
  toFailed,
  toPending,
  toReady,
  toTrackStatus,
} from '@shared/catalog';
import type { TrackId, TrackResponse } from '@shared/catalog';
import { libraryKeys } from '@shared/query';

import type { EventCache } from '@shared/events/core/eventCache';
import type {
  DownloadEventMeta,
  EventEffects,
  ServerEventHandlers,
} from '@shared/events/core/serverEventTypes';
import type { ServerEvent } from '@shared/events/core/sseFrames';
import { asTrackIdOrNull } from '@shared/events/shell/eventIds';
import { invalidateForEvent } from '@shared/events/shell/invalidateOnEvent';
import type { TrackCache } from '@shared/events/shell/trackCachePatch';
import type { TrackPatch } from '@shared/events/shell/trackPatchBatch';

type AcquisitionEventType =
  | 'track_added_to_library'
  | 'track_deleted'
  | 'track_acquisition_started'
  | 'track_acquisition_progress'
  | 'track_acquisition_completed'
  | 'track_acquisition_failed'
  | 'track_replace_failed';

interface AcquisitionContext {
  readonly effects: EventEffects;
  readonly tracks: TrackCache;
}

function parseAddedTrack(eventData: Record<string, unknown>) {
  const payload =
    typeof eventData.id === 'string' ? eventData : { ...eventData, id: eventData.track_id };
  return parseTrackResponseLenient(payload);
}

function trackMeta(track: TrackResponse): DownloadEventMeta {
  return { title: track.title, artist: track.artist, artworkUrl: track.artwork_url };
}

function nonEmpty(text: string | null): string | null {
  return text === '' ? null : text;
}

function eventMeta(payload: Record<string, unknown>): DownloadEventMeta {
  return {
    title: nonEmpty(textOrNull(payload.title)),
    artist: nonEmpty(textOrNull(payload.artist)),
  };
}

function downloadMeta(
  { tracks }: AcquisitionContext,
  cache: EventCache,
  trackId: TrackId,
  payload: Record<string, unknown>,
): DownloadEventMeta {
  const cached = tracks.getTrackFromCaches(cache, trackId);
  return cached ? trackMeta(cached) : eventMeta(payload);
}

function refetchTrackLists(cache: EventCache): void {
  void cache.invalidateQueries({ queryKey: libraryKeys.tracksPrefix });
  void cache.invalidateQueries({ queryKey: libraryKeys.featuringPrefix });
}

function addTrack(ctx: AcquisitionContext, cache: EventCache, track: TrackResponse): void {
  const { effects, tracks } = ctx;
  tracks.upsertTrackInCaches(cache, track);
  effects.statusReported(track.id, toTrackStatus(acquisitionOf(track)));
  effects.trackIdentified(track.id, trackIdentityKey(track.title, track.artist));
  effects.downloadMetaKnown(track.id, trackMeta(track));
}

function handleTrackAddedToLibrary(
  ctx: AcquisitionContext,
  cache: EventCache,
  event: ServerEvent,
): void {
  const parsed = parseAddedTrack(event.data);
  invalidateForEvent(cache, 'track_added_to_library');
  if (parsed.ok) addTrack(ctx, cache, parsed.value);
  else refetchTrackLists(cache);
}

function handleTrackDeleted(
  { effects, tracks }: AcquisitionContext,
  cache: EventCache,
  event: ServerEvent,
): void {
  const trackId = asTrackIdOrNull(event.data.track_id);
  if (trackId) {
    tracks.removeTrackFromCaches(cache, trackId);
    effects.trackForgotten(trackId);
  }
  invalidateForEvent(cache, 'track_deleted');
}

function handleTrackAcquisitionStarted(
  ctx: AcquisitionContext,
  cache: EventCache,
  event: ServerEvent,
): void {
  const { effects, tracks } = ctx;
  const trackId = asTrackIdOrNull(event.data.track_id);
  if (!trackId) return;
  if (effects.isStaleStart(trackId)) return;
  const pending = toPending();
  effects.downloadStarted(trackId, downloadMeta(ctx, cache, trackId, event.data));
  tracks.scheduleTrackPatch(cache, trackId, pending);
  effects.statusReported(trackId, toTrackStatus(pending));
}

function handleTrackAcquisitionProgress(
  ctx: AcquisitionContext,
  cache: EventCache,
  event: ServerEvent,
): void {
  const trackId = asTrackIdOrNull(event.data.track_id);
  if (trackId) {
    ctx.effects.downloadProgressed(
      trackId,
      textOrNull(event.data.stage),
      downloadMeta(ctx, cache, trackId, event.data),
    );
  }
}

function readyPatch(audioRef: string | null): TrackPatch {
  const ready = toReady();
  return audioRef === null ? ready : { ...ready, audio_ref: audioRef };
}

function handleTrackAcquisitionCompleted(
  { effects, tracks }: AcquisitionContext,
  cache: EventCache,
  event: ServerEvent,
): void {
  const trackId = asTrackIdOrNull(event.data.track_id);
  if (!trackId) return;
  tracks.scheduleTrackPatch(cache, trackId, readyPatch(textOrNull(event.data.audio_ref)));
  effects.statusReported(trackId, toTrackStatus(toReady()));
  effects.downloadCompleted(trackId);
  effects.audioInvalidated(trackId);
  effects.audioReplaced(trackId);
}

function handleTrackReplaceFailed(
  { effects, tracks }: AcquisitionContext,
  cache: EventCache,
  event: ServerEvent,
): void {
  const trackId = asTrackIdOrNull(event.data.track_id);
  if (!trackId) return;
  const ready = toReady();
  tracks.scheduleTrackPatch(cache, trackId, ready);
  effects.statusReported(trackId, toTrackStatus(ready));
  effects.downloadFailed(trackId);
}

function failedPatch(
  failure: ReturnType<typeof toFailed>,
  cachedMessage: string | null,
): TrackPatch {
  return {
    ...toFailed(failure.failure_reason, failure.failure_message ?? cachedMessage),
    audio_ref: null,
  };
}

function handleTrackAcquisitionFailed(
  { effects, tracks }: AcquisitionContext,
  cache: EventCache,
  event: ServerEvent,
): void {
  const trackId = asTrackIdOrNull(event.data.track_id);
  if (!trackId) return;
  const failure = toFailed(textOrNull(event.data.reason), textOrNull(event.data.failure_message));
  const cachedMessage = tracks.getTrackFromCaches(cache, trackId)?.failure_message ?? null;
  tracks.scheduleTrackPatch(cache, trackId, failedPatch(failure, cachedMessage));
  effects.statusReported(trackId, toTrackStatus(failure));
  effects.downloadFailed(trackId);
}

export function acquisitionHandlers(
  effects: EventEffects,
  tracks: TrackCache,
): ServerEventHandlers<AcquisitionEventType> {
  const ctx: AcquisitionContext = { effects, tracks };
  return {
    track_added_to_library: (cache, event) => handleTrackAddedToLibrary(ctx, cache, event),
    track_deleted: (cache, event) => handleTrackDeleted(ctx, cache, event),
    track_acquisition_started: (cache, event) => handleTrackAcquisitionStarted(ctx, cache, event),
    track_acquisition_progress: (cache, event) => handleTrackAcquisitionProgress(ctx, cache, event),
    track_acquisition_completed: (cache, event) =>
      handleTrackAcquisitionCompleted(ctx, cache, event),
    track_acquisition_failed: (cache, event) => handleTrackAcquisitionFailed(ctx, cache, event),
    track_replace_failed: (cache, event) => handleTrackReplaceFailed(ctx, cache, event),
  };
}
