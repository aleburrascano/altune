import type { PlaybackTrack } from '@shared/catalog';
import type { QueueSource } from '@features/playback/core/queue/state';

export type { QueueTransport } from '@shared/catalog';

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
