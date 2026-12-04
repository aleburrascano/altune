import type { DiscoveryApi, LibraryApi, PlaylistsApi, TracksApi } from '@shared/apiClient';
import { warn } from '@shared/log';
import type { Dialogs, ShowFailureAlert } from '@shared/ui';
import { toAlbumsPage, toArtistsPage } from '@features/library/adapters/http/mapping';
import type { LibraryPort } from '@features/library/ports/ports';

interface LibraryHttpDeps {
  discovery: Pick<DiscoveryApi, 'searchDiscovery'>;
  library: LibraryApi;
  playlists: Pick<PlaylistsApi, 'getPlaylist' | 'getPlaylists'>;
  tracks: Pick<
    TracksApi,
    'deleteTrack' | 'getAllTracks' | 'getTracks' | 'listTracksFeaturing' | 'reacquireTrack'
  >;
}

export interface LibraryAlerts {
  showFailure: ShowFailureAlert;
  dialogs: Pick<Dialogs, 'confirmDestructive'>;
}

export function createHttpLibraryPort(
  { discovery, library, playlists, tracks }: LibraryHttpDeps,
  { showFailure, dialogs }: LibraryAlerts,
): LibraryPort {
  const { searchDiscovery } = discovery;
  const { getLibraryAlbums, getLibraryArtists } = library;
  const { getPlaylist, getPlaylists } = playlists;
  const { deleteTrack, getAllTracks, getTracks, listTracksFeaturing, reacquireTrack } = tracks;
  return {
    warn: (message, fields) => warn(message, fields),
    showFailure: (alert) => showFailure(alert),
    confirmDestructive: (options) => dialogs.confirmDestructive(options),
    getTracks: (...args) => getTracks(...args),
    getAllTracks: (...args) => getAllTracks(...args),
    listTracksFeaturing: (...args) => listTracksFeaturing(...args),
    deleteTrack: (...args) => deleteTrack(...args),
    reacquireTrack: (...args) => reacquireTrack(...args),
    getLibraryAlbums: async (query, signal) => toAlbumsPage(await getLibraryAlbums(query, signal)),
    getLibraryArtists: async (query, signal) =>
      toArtistsPage(await getLibraryArtists(query, signal)),
    getPlaylists: (...args) => getPlaylists(...args),
    getPlaylist: (...args) => getPlaylist(...args),
    searchDiscovery: (...args) => searchDiscovery(...args),
  };
}
