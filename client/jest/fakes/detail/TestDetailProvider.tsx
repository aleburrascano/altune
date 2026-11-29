import type { ReactElement, ReactNode } from 'react';

import { DetailProvider, type DetailPort } from '@features/detail';
import {
  TestAcquisitionProvider,
  testDetailAcquisition,
} from '@testing/fakes/acquisition/testAcquisition';
import { createMemoryDetailPort } from '@testing/fakes/detail/inMemoryDetailPort';
import { detailPlaylistSheet } from '@testing/fakes/playlists/testPlaylists';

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
        {children}
      </DetailProvider>
    </TestAcquisitionProvider>
  );
}
