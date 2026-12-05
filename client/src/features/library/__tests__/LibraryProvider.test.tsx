import { TestPlaybackPorts } from '@testing/fakes/playback/TestPlaybackPorts';
import { testLibraryAcquisition } from '@testing/fakes/download/testAcquisition';
import { renderHook } from '@testing-library/react-native';
import type { ReactNode } from 'react';

import { LibraryProvider, useLibraryPort } from '@features/library/view/LibraryProvider';
import { createMemoryLibraryPort } from '@testing/fakes/library/inMemoryLibraryPort';
import { libraryPlaylists } from '@testing/fakes/mobile/playlistBridges';
import { libraryPinned } from '@testing/fakes/offline/testOffline';

interface WrapperProps {
  children: ReactNode;
}

describe('useLibraryPort', () => {
  it('throws when no provider is mounted', () => {
    expect(() => renderHook(() => useLibraryPort())).toThrow('no library port provided');
  });

  it('hands back the port the provider was given', () => {
    const port = createMemoryLibraryPort();
    function wrapper({ children }: WrapperProps) {
      return (
        <TestPlaybackPorts>
          <LibraryProvider
            acquisition={testLibraryAcquisition}
            playlists={libraryPlaylists()}
            offline={libraryPinned}
            port={port}
          >
            {children}
          </LibraryProvider>
        </TestPlaybackPorts>
      );
    }

    const { result } = renderHook(() => useLibraryPort(), { wrapper });

    expect(result.current).toBe(port);
  });

  it('hands back the innermost port when providers are nested', () => {
    const outer = createMemoryLibraryPort();
    const inner = createMemoryLibraryPort();
    function wrapper({ children }: WrapperProps) {
      return (
        <TestPlaybackPorts>
          <LibraryProvider
            acquisition={testLibraryAcquisition}
            playlists={libraryPlaylists()}
            offline={libraryPinned}
            port={outer}
          >
            <TestPlaybackPorts>
              <LibraryProvider
                acquisition={testLibraryAcquisition}
                playlists={libraryPlaylists()}
                offline={libraryPinned}
                port={inner}
              >
                {children}
              </LibraryProvider>
            </TestPlaybackPorts>
          </LibraryProvider>
        </TestPlaybackPorts>
      );
    }

    const { result } = renderHook(() => useLibraryPort(), { wrapper });

    expect(result.current).toBe(inner);
  });
});
