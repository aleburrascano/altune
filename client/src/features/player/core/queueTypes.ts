import type { PlaybackTrack, PlaylistId } from '@shared/catalog';

export type RepeatMode = 'off' | 'all' | 'one';

export type QueueSource =
  | { readonly kind: 'playlist'; readonly playlistId: PlaylistId; readonly name: string }
  | { readonly kind: 'library' }
  | { readonly kind: 'search'; readonly query: string };

export interface PlayerQueueState {
  tracks: readonly PlaybackTrack[];
  playOrder: readonly number[];
  currentIndex: number;
  repeatMode: RepeatMode;
  shuffled: boolean;
  source: QueueSource | null;
  resumePositionMs: number;
  generation: number;
}

export interface PlayerRestoreOptions {
  tracks: readonly PlaybackTrack[];
  playOrder: readonly number[];
  currentIndex: number;
  source: QueueSource | null;
  shuffled: boolean;
}

export interface PlayerQueueActions {
  loadQueue: (
    tracks: readonly PlaybackTrack[],
    startIndex: number,
    source: QueueSource | null,
  ) => unknown;
  restoreQueue: (options: PlayerRestoreOptions) => void;
  syncCurrentIndex: (index: number, key?: string) => void;
  setResumePosition: (positionMs: number) => void;
  setShuffled: (shuffled: boolean) => void;
  setRepeatMode: (mode: RepeatMode) => void;
  cycleRepeatMode: () => void;
  toggleShuffle: () => PlaybackTrack[];
  skipToNext: () => PlaybackTrack | null;
  skipToPrevious: () => PlaybackTrack | null;
  clearQueue: () => void;
  currentTrack: () => PlaybackTrack | null;
  hasNext: () => boolean;
  hasPrevious: () => boolean;
}

export type PlayerQueueStore = PlayerQueueState & PlayerQueueActions;

export interface QueueStoreAccess {
  <T>(selector: (state: PlayerQueueStore) => T): T;
  getState(): PlayerQueueStore;
  subscribe(listener: () => void): () => void;
}

export interface OrderedQueueInput {
  tracks: readonly PlaybackTrack[];
  playOrder: readonly number[];
}

export function orderedQueueTracks(state: OrderedQueueInput): PlaybackTrack[] {
  const ordered: PlaybackTrack[] = [];
  for (const i of state.playOrder) {
    const track = state.tracks[i];
    if (track) ordered.push(track);
  }
  return ordered;
}
