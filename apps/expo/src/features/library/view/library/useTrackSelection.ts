import type { LibraryQueueControls } from '@features/library/core/queueTypes';
import type { TrackId, TrackResponse } from '@shared/catalog';
import { countLabel } from '@shared/ui';
import type { LibraryPort } from '@features/library/ports/ports';
import { useLibraryPort } from '@features/library/view/library/Provider';
import { useDeleteTrack, useDeleteTracks } from '@features/library/view/useDeleteTracks';
import type { libraryNavigation } from '@features/library/view/library/navigation';
import type { PlaylistActionsState } from '@features/library/view/playlist/useActions';
import {
  useTrackSelection,
  type TrackSelectionController,
} from '@features/library/view/track/useSelection';

interface Deps {
  queue: LibraryQueueControls;
  navigation: ReturnType<typeof libraryNavigation>;
  pl: PlaylistActionsState;
}

const REMOVE_TITLE = 'Remove from Library';

type ConfirmDestructive = LibraryPort['confirmDestructive'];

function confirmRemove(
  confirmDestructive: ConfirmDestructive,
  message: string,
  onConfirm: () => void,
): void {
  confirmDestructive({ title: REMOVE_TITLE, message, confirmLabel: 'Remove', onConfirm });
}

function removeTrackDanger(
  confirmDestructive: ConfirmDestructive,
  track: TrackResponse,
  remove: (id: TrackId) => void,
) {
  const message = `Remove "${track.title}" from your library?`;
  return {
    label: REMOVE_TITLE,
    onPress: () => confirmRemove(confirmDestructive, message, () => remove(track.id)),
  };
}

function removeManyDanger(
  confirmDestructive: ConfirmDestructive,
  removeMany: (ids: readonly TrackId[]) => void,
) {
  function onRemove(ids: readonly TrackId[], clear: () => void): void {
    const message = `Remove ${ids.length} ${countLabel(ids.length, 'track')} from your library?`;
    confirmRemove(confirmDestructive, message, () => {
      removeMany(ids);
      clear();
    });
  }
  return { label: 'Remove', onRemove };
}

function useRemovalDanger() {
  const { confirmDestructive } = useLibraryPort();
  const deleteOne = useDeleteTrack();
  const deleteMany = useDeleteTracks();
  return {
    trackDanger: (track: TrackResponse) =>
      removeTrackDanger(confirmDestructive, track, deleteOne.mutate),
    selectionDanger: removeManyDanger(confirmDestructive, deleteMany.mutate),
  };
}

export function useLibraryTrackSelection(deps: Deps): TrackSelectionController {
  const { queue, navigation, pl } = deps;
  const { showFailure } = useLibraryPort();
  return useTrackSelection({
    queue,
    onViewDetails: navigation.navigateToTrack,
    onAddTrackToPlaylist: (track) => pl.setAddToPlaylistTrack(track),
    showFailure,
    ...useRemovalDanger(),
  });
}
