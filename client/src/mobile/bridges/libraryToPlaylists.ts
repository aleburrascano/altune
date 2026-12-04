import type { SessionLifecycle } from '@shared/session';
import type { LibraryPlaylists } from '@features/library';
import {
  AddToPlaylistSheet,
  CreatePlaylistModal,
  addTracksMutation,
  createAttemptKeys,
  createPlaylistMutation,
  deletePlaylistMutation,
  removeTracksMutation,
  renamePlaylistMutation,
  type PlaylistsPort,
} from '@features/playlists';

export function libraryPlaylists(port: PlaylistsPort, session: SessionLifecycle): LibraryPlaylists {
  return {
    createAttemptKeys,
    createMutation: (keys) => createPlaylistMutation(session, port, keys),
    renameMutation: (playlistId) => renamePlaylistMutation(port, playlistId),
    deleteMutation: (playlistId) => deletePlaylistMutation(session, port, playlistId),
    addTracksMutation: (queryClient) => addTracksMutation(port, queryClient),
    removeTracksMutation: (playlistId) => removeTracksMutation(port, playlistId),
    CreatePlaylistModal,
    AddToPlaylistSheet,
  };
}
