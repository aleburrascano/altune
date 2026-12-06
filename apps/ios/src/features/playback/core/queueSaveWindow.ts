import type { PlaybackTrack, TrackId } from '@shared/catalog';
import { orderedQueueTracks, type PlayerQueueStore } from '@features/playback/core/queueTypes';

import { libraryTrackId } from '@features/playback/core/playerStatus';
import type { QueueToSave } from '@features/playback/core/savedQueue';

const MAX_SAVED_QUEUE_IDS = 10_000;
const HALVES_PER_WINDOW = 2;

function libraryIds(tracks: readonly PlaybackTrack[]): TrackId[] {
  const ids: TrackId[] = [];
  for (const t of tracks) {
    const id = libraryTrackId(t);
    if (id) ids.push(id);
  }
  return ids;
}

type SaveSource = Pick<PlayerQueueStore, 'tracks' | 'playOrder' | 'currentIndex' | 'currentTrack'>;

function savedCurrentIndex(s: SaveSource): number {
  const current = s.currentTrack();
  if (!current || current.source.kind !== 'library') return 0;
  const before = s.playOrder.slice(0, s.currentIndex);
  return libraryIds(orderedQueueTracks({ tracks: s.tracks, playOrder: before })).length;
}

function windowStart(currentIndex: number, length: number): number {
  const centered = currentIndex - Math.floor(MAX_SAVED_QUEUE_IDS / HALVES_PER_WINDOW);
  return Math.max(Math.min(centered, length - MAX_SAVED_QUEUE_IDS), 0);
}

function naturalWithin(natural: readonly TrackId[], window: readonly TrackId[]): TrackId[] {
  const left = new Map<TrackId, number>();
  for (const id of window) left.set(id, (left.get(id) ?? 0) + 1);
  return natural.filter((id) => {
    const count = left.get(id) ?? 0;
    left.set(id, count - 1);
    return count > 0;
  });
}

function windowOf(ordered: readonly TrackId[], currentIndex: number) {
  const start = windowStart(currentIndex, ordered.length);
  return { ids: ordered.slice(start, start + MAX_SAVED_QUEUE_IDS), start };
}

type SavedLists = Pick<QueueToSave, 'trackIds' | 'naturalOrder' | 'currentIndex'>;

export function savedQueueLists(s: SaveSource): SavedLists {
  const currentIndex = savedCurrentIndex(s);
  const { ids, start } = windowOf(libraryIds(orderedQueueTracks(s)), currentIndex);
  return {
    trackIds: ids,
    naturalOrder: naturalWithin(libraryIds(s.tracks), ids),
    currentIndex: currentIndex - start,
  };
}
