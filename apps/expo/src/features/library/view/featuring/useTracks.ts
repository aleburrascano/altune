import type { ContextMenuItem, MenuAnchor } from '@shared/ui';
import {
  buildPlayableQueue,
  playingLibraryTrackId,
  trackToDiscoveryResult,
  type TrackResponse,
} from '@shared/catalog';
import type { TrackRowHandlers } from '@features/library/view/trackRowHandlers';
import { useDetailHandoffs, type Navigator } from '@shared/navigation';
import type { FeaturingDetailRoute } from '@features/library/core/library/routes';
import {
  useLibraryPlayback,
  useLibraryPort,
  useLibraryQueuePlayback,
} from '@features/library/view/library/Provider';
import { useDeleteTrack } from '@features/library/view/useDeleteTracks';
import {
  featuredArtistOf,
  useTracksFeaturing,
  type FeaturingParams,
} from '@features/library/view/featuring/useArtist';
import { useRetryAcquisition } from '@features/library/view/useRetryAcquisition';
import { useTrackMenu } from '@features/library/view/track/useMenu';
import { forTrack, useTrackRows } from '@features/library/view/track/useRows';

const NO_MENU_ITEMS: readonly ContextMenuItem[] = [];

interface FeaturingTrackMenu {
  visible: boolean;
  anchor: MenuAnchor | undefined;
  items: readonly ContextMenuItem[];
  onClose: () => void;
}

export function useFeaturingTracks(
  params: FeaturingParams,
  router: Navigator,
  detailPath: FeaturingDetailRoute,
) {
  const artist = featuredArtistOf(params);
  const linkIsIncomplete = artist.name === '' && artist.mbid === null && artist.deezer_id === null;
  const {
    data: featuring,
    error,
    isLoading,
    isError,
    isRefetching,
    refetch,
  } = useTracksFeaturing(artist);
  const { source, rows, find } = useTrackRows(featuring?.items);
  const deleteMutation = useDeleteTrack();
  const { showFailure } = useLibraryPort();
  const retryMutation = useRetryAcquisition('featuring');
  const playingId = playingLibraryTrackId(useLibraryPlayback());
  const queue = useLibraryQueuePlayback();
  const handoffs = useDetailHandoffs();

  function openTrackDetail(track: TrackResponse): void {
    router.push(handoffs.href(detailPath, trackToDiscoveryResult(track)));
  }

  const menu = useTrackMenu({
    queue,
    onViewDetails: openTrackDetail,
    trackDanger: (track) => ({
      label: 'Remove from Library',
      onPress: () => deleteMutation.mutate(track.id),
    }),
    showFailure,
  });

  const handlers: TrackRowHandlers = {
    onPlay: (trackId) => {
      const { playable, startIndex } = buildPlayableQueue(source, trackId);
      queue.playFromList(playable, startIndex, { kind: 'library' });
    },
    onPress: forTrack(find, openTrackDetail),
    onMore: forTrack(find, menu.onTrackMore),
    onRetry: (trackId) => retryMutation.mutate(trackId),
    isRetrying: retryMutation.isInFlight,
    isPlaying: (id) => id === playingId,
  };

  const trackMenu: FeaturingTrackMenu = {
    visible: menu.trackAction != null,
    anchor: menu.trackAction?.anchor,
    items: menu.trackAction != null ? menu.trackMenuItems(menu.trackAction.track) : NO_MENU_ITEMS,
    onClose: menu.closeTrackMenu,
  };

  return {
    artistName: artist.name,
    linkIsIncomplete,
    query: { error, isLoading, isError, isRefetching, refetch },
    rows,
    isEmpty: source.length === 0,
    handlers,
    trackMenu,
  };
}
