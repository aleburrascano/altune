import { createContext, use } from 'react';
import type { ReactElement, ReactNode } from 'react';

import type { QueueStore } from '@features/playback/core/queue/store';
import type { QueuePlaybackControls, QueueTransport } from '@features/playback/ports/queuePorts';
import { queuePlaybackOn } from '@features/playback/view/queue/usePlayback';

const QueueContext = createContext<QueueStore | null>(null);

interface QueueProviderProps {
  store: QueueStore;
  children: ReactNode;
}

export function QueueProvider({ store, children }: QueueProviderProps): ReactElement {
  return <QueueContext.Provider value={store}>{children}</QueueContext.Provider>;
}

function useQueueStore(): QueueStore {
  const store = use(QueueContext);
  if (store === null) throw new Error('no queue provided: mount QueueProvider');
  return store;
}

export function useQueuePlayback(transport: QueueTransport): QueuePlaybackControls {
  const store = useQueueStore();
  const {
    startQueue,
    skipToQueueIndex,
    reorderUpcoming,
    appendToQueue,
    insertNext,
    skipNext,
    skipPrevious,
    removeQueueIndex,
  } = transport;
  return queuePlaybackOn(
    {
      startQueue,
      skipToQueueIndex,
      reorderUpcoming,
      appendToQueue,
      insertNext,
      skipNext,
      skipPrevious,
      removeQueueIndex,
    },
    store,
  );
}
