import { testLibraryPlayer } from '@testing/fakes/player/testPlayers';
import { testLibraryQueue } from '@testing/fakes/queue/testQueues';
import { TestQueueProvider } from '@testing/fakes/queue/TestQueueProvider';
import { testLibraryAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import { renderHook } from '@testing-library/react-native';
import type { ReactNode } from 'react';

import { LibraryProvider, useLibraryPort } from '@features/library/view/LibraryProvider';
import { createMemoryLibraryPort } from '@testing/fakes/library/inMemoryLibraryPort';
import { libraryPlaylists } from '@testing/fakes/playlists/testPlaylists';
import { libraryPinned } from '@testing/fakes/offline/testOffline';

describe('useLibraryPort', () => {
  it('throws when no provider is mounted', () => {
    expect(() => renderHook(() => useLibraryPort())).toThrow('no library port provided');
  });

  it('hands back the port the provider was given', () => {
    const port = createMemoryLibraryPort();
    function wrapper({ children }: { children: ReactNode }) {
      return (
        <TestQueueProvider>
          <LibraryProvider
            player={testLibraryPlayer()}
            queue={testLibraryQueue()}
            acquisition={testLibraryAcquisition}
            playlists={libraryPlaylists}
            offline={libraryPinned}
            port={port}
          >
            {children}
          </LibraryProvider>
        </TestQueueProvider>
      );
    }

    const { result } = renderHook(() => useLibraryPort(), { wrapper });

    expect(result.current).toBe(port);
  });

  it('hands back the innermost port when providers are nested', () => {
    const outer = createMemoryLibraryPort();
    const inner = createMemoryLibraryPort();
    function wrapper({ children }: { children: ReactNode }) {
      return (
        <TestQueueProvider>
          <LibraryProvider
            player={testLibraryPlayer()}
            queue={testLibraryQueue()}
            acquisition={testLibraryAcquisition}
            playlists={libraryPlaylists}
            offline={libraryPinned}
            port={outer}
          >
            <TestQueueProvider>
              <LibraryProvider
                player={testLibraryPlayer()}
                queue={testLibraryQueue()}
                acquisition={testLibraryAcquisition}
                playlists={libraryPlaylists}
                offline={libraryPinned}
                port={inner}
              >
                {children}
              </LibraryProvider>
            </TestQueueProvider>
          </LibraryProvider>
        </TestQueueProvider>
      );
    }

    const { result } = renderHook(() => useLibraryPort(), { wrapper });

    expect(result.current).toBe(inner);
  });
});
