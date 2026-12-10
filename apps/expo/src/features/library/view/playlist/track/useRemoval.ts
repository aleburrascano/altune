import type { LibraryQueueControls } from '@features/library/core/queueTypes';
import type { PlaylistId, TrackId, TrackResponse } from '@shared/catalog';
import { countLabel } from '@shared/ui';
import { useOptimisticMutation } from '@shared/query';
import { useLibraryPlaylists, useLibraryPort } from '@features/library/view/library/Provider';
import type { PlaylistMutation } from '@features/library/view/library/playlists';
import type { LibraryPort } from '@features/library/ports/ports';
import type { libraryNavigation } from '@features/library/view/library/navigation';
import {
  useTrackSelection,
  type TrackSelectionController,
  type TrackSelectionOptions,
} from '@features/library/view/track/useSelection';

interface PlaylistTrackRemovalArgs {
  playlistId: PlaylistId;
  playlist: { name: string };
  queue: LibraryQueueControls;
  navigateToTrack: ReturnType<typeof libraryNavigation>['navigateToTrack'];
}

type RemoveMutation = PlaylistMutation<readonly TrackId[]>;

function removalMessage(count: number, playlistName: string): string {
  return `Remove ${count} ${countLabel(count, 'track')} from ${playlistName}?`;
}

type ConfirmDestructive = LibraryPort['confirmDestructive'];

function confirmRemoval(
  confirmDestructive: ConfirmDestructive,
  message: string,
  onConfirm: () => void,
): void {
  confirmDestructive({ title: 'Remove from Playlist', message, confirmLabel: 'Remove', onConfirm });
}

function trackDanger(removeMut: RemoveMutation): TrackSelectionOptions['trackDanger'] {
  return (track: TrackResponse) => ({
    label: 'Remove from Playlist',
    onPress: () => removeMut.mutate([track.id]),
  });
}

function removeSelected(
  removeMut: RemoveMutation,
  ids: readonly TrackId[],
  clear: () => void,
): () => void {
  return () => {
    removeMut.mutate(ids);
    clear();
  };
}

function confirmSelected(
  confirmDestructive: ConfirmDestructive,
  playlistName: string,
  removeMut: RemoveMutation,
  ids: readonly TrackId[],
  clear: () => void,
): void {
  confirmRemoval(
    confirmDestructive,
    removalMessage(ids.length, playlistName),
    removeSelected(removeMut, ids, clear),
  );
}

function selectionDanger(
  confirmDestructive: ConfirmDestructive,
  playlistName: string,
  removeMut: RemoveMutation,
): TrackSelectionOptions['selectionDanger'] {
  function onRemove(ids: readonly TrackId[], clear: () => void): void {
    confirmSelected(confirmDestructive, playlistName, removeMut, ids, clear);
  }
  return { label: 'Remove', onRemove };
}

export function usePlaylistTrackRemoval(args: PlaylistTrackRemovalArgs): TrackSelectionController {
  const removeMut = useOptimisticMutation(
    useLibraryPlaylists().removeTracksMutation(args.playlistId),
  );
  const { showFailure, confirmDestructive } = useLibraryPort();
  return useTrackSelection({
    queue: args.queue,
    onViewDetails: args.navigateToTrack,
    trackDanger: trackDanger(removeMut),
    selectionDanger: selectionDanger(confirmDestructive, args.playlist.name, removeMut),
    showFailure,
  });
}
