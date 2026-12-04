import type { PlaylistsPort } from '@features/playlists';
import { apiClientPlaylistsPort } from '@testing/apiClientPorts';
import { testLifecycle } from '@testing/testServices';
import { libraryPlaylists as bridgeLibraryPlaylists } from '@/mobile/bridges/libraryToPlaylists';

export { PlaylistsProvider } from '@features/playlists';
export { detailPlaylistSheet } from '@/mobile/bridges/detailToPlaylists';

export function libraryPlaylists(port: PlaylistsPort = apiClientPlaylistsPort) {
  return bridgeLibraryPlaylists(port, testLifecycle);
}
