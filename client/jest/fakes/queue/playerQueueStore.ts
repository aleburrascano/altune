import { installPlayerQueue } from '@features/player';
import {
  QueueProvider,
  useQueuePlayback,
  useQueueStore,
} from '@testing/fakes/queue/testQueueStore';

installPlayerQueue({ store: useQueueStore, useQueuePlayback });

export { QueueProvider, useQueuePlayback, useQueueStore };
