import { parseTrackResponseLenient } from '@shared/apiClient';
import {
  acquisitionOf,
  trackIdentityKey,
  toFailed,
  toPending,
  toReady,
  toTrackStatus,
} from '@shared/catalog';
import type { TrackId, TrackResponse } from '@shared/catalog';
import type { JsonObject } from '@shared/files';
import { libraryKeys } from '@shared/query';

import type { EventCache } from '@shared/events/core/eventCache';
import {
  asString,
  type DownloadEventMeta,
  type EventEffects,
  type ServerEventHandlers,
} from '@shared/events/core/serverEventTypes';
import type { ServerEvent } from '@shared/events/core/sseFrames';
import { asTrackIdOrNull } from '@shared/events/shell/eventIds';
import { invalidateForEvent } from '@shared/events/shell/invalidateOnEvent';
import {
  getTrackFromCaches,
  removeTrackFromCaches,
  upsertTrackInCaches,
} from '@shared/events/shell/trackCachePatch';
import { scheduleTrackPatch, type TrackPatch } from '@shared/events/shell/trackPatchBatch';

type AcquisitionEventType =
  | 'track_added_to_library'
  | 'track_deleted'
  | 'track_acquisition_started'
  | 'track_acquisition_progress'
  | 'track_acquisition_completed'
  | 'track_acquisition_failed'
  | 'track_replace_failed';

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

function eventMeta(payload: JsonObject): DownloadEventMeta {
  return { title: nonEmpty(asString(payload.title)), artist: nonEmpty(asString(payload.artist)) };
}

function downloadMeta(cache: EventCache, trackId: TrackId, payload: JsonObject): DownloadEventMeta {
  const cached = getTrackFromCaches(cache, trackId);
  return cached ? trackMeta(cached) : eventMeta(payload);
}

function refetchTrackLists(cache: EventCache): void {
  void cache.invalidateQueries({ queryKey: libraryKeys.tracksPrefix });
  void cache.invalidateQueries({ queryKey: libraryKeys.featuringPrefix });
}

function addTrack(cache: EventCache, track: TrackResponse, effects: EventEffects): void {
  upsertTrackInCaches(cache, track);
  effects.statusReported(track.id, toTrackStatus(acquisitionOf(track)));
  effects.trackIdentified(track.id, trackIdentityKey(track.title, track.artist));
  effects.downloadMetaKnown(track.id, trackMeta(track));
}

function handleTrackAddedToLibrary(
  cache: EventCache,
  event: ServerEvent,
  effects: EventEffects,
): void {
  const parsed = parseAddedTrack(event.data);
  invalidateForEvent(cache, 'track_added_to_library');
  if (parsed.ok) addTrack(cache, parsed.value, effects);
  else refetchTrackLists(cache);
}

function handleTrackDeleted(cache: EventCache, event: ServerEvent, effects: EventEffects): void {
  const trackId = asTrackIdOrNull(event.data.track_id);
  if (trackId) {
    removeTrackFromCaches(cache, trackId);
    effects.trackForgotten(trackId);
  }
  invalidateForEvent(cache, 'track_deleted');
}

function handleTrackAcquisitionStarted(
  cache: EventCache,
  event: ServerEvent,
  effects: EventEffects,
): void {
  const trackId = asTrackIdOrNull(event.data.track_id);
  if (!trackId) return;
  if (effects.isStaleStart(trackId)) return;
  const pending = toPending();
  effects.downloadStarted(trackId, downloadMeta(cache, trackId, event.data));
  scheduleTrackPatch(cache, trackId, pending);
  effects.statusReported(trackId, toTrackStatus(pending));
}

function handleTrackAcquisitionProgress(
  cache: EventCache,
  event: ServerEvent,
  effects: EventEffects,
): void {
  const trackId = asTrackIdOrNull(event.data.track_id);
  if (trackId) {
    effects.downloadProgressed(
      trackId,
      asString(event.data.stage),
      downloadMeta(cache, trackId, event.data),
    );
  }
}

function readyPatch(audioRef: string | null): TrackPatch {
  const ready = toReady();
  return audioRef === null ? ready : { ...ready, audio_ref: audioRef };
}

function handleTrackAcquisitionCompleted(
  cache: EventCache,
  event: ServerEvent,
  effects: EventEffects,
): void {
  const trackId = asTrackIdOrNull(event.data.track_id);
  if (!trackId) return;
  scheduleTrackPatch(cache, trackId, readyPatch(asString(event.data.audio_ref)));
  effects.statusReported(trackId, toTrackStatus(toReady()));
  effects.downloadCompleted(trackId);
  effects.audioInvalidated(trackId);
  effects.audioReplaced(trackId);
}

function handleTrackReplaceFailed(
  cache: EventCache,
  event: ServerEvent,
  effects: EventEffects,
): void {
  const trackId = asTrackIdOrNull(event.data.track_id);
  if (!trackId) return;
  const ready = toReady();
  scheduleTrackPatch(cache, trackId, ready);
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
  cache: EventCache,
  event: ServerEvent,
  effects: EventEffects,
): void {
  const trackId = asTrackIdOrNull(event.data.track_id);
  if (!trackId) return;
  const failure = toFailed(asString(event.data.reason), asString(event.data.failure_message));
  const cachedMessage = getTrackFromCaches(cache, trackId)?.failure_message ?? null;
  scheduleTrackPatch(cache, trackId, failedPatch(failure, cachedMessage));
  effects.statusReported(trackId, toTrackStatus(failure));
  effects.downloadFailed(trackId);
}

export function acquisitionHandlers(
  effects: EventEffects,
): ServerEventHandlers<AcquisitionEventType> {
  return {
    track_added_to_library: (cache, event) => handleTrackAddedToLibrary(cache, event, effects),
    track_deleted: (cache, event) => handleTrackDeleted(cache, event, effects),
    track_acquisition_started: (cache, event) =>
      handleTrackAcquisitionStarted(cache, event, effects),
    track_acquisition_progress: (cache, event) =>
      handleTrackAcquisitionProgress(cache, event, effects),
    track_acquisition_completed: (cache, event) =>
      handleTrackAcquisitionCompleted(cache, event, effects),
    track_acquisition_failed: (cache, event) => handleTrackAcquisitionFailed(cache, event, effects),
    track_replace_failed: (cache, event) => handleTrackReplaceFailed(cache, event, effects),
  };
}
