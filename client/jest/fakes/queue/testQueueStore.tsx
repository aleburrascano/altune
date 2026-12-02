import type { ReactElement, ReactNode } from 'react';

import { QueueProvider, useQueuePlayback, useQueueStore } from '@features/queue';

export function TestQueueProvider({ children }: { children: ReactNode }): ReactElement {
  return <QueueProvider store={useQueueStore}>{children}</QueueProvider>;
}

export { QueueProvider, useQueuePlayback, useQueueStore };
