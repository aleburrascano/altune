import type { PlayerQueue } from '@features/player';
import { queuePlaybackOn, type QueueStore } from '@features/queue';

export function playerQueue(store: QueueStore): PlayerQueue {
  return { store, controlsOn: (transport) => queuePlaybackOn(transport, store) };
}
