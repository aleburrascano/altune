import type { ReactElement, ReactNode } from 'react';
import { AcquisitionPortProvider } from '@shared/acquisition';
import { apiClientAcquisitionPort, apiClientPlaylistsPort } from '@testing/apiClientPorts';
import { httpLibraryPort } from '@features/library/adapters/http/libraryHttp';
import { LibraryProvider } from '@features/library/view/LibraryProvider';
import { PlaylistsProvider, libraryPlaylists } from '@testing/fakes/playlists/testPlaylists';

type HttpLibraryPortsProps = { children: ReactNode };

export function HttpLibraryPorts({ children }: HttpLibraryPortsProps): ReactElement {
  return (
    <AcquisitionPortProvider port={apiClientAcquisitionPort}>
      <PlaylistsProvider port={apiClientPlaylistsPort}>
        <LibraryProvider playlists={libraryPlaylists} port={httpLibraryPort}>
          {children}
        </LibraryProvider>
      </PlaylistsProvider>
    </AcquisitionPortProvider>
  );
}
