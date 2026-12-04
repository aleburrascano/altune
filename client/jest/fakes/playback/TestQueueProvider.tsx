import type { ReactElement, ReactNode } from 'react';

import { QueueProvider } from '@features/playback';
import { testQueue } from '@testing/fakes/playback/testQueue';

export function TestQueueProvider({ children }: { children: ReactNode }): ReactElement {
  return <QueueProvider store={testQueue}>{children}</QueueProvider>;
}
