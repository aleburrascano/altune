import type { PlayerQueue } from '@features/player';
import { createQueueStore, useQueuePlayback } from '@features/queue';
import { systemRandom } from '@shared/id';

export const testQueue = createQueueStore({ random: systemRandom });

export const testPlayerQueue: PlayerQueue = { store: testQueue, useQueuePlayback };

export { useQueuePlayback };
