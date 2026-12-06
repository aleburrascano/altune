import { currentKey, occurrenceIndex, rankAt } from '@features/playback/core/queue';
import type { QueueState } from '@features/playback/core/queue';
import type { QueueToSave, SavedQueue, SavedSource } from '@features/playback/ports/playbackPorts';
import type { QueueTrack } from '@features/playback/core/track';

const MAX_SAVED_IDS = 10_000;

export interface RestoredQueue {
  readonly state: QueueState;
  readonly positionMs: number;
}

function libraryIdOf(entries: ReadonlyMap<string, QueueTrack>, key: string): string | null {
  return entries.get(key)?.trackId ?? null;
}

function libraryIds(
  entries: ReadonlyMap<string, QueueTrack>,
  keys: readonly string[],
): readonly string[] {
  return keys.map((key) => libraryIdOf(entries, key)).filter((id) => id !== null);
}

function savedCurrentIndex(
  state: QueueState,
  entries: ReadonlyMap<string, QueueTrack>,
  ids: readonly string[],
): number {
  const key = currentKey(state);
  if (key === null || libraryIdOf(entries, key) === null) return 0;
  const before = libraryIds(entries, state.order.slice(0, state.current)).length;
  return Math.min(before, Math.max(ids.length - 1, 0));
}

export function queueToSave(
  state: QueueState,
  entries: ReadonlyMap<string, QueueTrack>,
  positionMs: number,
  source: SavedSource | null,
): QueueToSave | null {
  const trackIds = libraryIds(entries, state.order);
  if (trackIds.length === 0 || trackIds.length > MAX_SAVED_IDS) return null;
  return {
    trackIds,
    naturalOrder: libraryIds(entries, state.natural),
    currentIndex: savedCurrentIndex(state, entries, trackIds),
    positionMs: Math.max(0, Math.round(positionMs)),
    shuffled: state.shuffled,
    repeat: state.repeat,
    source,
  };
}

function sameKeys(a: readonly string[], b: readonly string[]): boolean {
  const counts = new Map<string, number>();
  for (const key of a) counts.set(key, (counts.get(key) ?? 0) + 1);
  for (const key of b) counts.set(key, (counts.get(key) ?? 0) - 1);
  return [...counts.values()].every((count) => count === 0);
}

function restoredCurrent(saved: SavedQueue, kept: readonly string[]): number {
  const savedKey = saved.trackIds[saved.currentIndex];
  const found =
    savedKey === undefined
      ? -1
      : occurrenceIndex(kept, savedKey, rankAt(saved.trackIds, saved.currentIndex));
  if (found >= 0) return found;
  return Math.min(Math.max(saved.currentIndex, 0), kept.length - 1);
}

export function restoredQueue(
  saved: SavedQueue,
  available: ReadonlySet<string>,
): RestoredQueue | null {
  const kept = saved.trackIds.filter((id) => available.has(id));
  if (kept.length === 0) return null;
  const natural = saved.naturalOrder.filter((id) => available.has(id));
  const consistent = saved.shuffled && sameKeys(natural, kept);
  const savedKey = saved.trackIds[saved.currentIndex];
  const current = restoredCurrent(saved, kept);
  const currentSurvived = savedKey !== undefined && kept[current] === savedKey;
  const state: QueueState = {
    order: kept,
    natural: consistent ? natural : kept,
    current,
    repeat: saved.repeat,
    shuffled: consistent,
  };
  return { state, positionMs: currentSurvived ? saved.positionMs : 0 };
}
