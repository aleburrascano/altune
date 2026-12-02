import { systemRandom } from '@shared/id';
import { createQueueStore } from '@shared/playback/core/queueStore';

export const useQueueStore = createQueueStore({ random: systemRandom });
