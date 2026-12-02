import { testLibraryPlayer } from '@testing/fakes/player/testPlayers';
import { testLibraryQueue } from '@testing/fakes/queue/testQueues';
import { TestQueueProvider } from '@testing/fakes/queue/TestQueueProvider';
import { testLibraryAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import { TestAcquisitionProvider } from '@testing/fakes/acquisition/TestAcquisitionProvider';
import type { ReactElement, ReactNode } from 'react';
import { apiClientPlaylistsPort } from '@testing/apiClientPorts';
import { httpLibraryPort } from '@features/library/adapters/http/libraryHttp';
import { LibraryProvider } from '@features/library/view/LibraryProvider';
import { PlaylistsProvider, libraryPlaylists } from '@testing/fakes/playlists/testPlaylists';
import type { LibraryAcquisition } from '@features/library';
import { libraryPinned } from '@testing/fakes/offline/testOffline';

type HttpLibraryPortsProps = { acquisition?: LibraryAcquisition; children: ReactNode };

export function HttpLibraryPorts({
  acquisition = testLibraryAcquisition,
  children,
}: HttpLibraryPortsProps): ReactElement {
  return (
    <TestAcquisitionProvider>
      <PlaylistsProvider port={apiClientPlaylistsPort}>
        <TestQueueProvider>
          <LibraryProvider
            player={testLibraryPlayer()}
            queue={testLibraryQueue()}
            acquisition={acquisition}
            playlists={libraryPlaylists}
            offline={libraryPinned}
            port={httpLibraryPort}
          >
            {children}
          </LibraryProvider>
        </TestQueueProvider>
      </PlaylistsProvider>
    </TestAcquisitionProvider>
  );
}
