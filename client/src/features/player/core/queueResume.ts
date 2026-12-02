import type { LibraryTrack, SavedQueue, SavedQueueTrack } from '@features/player/core/savedQueue';
import { asTrackId, canPlay, type PlaybackTrack } from '@shared/catalog';
import type { QueueSource, QueueStoreAccess } from '@features/player/core/queueTypes';

import {
  recordQueueRebuildOutcome,
  type PlaybackHealth,
  type QueueRebuildRung,
} from '@features/player/core/playbackHealth';
import {
  currentOccurrence,
  currentTrackId,
  isSavedCurrentResumable,
  resolveResumeStartIndex,
  reconstructPlayOrder,
} from '@features/player/core/queueOrder';

function savedTrackToPlaybackTrack(t: SavedQueueTrack): PlaybackTrack {
  return {
    source: { kind: 'library', trackId: asTrackId(t.id) },
    title: t.title,
    artist: t.artist,
    artworkUrl: t.artworkUrl ?? null,
    durationSeconds: t.durationSeconds ?? undefined,
  };
}

export function showSavedTrackWhileRehydrating(
  queue: QueueStoreAccess,
  saved: SavedQueue,
): number | null {
  if (!saved.currentTrack || !canPlay(saved.currentTrack.acquisitionStatus)) return null;

  const current = savedTrackToPlaybackTrack(saved.currentTrack);
  queue.getState().loadQueue([current], 0, saved.source);
  queue.getState().setResumePosition(saved.positionMs);
  return queue.getState().generation;
}

export interface RungOutcome {
  rung: QueueRebuildRung;
  currentFound: boolean;
}

export function rebuildOnFirstWorkingRungReportingCurrent(
  health: PlaybackHealth,
  queue: QueueStoreAccess,
  saved: SavedQueue,
  trackMap: Map<string, LibraryTrack>,
  isReady: (id: string) => boolean,
  source: QueueSource | null,
): RungOutcome {
  const natural = attemptNaturalOrder(queue, saved, trackMap, isReady, source);
  const playOrder = natural ? null : attemptPlayOrderAlone(queue, saved, trackMap, source);
  return recordedOutcome(health, natural, playOrder);
}

function recordedRung(health: PlaybackHealth, rung: QueueRebuildRung): QueueRebuildRung {
  recordQueueRebuildOutcome(health, rung);
  return rung;
}

function recordedOutcome(
  health: PlaybackHealth,
  natural: Attempt | null,
  playOrder: Attempt | null,
): RungOutcome {
  const rung = natural ? 'natural' : playOrder ? 'play_order' : 'exhausted';
  const found = (natural ?? playOrder)?.currentFound ?? false;
  return { rung: recordedRung(health, rung), currentFound: found };
}

interface Attempt {
  currentFound: boolean;
}

function attemptNaturalOrder(
  queue: QueueStoreAccess,
  saved: SavedQueue,
  trackMap: Map<string, LibraryTrack>,
  isReady: (id: string) => boolean,
  source: QueueSource | null,
): Attempt | null {
  const rebuilt = reconstructNatural(saved, isReady);
  return rebuilt ? restoreNatural(queue, trackMap, source, rebuilt) : null;
}

type NaturalRebuild = ReturnType<typeof reconstructPlayOrder> & {
  naturalIds: string[];
  shuffled: boolean;
};

function reconstructNatural(
  saved: SavedQueue,
  isReady: (id: string) => boolean,
): NaturalRebuild | null {
  const naturalIds = saved.naturalOrder.filter(isReady);
  const playIds = saved.trackIds.filter(isReady);
  const rebuilt = reconstructPlayOrder(naturalIds, playIds, ...savedCurrent(saved));
  if (!naturalIds.length || !rebuilt.playOrder.length) return null;
  return { ...rebuilt, naturalIds, shuffled: saved.shuffled };
}

function savedCurrent(saved: SavedQueue): [string, number] {
  const { trackIds: ids, currentIndex: at } = saved;
  return [currentTrackId(ids, at), currentOccurrence(ids, at)];
}

function restoreNatural(
  queue: QueueStoreAccess,
  trackMap: Map<string, LibraryTrack>,
  source: QueueSource | null,
  { naturalIds, found, ...rebuilt }: NaturalRebuild,
): Attempt {
  const tracks = naturalIds
    .map((id) => trackMap.get(id))
    .filter((t): t is LibraryTrack => t !== undefined)
    .map((t) => t.playback);
  queue.getState().restoreQueue({ ...rebuilt, tracks, source });
  return { currentFound: found };
}

function attemptPlayOrderAlone(
  queue: QueueStoreAccess,
  saved: SavedQueue,
  trackMap: Map<string, LibraryTrack>,
  source: QueueSource | null,
): Attempt | null {
  const validTracks = playableTracks(saved, trackMap);
  if (!validTracks.length) return null;
  loadPlayOrder(queue, saved, validTracks, source);
  return { currentFound: isSavedCurrentResumable(...savedIdsAt(saved), validIds(validTracks)) };
}

function playableTracks(saved: SavedQueue, trackMap: Map<string, LibraryTrack>): LibraryTrack[] {
  return saved.trackIds
    .map((id) => trackMap.get(id))
    .filter((t): t is LibraryTrack => t != null && canPlay(t.acquisitionStatus));
}

function validIds(tracks: LibraryTrack[]): string[] {
  return tracks.map((t) => t.id);
}

function savedIdsAt(saved: SavedQueue): [string[], number] {
  return [saved.trackIds, saved.currentIndex];
}

function loadPlayOrder(
  queue: QueueStoreAccess,
  saved: SavedQueue,
  validTracks: LibraryTrack[],
  source: QueueSource | null,
): void {
  const startIdx = resolveResumeStartIndex(...savedIdsAt(saved), validIds(validTracks));
  queue.getState().loadQueue(
    validTracks.map((t) => t.playback),
    startIdx,
    source,
  );
  if (saved.shuffled) queue.getState().setShuffled(true);
}
