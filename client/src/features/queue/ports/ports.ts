import type { PlaybackTrack } from '@shared/catalog';
import type { QueueSource } from '@features/queue/core/queueState';

export interface QueueTransport {
  startQueue: (
    orderedTracks: readonly PlaybackTrack[],
    startIndex: number,
    options?: { autoplay?: boolean; startPositionMs?: number },
  ) => Promise<void>;
  skipToQueueIndex: (index: number) => Promise<void>;
  reorderUpcoming: (upcomingTracks: readonly PlaybackTrack[]) => Promise<void>;
  appendToQueue: (track: PlaybackTrack) => Promise<void>;
  insertNext: (track: PlaybackTrack, position: number) => Promise<void>;
  skipNext: () => Promise<void>;
  skipPrevious: () => Promise<void>;
  removeQueueIndex: (index: number) => Promise<void>;
}

export interface QueuePlaybackControls {
  playFromList: (
    tracks: readonly PlaybackTrack[],
    startIndex: number,
    source: QueueSource | null,
  ) => void;
  shuffleFromList: (tracks: readonly PlaybackTrack[], source: QueueSource | null) => void;
  playTrack: (track: PlaybackTrack) => void;
  addToQueue: (track: PlaybackTrack) => void;
  addToQueueMany: (tracks: readonly PlaybackTrack[]) => void;
  playNext: (track: PlaybackTrack) => void;
  skipToNext: () => void;
  skipToPrevious: () => void;
  skipToIndex: (index: number) => void;
  removeFromQueue: (index: number) => void;
  moveQueueItem: (fromIndex: number, toIndex: number) => void;
  clearUpcoming: () => void;
  toggleShuffle: () => void;
  cycleRepeatMode: () => void;
}
