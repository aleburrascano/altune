import { queuePlaybackOn, type PlayerQueue, type QueueStore } from '@features/playback';

export function playerQueue(store: QueueStore): PlayerQueue {
  return { store, controlsOn: (transport) => queuePlaybackOn(transport, store) };
}
