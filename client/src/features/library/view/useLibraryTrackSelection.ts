import type { LibraryQueueControls } from '@features/library/core/queueTypes';
import type { TrackId, TrackResponse } from '@shared/catalog';
import { countLabel, confirmDestructive, showFailureAlert } from '@shared/ui';
import { useDeleteTrack, useDeleteTracks } from '@features/library/view/useDeleteTracks';
import type { libraryNavigation } from '@features/library/view/libraryNavigation';
import type { PlaylistActionsState } from '@features/library/view/usePlaylistActions';
import {
  useTrackSelection,
  type TrackSelectionController,
} from '@features/library/view/useTrackSelection';

interface Deps {
  queue: LibraryQueueControls;
  navigation: ReturnType<typeof libraryNavigation>;
  pl: PlaylistActionsState;
}

const REMOVE_TITLE = 'Remove from Library';

function confirmRemove(message: string, onConfirm: () => void): void {
  confirmDestructive({ title: REMOVE_TITLE, message, confirmLabel: 'Remove', onConfirm });
}

function removeTrackDanger(track: TrackResponse, remove: (id: TrackId) => void) {
  const message = `Remove "${track.title}" from your library?`;
  return { label: REMOVE_TITLE, onPress: () => confirmRemove(message, () => remove(track.id)) };
}

function removeManyDanger(removeMany: (ids: readonly TrackId[]) => void) {
  function onRemove(ids: readonly TrackId[], clear: () => void): void {
    const message = `Remove ${ids.length} ${countLabel(ids.length, 'track')} from your library?`;
    confirmRemove(message, () => {
      removeMany(ids);
      clear();
    });
  }
  return { label: 'Remove', onRemove };
}

function useRemovalDanger() {
  const deleteOne = useDeleteTrack();
  const deleteMany = useDeleteTracks();
  return {
    trackDanger: (track: TrackResponse) => removeTrackDanger(track, deleteOne.mutate),
    selectionDanger: removeManyDanger(deleteMany.mutate),
  };
}

export function useLibraryTrackSelection(deps: Deps): TrackSelectionController {
  const { queue, navigation, pl } = deps;
  return useTrackSelection({
    queue,
    onViewDetails: navigation.navigateToTrack,
    onAddTrackToPlaylist: (track) => pl.setAddToPlaylistTrack(track),
    showFailure: showFailureAlert,
    ...useRemovalDanger(),
  });
}
