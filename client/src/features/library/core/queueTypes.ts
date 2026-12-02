import type { PlaybackTrack, QueueSource } from '@shared/catalog';

export interface LibraryQueueControls {
  playFromList: (
    tracks: readonly PlaybackTrack[],
    startIndex: number,
    source: QueueSource | null,
  ) => void;
  shuffleFromList: (tracks: readonly PlaybackTrack[], source: QueueSource | null) => void;
  addToQueue: (track: PlaybackTrack) => void;
  addToQueueMany: (tracks: readonly PlaybackTrack[]) => void;
  playNext: (track: PlaybackTrack) => void;
}

export interface LibraryQueue {
  useQueuePlayback: () => LibraryQueueControls;
}
