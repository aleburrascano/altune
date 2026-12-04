import type { LibraryQueueControls } from '@features/library/core/queueTypes';
import type { TrackResponse, PlaylistResponse, PlaybackState } from '@shared/catalog';
import type { MenuAnchor } from '@shared/ui';
import { useLibraryPort } from '@features/library/view/LibraryProvider';
import { useAlbumsView, useArtistsView } from '@features/library/view/useGroupViews';
import type { libraryNavigation } from '@features/library/view/libraryNavigation';
import type { PlaylistActionsState } from '@features/library/view/usePlaylistActions';
import { usePlaylistsView } from '@features/library/view/usePlaylistsView';
import type { useRetryAcquisition } from '@features/library/view/useRetryAcquisition';
import type { Selection } from '@features/library/view/useSelection';
import { useTracksView } from '@features/library/view/useTracksView';
import type { LibraryChip, SortKey } from '@features/library/core/libraryView';
import type { ActiveView } from '@features/library/view/LibraryListParts';

interface ActiveLibraryViewDeps {
  pl: PlaylistActionsState;
  navigation: ReturnType<typeof libraryNavigation>;
  selection: Selection;
  queue: LibraryQueueControls;
  playback: PlaybackState;
  retryMutation: ReturnType<typeof useRetryAcquisition>;
  onTrackMore: (track: TrackResponse, anchor: MenuAnchor) => void;
}

interface ActiveLibraryView {
  active: ActiveView;
  tracks: readonly TrackResponse[];
  playlists: readonly PlaylistResponse[];
  shuffleWholeLibrary: () => Promise<void>;
}

export function useActiveLibraryView(
  chip: LibraryChip,
  sortByChip: Record<LibraryChip, SortKey>,
  query: string,
  deps: ActiveLibraryViewDeps,
): ActiveLibraryView {
  const { pl, navigation, selection, queue, playback, retryMutation, onTrackMore } = deps;
  const { showFailure } = useLibraryPort();

  const tracksView = useTracksView({
    query,
    sort: sortByChip.tracks,
    isActive: chip === 'tracks',
    selection,
    queue,
    playback,
    retryMutation,
    onTrackPress: navigation.navigateToTrack,
    onTrackMore,
    showFailure,
  });

  const albumsView = useAlbumsView({
    query,
    sort: sortByChip.albums,
    isActive: chip === 'albums',
    onAlbumPress: navigation.navigateToAlbum,
  });

  const artistsView = useArtistsView({
    query,
    sort: sortByChip.artists,
    isActive: chip === 'artists',
    onArtistPress: navigation.navigateToArtist,
  });

  const playlistsView = usePlaylistsView({
    pl,
    sort: sortByChip.playlists,
    onPlaylistPress: navigation.navigateToPlaylist,
  });

  const viewByChip: Record<LibraryChip, ActiveView> = {
    playlists: playlistsView.view,
    tracks: tracksView.view,
    albums: albumsView,
    artists: artistsView,
  };

  return {
    active: viewByChip[chip],
    tracks: tracksView.tracks,
    playlists: playlistsView.playlists,
    shuffleWholeLibrary: tracksView.shuffleWholeLibrary,
  };
}
