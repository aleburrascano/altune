import { testDetailPlayer } from '@testing/fakes/player/testPlayers';
import { testDetailQueue } from '@testing/fakes/queue/testQueues';
import { TestQueueProvider } from '@testing/fakes/queue/TestQueueProvider';
import { testDetailAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import { renderHook } from '@testing-library/react-native';
import type { ReactNode } from 'react';

import { DetailProvider, useDetailPort } from '@features/detail/view/DetailProvider';
import { createMemoryDetailPort } from '@testing/fakes/detail/inMemoryDetailPort';
import { detailPlaylistSheet } from '@testing/fakes/playlists/testPlaylists';
describe('useDetailPort', () => {
  it('throws when no provider is mounted', () => {
    expect(() => renderHook(() => useDetailPort())).toThrow('no detail port provided');
  });

  it('hands back the port the provider was given', () => {
    const port = createMemoryDetailPort();
    function wrapper({ children }: { children: ReactNode }) {
      return (
        <TestQueueProvider>
          <DetailProvider
            player={testDetailPlayer()}
            queue={testDetailQueue()}
            acquisition={testDetailAcquisition}
            playlistSheet={detailPlaylistSheet}
            port={port}
          >
            {children}
          </DetailProvider>
        </TestQueueProvider>
      );
    }

    const { result } = renderHook(() => useDetailPort(), { wrapper });

    expect(result.current).toBe(port);
  });
});
