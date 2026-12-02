import type { DetailQueue } from '@features/detail';
import { usePlayback } from '@features/player';
import { useQueuePlayback } from '@features/queue';

function useDetailQueue() {
  return useQueuePlayback(usePlayback());
}

export const detailQueue: DetailQueue = { useQueuePlayback: useDetailQueue };
