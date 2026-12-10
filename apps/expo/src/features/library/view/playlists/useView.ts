import { createElement } from 'react';
import { findById, toPlaylistTile } from '@features/library/core/library/rows';
import type { PlaylistResponse } from '@shared/catalog';
import type { PlaylistActionsState } from '@features/library/view/playlist/useActions';
import {
  type ListPaging,
  type ListRefresh,
  PLAYLIST_SORT_OPTIONS,
} from '@features/library/core/library/view';
import { type ActiveView } from '@features/library/view/library/ListParts';
import { PlaylistsGrid } from '@features/library/view/playlists/Grid';

interface PlaylistsViewDeps {
  pl: PlaylistActionsState;
  onPlaylistPress: (playlist: PlaylistResponse) => void;
}

interface PlaylistsView {
  view: ActiveView;
  playlists: readonly PlaylistResponse[];
}

export function usePlaylistsView({ pl, onPlaylistPress }: PlaylistsViewDeps): PlaylistsView {
  const playlists = pl.playlists;
  const tiles = playlists.map(toPlaylistTile);

  const refresh: ListRefresh = {
    refreshing: pl.isRefetchingPlaylists,
    onRefresh: pl.refetchPlaylists,
  };

  const paging: ListPaging = {
    onEndReached: pl.loadMorePlaylists,
    isFetchingNextPage: pl.isFetchingMorePlaylists,
    nextPageFailed: pl.morePlaylistsFailed,
    onRetryNextPage: pl.retryMorePlaylists,
  };

  return {
    playlists,
    view: {
      count: playlists.length,
      noun: 'playlist',
      options: PLAYLIST_SORT_OPTIONS,
      isLoading: false,
      error: pl.playlistsError,
      onRetry: pl.refetchPlaylists,
      content: createElement(PlaylistsGrid, {
        playlists: tiles,
        refresh,
        onPlaylistPress: (playlistId) => {
          const playlist = findById(playlists, playlistId);
          if (playlist !== undefined) onPlaylistPress(playlist);
        },
        onCreatePress: () => pl.setCreateModalVisible(true),
        paging,
      }),
    },
  };
}
