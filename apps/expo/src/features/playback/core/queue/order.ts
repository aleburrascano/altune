import { trackKey, type PlaybackTrack } from '@shared/catalog';
import type { Random } from '@shared/id';
import {
  identityOrder,
  type QueueSource,
  type QueueState,
  type RepeatMode,
} from '@features/playback/core/queue/state';

type TrackList = readonly PlaybackTrack[];
type Arrange = (items: readonly number[]) => number[];

export interface UserQueued {
  upNext: readonly number[];
  appended: readonly number[];
}

function partitionTail(tail: readonly number[], queued: UserQueued) {
  const nextIds = new Set(queued.upNext);
  const lastIds = new Set(queued.appended);
  const rest = tail.filter((i) => !nextIds.has(i) && !lastIds.has(i));
  const next = tail.filter((i) => nextIds.has(i));
  const last = tail.filter((i) => lastIds.has(i));
  return { next, rest, last };
}

export function reorderTail(
  order: readonly number[],
  keepThrough: number,
  queued: UserQueued,
  arrange: Arrange,
): number[] {
  const { next, rest, last } = partitionTail(order.slice(keepThrough + 1), queued);
  return [...order.slice(0, keepThrough + 1), ...next, ...arrange(rest), ...last];
}

function unplayedQueued(state: QueueState, played: ReadonlySet<number>): UserQueued {
  return {
    upNext: state.upNext.filter((i) => !played.has(i)),
    appended: state.appended.filter((i) => !played.has(i)),
  };
}

function playingFirst(
  order: readonly number[],
  currentIndex: number,
  queued: UserQueued,
  random: Random,
) {
  const { next, rest, last } = partitionTail(order.slice(currentIndex + 1), queued);
  const pool = [...order.slice(0, currentIndex), ...rest];
  const playing = order.slice(currentIndex, currentIndex + 1);
  return [...playing, ...next, ...fisherYates(random)(pool), ...last];
}

export function withWholeQueueShuffled(state: QueueState, random: Random): Partial<QueueState> {
  const { playOrder, currentIndex } = state;
  if (currentIndex < 0) {
    return {
      playOrder: reorderTail(playOrder, currentIndex, state, fisherYates(random)),
      shuffled: true,
    };
  }
  const queued = unplayedQueued(state, new Set(playOrder.slice(0, currentIndex)));
  const shuffledOrder = playingFirst(playOrder, currentIndex, queued, random);
  return { playOrder: shuffledOrder, currentIndex: 0, ...queued, shuffled: true };
}

export function listOrderAfter(current: number | undefined): Arrange {
  return (items) => {
    const sorted = ascending(items);
    if (current === undefined) return sorted;
    const split = sorted.findIndex((i) => i > current);
    return split > 0 ? [...sorted.slice(split), ...sorted.slice(0, split)] : sorted;
  };
}

export function fisherYates(random: Random): Arrange {
  return (items) => {
    const shuffled = [...items];
    for (let i = shuffled.length - 1; i > 0; i--) {
      const j = Math.floor(random() * (i + 1));
      const atI = shuffled[i];
      const atJ = shuffled[j];
      if (atI === undefined || atJ === undefined) continue;
      shuffled[i] = atJ;
      shuffled[j] = atI;
    }
    return shuffled;
  };
}

function ascending(items: readonly number[]): number[] {
  return [...items].sort((a, b) => a - b);
}

export function withAppended(state: QueueState, tracks: TrackList): Partial<QueueState> {
  const added = tracks.map((_, i) => state.tracks.length + i);
  return {
    tracks: [...state.tracks, ...tracks],
    playOrder: [...state.playOrder, ...added],
    appended: [...state.appended, ...added],
  };
}

export function withoutTrack(indices: readonly number[], removed: number): number[] {
  const kept: number[] = [];
  for (const i of indices) {
    if (i !== removed) kept.push(i > removed ? i - 1 : i);
  }
  return kept;
}

export function currentAfterMove(currentIndex: number, fromIndex: number, toIndex: number): number {
  if (fromIndex === currentIndex) return toIndex;
  if (fromIndex < currentIndex && toIndex >= currentIndex) return currentIndex - 1;
  if (fromIndex > currentIndex && toIndex <= currentIndex) return currentIndex + 1;
  return currentIndex;
}

export function movedOrder(
  playOrder: readonly number[],
  fromIndex: number,
  toIndex: number,
): number[] {
  const order = [...playOrder];
  const [moved] = order.splice(fromIndex, 1);
  if (moved === undefined) return order;
  order.splice(toIndex, 0, moved);
  return order;
}

export function currentAfterRemoval(
  currentIndex: number,
  removedPosition: number,
  newLength: number,
): number {
  if (removedPosition < currentIndex) return currentIndex - 1;
  if (removedPosition === currentIndex) return Math.min(currentIndex, newLength - 1);
  return currentIndex;
}

interface FreshQueueOptions {
  tracks: readonly PlaybackTrack[];
  playOrder: readonly number[];
  currentIndex: number;
  shuffled: boolean;
  source: QueueSource | null;
  generation: number;
}

const NOTHING_QUEUED = { upNext: [], appended: [], resumePositionMs: 0 };

export function freshQueue({
  generation,
  ...loaded
}: FreshQueueOptions): Omit<QueueState, 'repeatMode'> {
  return { ...loaded, ...NOTHING_QUEUED, generation: generation + 1 };
}

function survivingPositions(
  indices: readonly number[],
  renumbered: ReadonlyMap<number, number>,
): number[] {
  return indices.map((i) => renumbered.get(i)).filter((at) => at != null);
}

function tracksAt(tracks: readonly PlaybackTrack[], indices: readonly number[]): PlaybackTrack[] {
  const found: PlaybackTrack[] = [];
  for (const i of indices) {
    const track = tracks[i];
    if (track !== undefined) found.push(track);
  }
  return found;
}

export function withoutUpcoming(state: QueueState, kept: readonly number[]): Partial<QueueState> {
  const renumbered = new Map(kept.map((trackIdx, position) => [trackIdx, position]));
  return {
    tracks: tracksAt(state.tracks, kept),
    playOrder: identityOrder(kept.length),
    upNext: survivingPositions(state.upNext, renumbered),
    appended: survivingPositions(state.appended, renumbered),
    shuffled: state.shuffled && kept.length > 1,
  };
}

export function isPositionIn(length: number, index: number): boolean {
  return Number.isInteger(index) && index >= 0 && index < length;
}

export function trackAt(
  tracks: readonly PlaybackTrack[],
  playOrder: readonly number[],
  index: number,
): PlaybackTrack | null {
  const trackIndex = playOrder[index];
  if (trackIndex == null) return null;
  return tracks[trackIndex] ?? null;
}

function nearestKeyPosition(
  ordered: readonly (PlaybackTrack | null)[],
  key: string,
  preferred: number,
): number | null {
  const hits: number[] = [];
  ordered.forEach((t, i) => {
    if (t && trackKey(t) === key) hits.push(i);
  });
  if (hits.length === 0) return null;
  return hits.reduce((a, b) => (Math.abs(b - preferred) < Math.abs(a - preferred) ? b : a));
}

function orderedTracks(tracks: TrackList, playOrder: readonly number[]) {
  return playOrder.map((i) => tracks[i] ?? null);
}

function keyedTarget(
  ordered: readonly (PlaybackTrack | null)[],
  key: string,
  index: number,
): number | null {
  const at = ordered[index];
  if (at && trackKey(at) === key) return index;
  return nearestKeyPosition(ordered, key, index);
}

export function resolveSyncTarget(
  tracks: TrackList,
  playOrder: readonly number[],
  index: number,
  key: string | undefined,
): number | null {
  const inRange = index >= 0 && index < playOrder.length;
  if (key == null) return inRange ? index : null;
  return keyedTarget(orderedTracks(tracks, playOrder), key, index);
}

export const REPEAT_CYCLE: Record<RepeatMode, RepeatMode> = {
  off: 'all',
  all: 'one',
  one: 'off',
};
