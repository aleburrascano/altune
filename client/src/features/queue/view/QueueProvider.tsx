import { createContext, use } from 'react';
import type { ReactElement, ReactNode } from 'react';

import type { QueueStore } from '@features/queue/core/queueStore';
import type { QueuePlaybackControls, QueueTransport } from '@features/queue/ports/ports';
import { queuePlaybackOn } from '@features/queue/view/useQueuePlayback';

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
