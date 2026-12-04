import type { SessionLifecycle } from '@shared/session';
import type { ShowFailureAlert } from '@shared/ui';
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

export function libraryPlaylists(
  port: PlaylistsPort,
  session: SessionLifecycle,
  showFailure: ShowFailureAlert,
): LibraryPlaylists {
  return {
    createAttemptKeys,
    createMutation: (keys) => createPlaylistMutation(session, port, keys, showFailure),
    renameMutation: (playlistId) => renamePlaylistMutation(port, playlistId),
    deleteMutation: (playlistId) => deletePlaylistMutation(session, port, playlistId, showFailure),
    addTracksMutation: (queryClient) => addTracksMutation(port, queryClient, showFailure),
    removeTracksMutation: (playlistId) => removeTracksMutation(port, playlistId),
    CreatePlaylistModal,
    AddToPlaylistSheet,
  };
}
