import { createElement, useEffect } from 'react';
import type { PlaylistResponse } from '@shared/catalog';
import type { PlaylistActionsState } from '@features/library/view/usePlaylistActions';
import {
  type ListPaging,
  type ListRefresh,
  PLAYLIST_SORT_OPTIONS,
  type SortKey,
} from '@features/library/core/libraryView';
import { type ActiveView } from '@features/library/view/LibraryListParts';
import { PlaylistsGrid } from '@features/library/view/PlaylistsGrid';

interface PlaylistsViewDeps {
  pl: PlaylistActionsState;
  sort: SortKey;
  onPlaylistPress: (playlist: PlaylistResponse) => void;
}

interface PlaylistsView {
  view: ActiveView;
  playlists: readonly PlaylistResponse[];
}

function createdAtMillis(playlist: PlaylistResponse): number {
  const millis = Date.parse(playlist.created_at);
  return Number.isNaN(millis) ? Number.NEGATIVE_INFINITY : millis;
}

function sortPlaylistsByKey(
  playlists: readonly PlaylistResponse[],
  key: SortKey,
): PlaylistResponse[] {
  const sorted = [...playlists];
  if (key === 'az') {
    return sorted.sort((a, b) => a.name.localeCompare(b.name));
  }
  return sorted.sort((a, b) => Math.sign(createdAtMillis(b) - createdAtMillis(a)) || 0);
}

export function usePlaylistsView({ pl, sort, onPlaylistPress }: PlaylistsViewDeps): PlaylistsView {
  const playlists = sortPlaylistsByKey(pl.playlists, sort);

  const { loadMorePlaylists: loadRemainingPlaylists, isFetchingMorePlaylists } = pl;
  const loadedCount = pl.playlists.length;
  useEffect(() => {
    if (sort === 'az') loadRemainingPlaylists();
  }, [sort, loadedCount, isFetchingMorePlaylists, loadRemainingPlaylists]);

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
        playlists,
        refresh,
        onPlaylistPress,
        onCreatePress: () => pl.setCreateModalVisible(true),
        paging,
      }),
    },
  };
}
