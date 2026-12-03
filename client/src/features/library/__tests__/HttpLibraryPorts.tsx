import { TestPlaybackPorts } from '@testing/fakes/player/TestPlaybackPorts';
import { testLibraryAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import { TestAcquisitionProvider } from '@testing/fakes/acquisition/TestAcquisitionProvider';
import type { ReactElement, ReactNode } from 'react';
import { apiClientPlaylistsPort } from '@testing/apiClientPorts';
import { httpLibraryPort } from '@features/library/adapters/http/libraryHttp';
import { LibraryProvider } from '@features/library/view/LibraryProvider';
import { PlaylistsProvider, libraryPlaylists } from '@testing/fakes/mobile/playlistBridges';
import type { LibraryAcquisition, LibraryOfflineSlot } from '@features/library';
import { libraryPinned } from '@testing/fakes/offline/testOffline';

type HttpLibraryPortsProps = {
  acquisition?: LibraryAcquisition;
  offline?: LibraryOfflineSlot;
  children: ReactNode;
};

export function HttpLibraryPorts({
  acquisition = testLibraryAcquisition,
  offline = libraryPinned,
  children,
}: HttpLibraryPortsProps): ReactElement {
  return (
    <TestAcquisitionProvider>
      <PlaylistsProvider port={apiClientPlaylistsPort}>
        <TestPlaybackPorts>
          <LibraryProvider
            acquisition={acquisition}
            playlists={libraryPlaylists()}
            offline={offline}
            port={httpLibraryPort}
          >
            {children}
          </LibraryProvider>
        </TestPlaybackPorts>
      </PlaylistsProvider>
    </TestAcquisitionProvider>
  );
}
