import type { PlayerQueue } from '@features/player';
import { useQueuePlayback, type QueueStore } from '@features/queue';

export function playerQueue(store: QueueStore): PlayerQueue {
  return { store, useQueuePlayback };
}
