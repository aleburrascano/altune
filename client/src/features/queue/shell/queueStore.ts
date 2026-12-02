import { systemRandom } from '@shared/id';
import { createQueueStore } from '@features/queue/core/queueStore';

export const useQueueStore = createQueueStore({ random: systemRandom });
