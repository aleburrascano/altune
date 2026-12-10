import { useState } from 'react';
import { useInfiniteQuery } from '@tanstack/react-query';
import type { PlaylistResponse, TrackResponse } from '@shared/catalog';
import { playlistKeys, STALE, useAppMutation } from '@shared/query';
import { useLibraryPlaylists, useLibraryPort } from '@features/library/view/library/Provider';
import {
  pagedListControls,
  GROUP_PAGE_SIZE,
  nextGroupPageOffset,
} from '@features/library/core/listPaging';
import { useLoggedLibraryQueryFailure } from '@features/library/view/useLoggedLibraryQueryFailure';
import type { PlaylistSort } from '@features/library/core/library/view';

const NO_PLAYLISTS: readonly PlaylistResponse[] = [];

export interface PlaylistActionsState {
  playlists: readonly PlaylistResponse[];
  playlistsError: Error | null;
  isLoadingPlaylists: boolean;
  createModalVisible: boolean;
  setCreateModalVisible: (visible: boolean) => void;
  addToPlaylistTrack: TrackResponse | null;
  setAddToPlaylistTrack: (track: TrackResponse | null) => void;
  createPlaylist: (name: string) => void;
  createLoading: boolean;
  refetchPlaylists: () => void;
  isRefetchingPlaylists: boolean;
  loadMorePlaylists: () => void;
  isFetchingMorePlaylists: boolean;
  morePlaylistsFailed: boolean;
  retryMorePlaylists: () => void;
}

export function usePlaylistActions(sort: PlaylistSort = 'recent'): PlaylistActionsState {
  const port = useLibraryPort();
  const [createModalVisible, setCreateModalVisible] = useState(false);
  const [addToPlaylistTrack, setAddToPlaylistTrack] = useState<TrackResponse | null>(null);

  const {
    data: playlistsData,
    error,
    isLoading,
    isRefetching,
    refetch,
    isFetchingNextPage,
    isFetchNextPageError,
    hasNextPage,
    fetchNextPage,
  } = useInfiniteQuery({
    queryKey: playlistKeys.pagedBy(sort),
    initialPageParam: 0,
    queryFn: ({ pageParam, signal }) =>
      port.getPlaylists({ limit: GROUP_PAGE_SIZE, offset: pageParam, sort }, signal),
    getNextPageParam: (lastPage, _pages, lastOffset) =>
      nextGroupPageOffset(lastPage.items.length, lastOffset),
    staleTime: STALE.untilEvent,
  });
  const playlists =
    playlistsData === undefined ? NO_PLAYLISTS : playlistsData.pages.flatMap((page) => page.items);

  useLoggedLibraryQueryFailure(error, { chip: 'playlists', isSearching: false });

  const playlistPort = useLibraryPlaylists();
  const [attemptKeys] = useState(playlistPort.createAttemptKeys);
  const createMutation = useAppMutation(playlistPort.createMutation(attemptKeys));

  const controls = pagedListControls({
    hasNextPage,
    isFetchingNextPage,
    isFetchNextPageError,
    fetchNextPage,
    refetch,
  });

  return {
    playlists,
    playlistsError: playlists.length === 0 ? error : null,
    isLoadingPlaylists: isLoading,
    createModalVisible,
    setCreateModalVisible,
    addToPlaylistTrack,
    setAddToPlaylistTrack,
    createPlaylist: (name) =>
      createMutation.mutate(name, { onSuccess: () => setCreateModalVisible(false) }),
    createLoading: createMutation.isPending,
    refetchPlaylists: controls.refetch,
    isRefetchingPlaylists: isRefetching,
    loadMorePlaylists: controls.onEndReached,
    isFetchingMorePlaylists: isFetchingNextPage,
    morePlaylistsFailed: isFetchNextPageError,
    retryMorePlaylists: () => {
      void fetchNextPage();
    },
  };
}
