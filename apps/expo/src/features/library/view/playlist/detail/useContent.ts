import { useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { useOptimisticMutation } from '@shared/query';
import { playingLibraryTrackId, type PlaylistId, type TrackId } from '@shared/catalog';
import { useDetailHandoffs, type Navigator } from '@shared/navigation';
import { toPlaylistHero } from '@features/library/core/library/rows';
import {
  useLibraryPlayback,
  useLibraryPlaylists,
  useLibraryQueuePlayback,
} from '@features/library/view/library/Provider';
import { libraryNavigation } from '@features/library/view/library/navigation';
import { menuItems } from '@features/library/view/playlist/menuItems';
import type { PlaylistDetailModel } from '@features/library/view/playlist/detail/types';
import { useLibraryOffline } from '@features/library/view/library/useOffline';
import { usePlaylistDetail } from '@features/library/view/playlist/detail/useScreenQuery';
import {
  usePlaylistDelete,
  usePlaylistOfflineAction,
} from '@features/library/view/playlist/useMenu';
import { usePlaylistPlayback } from '@features/library/view/playlist/usePlayback';
import { usePlaylistRename } from '@features/library/view/playlist/useRename';
import { usePlaylistTrackRemoval } from '@features/library/view/playlist/track/useRemoval';
import { useRetryAcquisition } from '@features/library/view/useRetryAcquisition';
import { forTrack, useTrackRows } from '@features/library/view/track/useRows';
import { useTrackSelectionOverlay } from '@features/library/view/track/useOverlay';

export function usePlaylistDetailContent(
  playlistId: PlaylistId,
  router: Navigator,
): PlaylistDetailModel | null {
  const { data: detail, isRefetching, refetch } = usePlaylistDetail(playlistId);
  const queryClient = useQueryClient();
  const [addVisible, setAddVisible] = useState(false);
  const rename = usePlaylistRename(playlistId, detail?.name);
  const queue = useLibraryQueuePlayback();
  const { navigateToTrack } = libraryNavigation(router, useDetailHandoffs());
  const playlistName = detail?.name ?? '';
  const trackSelection = usePlaylistTrackRemoval({
    playlistId,
    playlist: { name: playlistName },
    queue,
    navigateToTrack,
  });
  const playback = usePlaylistPlayback(playlistId, detail, queue);
  const { source, rows, find } = useTrackRows(detail?.tracks);
  const playingTrackId = playingLibraryTrackId(useLibraryPlayback());
  const retry = useRetryAcquisition('playlist');
  const overlay = useTrackSelectionOverlay({
    controller: trackSelection,
    tracks: source,
    barVisible: trackSelection.selection.active,
  });
  const onDelete = usePlaylistDelete(playlistId, router);
  const { supported } = useLibraryOffline();
  const offlineAction = usePlaylistOfflineAction(source);
  const addMut = useOptimisticMutation(useLibraryPlaylists().addTracksMutation(queryClient));

  if (detail === undefined) return null;

  function onAddTracks(): void {
    setAddVisible(true);
  }
  function onCloseAdd(): void {
    setAddVisible(false);
  }
  return {
    router,
    hero: toPlaylistHero(detail),
    playlistName,
    rows,
    existingTrackIds: source.map((t) => t.id),
    refreshing: isRefetching,
    onRefresh: () => void refetch(),
    rename,
    onAddTracks,
    onCloseAdd,
    addVisible,
    menuItems: menuItems({ onAddTracks, rename }, onDelete, supported ? offlineAction : null),
    adding: addMut.isPending,
    onAdd: (trackIds: readonly TrackId[]) =>
      addMut.mutate({ playlistId, trackIds }, { onSuccess: onCloseAdd }),
    onPlayAll: playback.play,
    onShuffle: playback.shuffle,
    onPlayTrack: playback.playFrom,
    onOpenTrack: forTrack(find, navigateToTrack),
    onMoreTrack: forTrack(find, trackSelection.onTrackMore),
    selection: trackSelection.selection,
    retry,
    playingTrackId,
    overlay,
  };
}
