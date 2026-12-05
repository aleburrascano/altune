import type { PlaybackTrack, PlaylistId } from '@shared/catalog';

export type RepeatMode = 'off' | 'all' | 'one';

export type QueueSource =
  | { readonly kind: 'playlist'; readonly playlistId: PlaylistId; readonly name: string }
  | { readonly kind: 'library' }
  | { readonly kind: 'search'; readonly query: string };

export interface QueueState {
  tracks: readonly PlaybackTrack[];
  playOrder: readonly number[];
  upNext: readonly number[];
  appended: readonly number[];
  currentIndex: number;
  repeatMode: RepeatMode;
  shuffled: boolean;
  source: QueueSource | null;
  resumePositionMs: number;
  generation: number;
}

export interface QueueView {
  ordered: readonly PlaybackTrack[];
  currentIndex: number;
}

export interface RestoreQueueOptions {
  tracks: readonly PlaybackTrack[];
  playOrder: readonly number[];
  currentIndex: number;
  source: QueueSource | null;
  shuffled: boolean;
}

export interface QueueActions {
  loadQueue: (
    tracks: readonly PlaybackTrack[],
    startIndex: number,
    source: QueueSource | null,
  ) => QueueView;
  loadShuffled: (tracks: readonly PlaybackTrack[], source: QueueSource | null) => QueueView;
  restoreQueue: (options: RestoreQueueOptions) => void;
  enqueue: (track: PlaybackTrack) => void;
  enqueueMany: (tracks: readonly PlaybackTrack[]) => PlaybackTrack[];
  playNext: (track: PlaybackTrack) => void;
  skipToNext: () => PlaybackTrack | null;
  skipToPrevious: () => PlaybackTrack | null;
  skipToIndex: (index: number) => PlaybackTrack | null;
  syncCurrentIndex: (index: number, key?: string) => void;
  setResumePosition: (positionMs: number) => void;
  toggleShuffle: () => PlaybackTrack[];
  setShuffled: (shuffled: boolean) => void;
  cycleRepeatMode: () => void;
  setRepeatMode: (mode: RepeatMode) => void;
  reorderQueue: (fromIndex: number, toIndex: number) => PlaybackTrack[];
  removeFromQueue: (index: number) => void;
  clearUpcoming: () => void;
  clearQueue: () => void;
  currentTrack: () => PlaybackTrack | null;
  hasNext: () => boolean;
  hasPrevious: () => boolean;
}

export type QueueStoreState = QueueState & QueueActions;

export function identityOrder(length: number): number[] {
  return Array.from({ length }, (_, i) => i);
}

interface OrderedQueueInput {
  tracks: readonly PlaybackTrack[];
  playOrder: readonly number[];
}

export function orderedQueueTracks(state: OrderedQueueInput): PlaybackTrack[] {
  return state.playOrder.map((i) => state.tracks[i]).filter((t): t is PlaybackTrack => t != null);
}
