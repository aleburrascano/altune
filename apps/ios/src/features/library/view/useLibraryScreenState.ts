import type { PlaybackState } from '@shared/catalog';
import { trackIdsOf } from '@features/library/core/libraryRows';
import type { LibraryQueueControls } from '@features/library/core/queueTypes';
import type { LibraryChip, SortKey } from '@features/library/core/libraryView';
import type { libraryNavigation } from '@features/library/view/libraryNavigation';
import type { PlaylistActionsState } from '@features/library/view/usePlaylistActions';
import type { useRetryAcquisition } from '@features/library/view/useRetryAcquisition';
import { useActiveLibraryView } from '@features/library/view/useActiveLibraryView';
import type { TrackSelectionController } from '@features/library/view/useTrackSelection';
import { useTrackSelectionOverlay } from '@features/library/view/useTrackSelectionOverlay';

interface LibraryScreenStateDeps {
  chip: LibraryChip;
  sortByChip: Record<LibraryChip, SortKey>;
  query: string;
  pl: PlaylistActionsState;
  navigation: ReturnType<typeof libraryNavigation>;
  trackSelection: TrackSelectionController;
  queue: LibraryQueueControls;
  playback: PlaybackState;
  retryMutation: ReturnType<typeof useRetryAcquisition>;
}

function addSheetLabel(pl: PlaylistActionsState): string {
  const track = pl.addToPlaylistTrack;
  return track != null ? `${track.title} — ${track.artist}` : '';
}

export function useLibraryScreenState(deps: LibraryScreenStateDeps) {
  const { chip, sortByChip, query, pl, navigation, trackSelection, queue, playback } = deps;
  const { active, tracks, playlists } = useActiveLibraryView(chip, sortByChip, query, {
    pl,
    navigation,
    selection: trackSelection.selection,
    queue,
    playback,
    retryMutation: deps.retryMutation,
    onTrackMore: trackSelection.onTrackMore,
  });
  const selectionOverlay = useTrackSelectionOverlay({
    controller: trackSelection,
    tracks,
    barVisible: trackSelection.selection.active && chip === 'tracks',
  });
  const addSheet = {
    visible: pl.addToPlaylistTrack != null,
    label: addSheetLabel(pl),
    resolveTrackIds: () => Promise.resolve(trackIdsOf(pl.addToPlaylistTrack)),
    onClose: () => pl.setAddToPlaylistTrack(null),
  };
  return { active, hasPlaylists: playlists.length > 0, selectionOverlay, addSheet };
}
