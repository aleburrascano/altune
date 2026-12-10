import { toPlaylistTile, type PlaylistTileData } from '@features/library/core/libraryRows';
import { usePlaylistActions } from '@features/library/view/usePlaylistActions';

interface SidebarPlaylistsState {
  playlists: readonly PlaylistTileData[];
  playlistsError: Error | null;
  isLoadingPlaylists: boolean;
  refetchPlaylists: () => void;
}

export function useSidebarPlaylists(): SidebarPlaylistsState {
  const actions = usePlaylistActions();
  return {
    playlists: actions.playlists.map(toPlaylistTile),
    playlistsError: actions.playlistsError,
    isLoadingPlaylists: actions.isLoadingPlaylists,
    refetchPlaylists: actions.refetchPlaylists,
  };
}
