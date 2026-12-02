import type { LibraryPlaylists } from '@features/library';
import {
  AddToPlaylistSheet,
  CreatePlaylistModal,
  useAddTracksToPlaylist,
  useCreatePlaylist,
  useDeletePlaylist,
  useRemoveTracksFromPlaylist,
  useRenamePlaylist,
} from '@features/playlists';

export const libraryPlaylists: LibraryPlaylists = {
  useCreatePlaylist,
  useRenamePlaylist,
  useDeletePlaylist,
  useAddTracksToPlaylist,
  useRemoveTracksFromPlaylist,
  CreatePlaylistModal,
  AddToPlaylistSheet,
};
