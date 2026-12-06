import type { PlayerQueue } from '@features/playback';
import { createQueueStore, queuePlaybackOn } from '@features/playback';
import { systemRandom } from '@shared/id';

export { useQueuePlayback } from '@features/playback';

export const testQueue = createQueueStore({ random: systemRandom });

export const testPlayerQueue: PlayerQueue = {
  store: testQueue,
  controlsOn: (transport) => queuePlaybackOn(transport, testQueue),
};
