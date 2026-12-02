import type { ReactElement, ReactNode } from 'react';

import { DetailProvider, type DetailPort } from '@features/detail';
import { testDetailAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import { TestAcquisitionProvider } from '@testing/fakes/acquisition/TestAcquisitionProvider';
import { createMemoryDetailPort } from '@testing/fakes/detail/inMemoryDetailPort';
import { testDetailPlayer } from '@testing/fakes/player/testPlayers';
import { testDetailQueue } from '@testing/fakes/queue/testQueues';
import { TestQueueProvider } from '@testing/fakes/queue/TestQueueProvider';
import { detailPlaylistSheet } from '@testing/fakes/playlists/testPlaylists';

interface TestDetailProviderProps {
  port?: DetailPort;
  children: ReactNode;
}

export function TestDetailProvider({ port, children }: TestDetailProviderProps): ReactElement {
  return (
    <TestAcquisitionProvider>
      <TestQueueProvider>
        <DetailProvider
          acquisition={testDetailAcquisition}
          playlistSheet={detailPlaylistSheet}
          player={testDetailPlayer()}
          queue={testDetailQueue()}
          port={port ?? createMemoryDetailPort()}
        >
          {children}
        </DetailProvider>
      </TestQueueProvider>
    </TestAcquisitionProvider>
  );
}
