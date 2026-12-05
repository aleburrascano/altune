import type { PlaybackTrack } from '@shared/catalog';
import { orderedQueueTracks, type QueueStoreAccess } from '@features/playback/core/queueTypes';

export const MAX_PRESIGN = 25;
const PRESIGN_REFRESH_MARGIN = 5;
const NATIVE_WINDOW_PRESIGN_BATCHES = 4;

export const NATIVE_QUEUE_WINDOW = MAX_PRESIGN * NATIVE_WINDOW_PRESIGN_BATCHES;

export interface PresignWindow {
  markPresignedFrom(startIndex: number, available: number): void;
  extend(
    queue: QueueStoreAccess,
    currentIndex: number,
    reorderUpcoming: (upcoming: readonly PlaybackTrack[]) => Promise<boolean>,
  ): Promise<void>;
}

export function createPresignWindow(): PresignWindow {
  let presignedThrough = -1;

  function markPresignedFrom(startIndex: number, available: number): void {
    presignedThrough = startIndex + Math.min(MAX_PRESIGN, available) - 1;
  }

  async function extend(
    queue: QueueStoreAccess,
    currentIndex: number,
    reorderUpcoming: (upcoming: readonly PlaybackTrack[]) => Promise<boolean>,
  ): Promise<void> {
    if (currentIndex < 0 || presignedThrough - currentIndex > PRESIGN_REFRESH_MARGIN) return;
    const upcoming = orderedQueueTracks(queue.getState()).slice(currentIndex + 1);
    if (upcoming.length === 0) return;
    if (!(await reorderUpcoming(upcoming))) return;
    markPresignedFrom(currentIndex + 1, upcoming.length);
  }

  return { markPresignedFrom, extend };
}
