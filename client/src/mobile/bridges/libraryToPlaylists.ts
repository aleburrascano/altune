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

export function libraryPlaylists(port: PlaylistsPort): LibraryPlaylists {
  return {
    createAttemptKeys,
    createMutation: (keys) => createPlaylistMutation(port, keys),
    renameMutation: (playlistId) => renamePlaylistMutation(port, playlistId),
    deleteMutation: (playlistId) => deletePlaylistMutation(port, playlistId),
    addTracksMutation: (queryClient) => addTracksMutation(port, queryClient),
    removeTracksMutation: (playlistId) => removeTracksMutation(port, playlistId),
    CreatePlaylistModal,
    AddToPlaylistSheet,
  };
}
