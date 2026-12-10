import type { ReactElement, ReactNode } from 'react';

import { DetailProvider, type DetailPort } from '@features/search';
import { testDetailAcquisition } from '@testing/fakes/download/testAcquisition';
import { TestAcquisitionProvider } from '@testing/fakes/download/TestAcquisitionProvider';
import { createMemoryDetailPort } from '@testing/fakes/search/inMemory/detailPort';
import { TestPlaybackPorts } from '@testing/fakes/playback/PlaybackPorts';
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
