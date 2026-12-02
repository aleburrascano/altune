import { createContext, use } from 'react';
import type { ReactElement, ReactNode } from 'react';

import type { QueueStoreHandle } from '@features/queue/core/queueStore';
import type { QueueTransport } from '@shared/catalog';
import type { QueuePlaybackControls } from '@features/queue/ports/ports';
import { useQueuePlaybackOn } from '@features/queue/view/useQueuePlayback';

const QueueContext = createContext<QueueStoreHandle | null>(null);

interface QueueProviderProps {
  store: QueueStoreHandle;
  children: ReactNode;
}

export function QueueProvider({ store, children }: QueueProviderProps): ReactElement {
  return <QueueContext.Provider value={store}>{children}</QueueContext.Provider>;
}

export function useQueuePlayback(transport: QueueTransport): QueuePlaybackControls {
  const store = use(QueueContext);
  if (store === null) throw new Error('no queue provided: mount QueueProvider');
  return useQueuePlaybackOn(transport, store);
}
