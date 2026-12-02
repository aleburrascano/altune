import type { ReactElement, ReactNode } from 'react';

import { QueueProvider } from '@features/queue';
import { testQueue } from '@testing/fakes/queue/testQueue';

export function TestQueueProvider({ children }: { children: ReactNode }): ReactElement {
  return <QueueProvider store={testQueue}>{children}</QueueProvider>;
}
