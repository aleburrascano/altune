import { toPlaylistTile, type PlaylistTileData } from '@features/library/core/library/rows';
import { usePlaylistActions } from '@features/library/view/playlist/useActions';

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
