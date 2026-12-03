import type { ReactElement, ReactNode } from 'react';

import { DetailProvider, type DetailPort } from '@features/detail';
import { testDetailAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import { TestAcquisitionProvider } from '@testing/fakes/acquisition/TestAcquisitionProvider';
import { createMemoryDetailPort } from '@testing/fakes/detail/inMemoryDetailPort';
import { TestPlaybackPorts } from '@testing/fakes/player/TestPlaybackPorts';
import { detailPlaylistSheet } from '@testing/fakes/mobile/playlistBridges';

interface TestDetailProviderProps {
  port?: DetailPort;
  children: ReactNode;
}

export function TestDetailProvider({ port, children }: TestDetailProviderProps): ReactElement {
  return (
    <TestAcquisitionProvider>
      <DetailProvider
        acquisition={testDetailAcquisition}
        playlistSheet={detailPlaylistSheet}
        port={port ?? createMemoryDetailPort()}
      >
        <TestPlaybackPorts>{children}</TestPlaybackPorts>
      </DetailProvider>
    </TestAcquisitionProvider>
  );
}
