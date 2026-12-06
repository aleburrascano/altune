import type { PlaylistsApi } from '@shared/apiClient';
import type { PlaylistsPort } from '@features/library/ports/playlistsPorts';

interface PlaylistsPortDeps {
  playlists: PlaylistsApi;
}

export function createHttpPlaylistsPort({ playlists }: PlaylistsPortDeps): PlaylistsPort {
  const {
    getPlaylists,
    getPlaylist,
    createPlaylist,
    renamePlaylist,
    deletePlaylist,
    addTracksToPlaylist,
    removeTracksFromPlaylist,
  } = playlists;
  return {
    getPlaylists: (...args) => getPlaylists(...args),
    getPlaylist: (...args) => getPlaylist(...args),
    createPlaylist: (...args) => createPlaylist(...args),
    renamePlaylist: (...args) => renamePlaylist(...args),
    deletePlaylist: (...args) => deletePlaylist(...args),
    addTracksToPlaylist: (...args) => addTracksToPlaylist(...args),
    removeTracksFromPlaylist: (...args) => removeTracksFromPlaylist(...args),
  };
}
