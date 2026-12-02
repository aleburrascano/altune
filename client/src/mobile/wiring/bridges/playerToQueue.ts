import type { PlayerQueue } from '@features/player';
import { useQueuePlayback, useQueueStore } from '@features/queue';

export const playerQueue: PlayerQueue = { store: useQueueStore, useQueuePlayback };
