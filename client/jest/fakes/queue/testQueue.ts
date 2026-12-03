import type { PlayerQueue } from '@features/player';
import { createQueueStore, queuePlaybackOn } from '@features/queue';
import { systemRandom } from '@shared/id';

export { useQueuePlayback } from '@features/queue';

export const testQueue = createQueueStore({ random: systemRandom });

export const testPlayerQueue: PlayerQueue = {
  store: testQueue,
  controlsOn: (transport) => queuePlaybackOn(transport, testQueue),
};
