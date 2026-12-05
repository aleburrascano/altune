import type { LibraryTrack, SavedQueue, SavedQueueTrack } from '@features/playback/core/savedQueue';
import { asTrackId, canPlay, type PlaybackTrack } from '@shared/catalog';
import type {
  PlayerRestoreOptions,
  QueueSource,
  RepeatMode,
} from '@features/playback/core/queueTypes';

import {
  recordQueueRebuildOutcome,
  type PlaybackHealth,
  type QueueRebuildRung,
} from '@features/playback/core/playbackHealth';
import {
  currentOccurrence,
  currentTrackId,
  isSavedCurrentResumable,
  resolveResumeStartIndex,
  reconstructPlayOrder,
} from '@features/playback/core/savedQueueOrder';

function savedTrackToPlaybackTrack(t: SavedQueueTrack): PlaybackTrack {
  return {
    source: { kind: 'library', trackId: asTrackId(t.id) },
    title: t.title,
    artist: t.artist,
    artworkUrl: t.artworkUrl ?? null,
    durationSeconds: t.durationSeconds ?? undefined,
  };
}

export type QueueStep =
  | {
      readonly kind: 'load';
      readonly tracks: readonly PlaybackTrack[];
      readonly startIndex: number;
      readonly source: QueueSource | null;
    }
  | { readonly kind: 'restore'; readonly options: PlayerRestoreOptions }
  | { readonly kind: 'resumePosition'; readonly positionMs: number }
  | { readonly kind: 'shuffled' }
  | { readonly kind: 'repeatMode'; readonly mode: RepeatMode }
  | { readonly kind: 'clear' };

export type QueuePlan = readonly QueueStep[];

export const NO_STEPS: QueuePlan = [];

export function planSavedTrackWhileRehydrating(saved: SavedQueue): QueuePlan | null {
  if (!saved.currentTrack || !canPlay(saved.currentTrack.acquisitionStatus)) return null;

  return [
    {
      kind: 'load',
      tracks: [savedTrackToPlaybackTrack(saved.currentTrack)],
      startIndex: 0,
      source: saved.source,
    },
    { kind: 'resumePosition', positionMs: saved.positionMs },
  ];
}

export interface RungOutcome {
  rung: QueueRebuildRung;
  currentFound: boolean;
  plan: QueuePlan;
}

export function planFirstWorkingRungReportingCurrent(
  health: PlaybackHealth,
  saved: SavedQueue,
  trackMap: Map<string, LibraryTrack>,
  isReady: (id: string) => boolean,
  source: QueueSource | null,
): RungOutcome {
  const natural = attemptNaturalOrder(saved, trackMap, isReady, source);
  const playOrder = natural ? null : attemptPlayOrderAlone(saved, trackMap, source);
  return recordedOutcome(health, natural, playOrder);
}

function recordedRung(health: PlaybackHealth, rung: QueueRebuildRung): QueueRebuildRung {
  recordQueueRebuildOutcome(health, rung);
  return rung;
}

function rungOf(natural: Attempt | null, playOrder: Attempt | null): QueueRebuildRung {
  if (natural) return 'natural';
  if (playOrder) return 'play_order';
  return 'exhausted';
}

function recordedOutcome(
  health: PlaybackHealth,
  natural: Attempt | null,
  playOrder: Attempt | null,
): RungOutcome {
  const rung = rungOf(natural, playOrder);
  const chosen = natural ?? playOrder;
  const recorded = recordedRung(health, rung);
  if (chosen === null) return { rung: recorded, currentFound: false, plan: NO_STEPS };
  return { rung: recorded, currentFound: chosen.currentFound, plan: chosen.plan };
}

interface Attempt {
  currentFound: boolean;
  plan: QueuePlan;
}

function attemptNaturalOrder(
  saved: SavedQueue,
  trackMap: Map<string, LibraryTrack>,
  isReady: (id: string) => boolean,
  source: QueueSource | null,
): Attempt | null {
  const rebuilt = reconstructNatural(saved, isReady);
  return rebuilt ? restoreNatural(trackMap, source, rebuilt) : null;
}

type NaturalRebuild = ReturnType<typeof reconstructPlayOrder> & {
  naturalIds: readonly string[];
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
  trackMap: Map<string, LibraryTrack>,
  source: QueueSource | null,
  { naturalIds, found, ...rebuilt }: NaturalRebuild,
): Attempt {
  const tracks = naturalIds
    .map((id) => trackMap.get(id))
    .filter((t): t is LibraryTrack => t !== undefined)
    .map((t) => t.playback);
  return {
    currentFound: found,
    plan: [{ kind: 'restore', options: { ...rebuilt, tracks, source } }],
  };
}

function attemptPlayOrderAlone(
  saved: SavedQueue,
  trackMap: Map<string, LibraryTrack>,
  source: QueueSource | null,
): Attempt | null {
  const validTracks = playableTracks(saved, trackMap);
  if (!validTracks.length) return null;
  return {
    currentFound: isSavedCurrentResumable(...savedIdsAt(saved), validIds(validTracks)),
    plan: playOrderPlan(saved, validTracks, source),
  };
}

function playableTracks(saved: SavedQueue, trackMap: Map<string, LibraryTrack>): LibraryTrack[] {
  return saved.trackIds
    .map((id) => trackMap.get(id))
    .filter((t): t is LibraryTrack => t != null && canPlay(t.acquisitionStatus));
}

function validIds(tracks: readonly LibraryTrack[]): string[] {
  return tracks.map((t) => t.id);
}

function savedIdsAt(saved: SavedQueue): [readonly string[], number] {
  return [saved.trackIds, saved.currentIndex];
}

function playOrderPlan(
  saved: SavedQueue,
  validTracks: readonly LibraryTrack[],
  source: QueueSource | null,
): QueuePlan {
  const startIndex = resolveResumeStartIndex(...savedIdsAt(saved), validIds(validTracks));
  const load: QueueStep = {
    kind: 'load',
    tracks: validTracks.map((t) => t.playback),
    startIndex,
    source,
  };
  return saved.shuffled ? [load, { kind: 'shuffled' }] : [load];
}
