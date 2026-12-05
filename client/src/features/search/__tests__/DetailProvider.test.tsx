import { TestPlaybackPorts } from '@testing/fakes/playback/TestPlaybackPorts';
import { testDetailAcquisition } from '@testing/fakes/download/testAcquisition';
import { renderHook } from '@testing-library/react-native';
import type { ReactNode } from 'react';

import { DetailProvider, useDetailPort } from '@features/search/view/DetailProvider';
import { createMemoryDetailPort } from '@testing/fakes/search/inMemoryDetailPort';
import { detailPlaylistSheet } from '@testing/fakes/mobile/playlistBridges';
interface WrapperProps {
  children: ReactNode;
}

describe('useDetailPort', () => {
  it('throws when no provider is mounted', () => {
    expect(() => renderHook(() => useDetailPort())).toThrow('no detail port provided');
  });

  it('hands back the port the provider was given', () => {
    const port = createMemoryDetailPort();
    function wrapper({ children }: WrapperProps) {
      return (
        <TestPlaybackPorts>
          <DetailProvider
            acquisition={testDetailAcquisition}
            playlistSheet={detailPlaylistSheet}
            port={port}
          >
            {children}
          </DetailProvider>
        </TestPlaybackPorts>
      );
    }

    const { result } = renderHook(() => useDetailPort(), { wrapper });

    expect(result.current).toBe(port);
  });
});
