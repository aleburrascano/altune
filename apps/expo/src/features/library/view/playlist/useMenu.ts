import type { PlaylistId, TrackResponse } from '@shared/catalog';
import type { Navigator } from '@shared/navigation';
import { useAppMutation } from '@shared/query';
import { goBackOrToLibrary } from '@features/library/core/library/routes';
import type { ContextMenuItem } from '@shared/ui';
import {
  offlineEligibility,
  reportPinBatch,
  reportUnpinBatch,
  useLibraryOffline,
} from '@features/library/view/library/useOffline';
import { useLibraryPlaylists, useLibraryPort } from '@features/library/view/library/Provider';

const DELETE_PROMPT = {
  title: 'Delete Playlist',
  message: 'This cannot be undone.',
  confirmLabel: 'Delete',
};

export function usePlaylistDelete(playlistId: PlaylistId, navigator: Navigator): () => void {
  const deleteMut = useAppMutation(useLibraryPlaylists().deleteMutation(playlistId));
  const { confirmDestructive } = useLibraryPort();
  function onSuccess(): void {
    goBackOrToLibrary(navigator);
  }
  function onConfirm(): void {
    deleteMut.mutate(undefined, { onSuccess });
  }
  return () => confirmDestructive({ ...DELETE_PROMPT, onConfirm });
}

export function usePlaylistOfflineAction(tracks: readonly TrackResponse[]): ContextMenuItem {
  const offline = useLibraryOffline();
  const { showFailure } = useLibraryPort();
  const { downloadableIds, pinnedCount } = offlineEligibility(tracks, offline.statusOf);

  if (downloadableIds.length === 0) {
    return { label: 'Nothing to download yet', onPress: () => {} };
  }
  if (pinnedCount === downloadableIds.length) {
    return {
      label: 'Remove downloads',
      onPress: () => {
        void offline
          .unpinMany(downloadableIds)
          .then((batch) => reportUnpinBatch(showFailure, batch));
      },
    };
  }
  const remaining = downloadableIds.length - pinnedCount;
  return {
    label: pinnedCount > 0 ? `Download rest (${remaining})` : `Download all (${remaining})`,
    onPress: () => {
      void offline.pinMany(downloadableIds).then((batch) => reportPinBatch(showFailure, batch));
    },
  };
}
