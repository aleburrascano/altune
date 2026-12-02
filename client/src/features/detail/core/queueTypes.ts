import type { PlaybackTrack, QueueSource } from '@shared/catalog';

export interface DetailQueueControls {
  playFromList: (
    tracks: readonly PlaybackTrack[],
    startIndex: number,
    source: QueueSource | null,
  ) => void;
}

export interface DetailQueue {
  useQueuePlayback: () => DetailQueueControls;
}
