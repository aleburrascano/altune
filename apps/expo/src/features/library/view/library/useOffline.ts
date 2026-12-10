import { useStore } from 'zustand';
import type { TrackId, TrackResponse } from '@shared/catalog';
import type {
  PinAdmission,
  PinBatchResult,
  PinnedStatus,
  UnpinBatchResult,
} from '@features/library/core/offlineTypes';
import { useLibraryOfflineSlot } from '@features/library/view/library/Provider';
import type { FailureAlert } from '@shared/ui';
import type { ShowFailure } from '@features/library/core/errors';
import { isReady } from '@shared/catalog';

export interface LibraryOffline {
  supported: boolean;
  statusOf: (trackId: TrackId) => PinnedStatus | undefined;
  pin: (trackId: TrackId) => PinAdmission;
  unpin: (trackId: TrackId) => void;
  pinMany: (trackIds: readonly TrackId[]) => Promise<PinBatchResult>;
  unpinMany: (trackIds: readonly TrackId[]) => Promise<UnpinBatchResult>;
}

export function useLibraryOffline(): LibraryOffline {
  const { supported, store } = useLibraryOfflineSlot();
  const entries = useStore(store, (s) => s.entries);
  const pin = useStore(store, (s) => s.pin);
  const unpin = useStore(store, (s) => s.unpin);
  const pinMany = useStore(store, (s) => s.pinMany);
  const unpinMany = useStore(store, (s) => s.unpinMany);
  function statusOf(trackId: TrackId) {
    return supported ? entries[trackId]?.status : undefined;
  }
  return { supported, statusOf, pin, unpin, pinMany, unpinMany };
}

export function usePinnedStatus(trackId: TrackId): PinnedStatus | undefined {
  const { supported, store } = useLibraryOfflineSlot();
  const status = useStore(store, (s) => s.entries[trackId]?.status);
  return supported ? status : undefined;
}

interface OfflineEligibility {
  downloadableIds: readonly TrackId[];
  pinnedCount: number;
  allPinned: boolean;
}

export function offlineEligibility(
  tracks: readonly TrackResponse[],
  statusOf: LibraryOffline['statusOf'],
): OfflineEligibility {
  const downloadableIds: TrackId[] = [];
  for (const t of tracks) {
    if (isReady(t.acquisition_status)) downloadableIds.push(t.id);
  }
  const pinnedCount = downloadableIds.filter((id) => statusOf(id) === 'ready').length;
  const allPinned = downloadableIds.length > 0 && pinnedCount === downloadableIds.length;
  return { downloadableIds, pinnedCount, allPinned };
}

function pinBatchFailedAlert({ requested, failed }: PinBatchResult): FailureAlert {
  return {
    surface: 'library.pin_batch',
    title: 'Some downloads failed',
    message: `${failed} of ${requested} downloads failed. Retry them from each track's menu.`,
  };
}

export function reportPinBatch(showFailure: ShowFailure, batch: PinBatchResult): void {
  if (batch.refused === 'storage-full') return reportStorageFull(showFailure);
  if (batch.failed === 0) return;
  showFailure(pinBatchFailedAlert(batch));
}

function unpinBatchFailedAlert({ requested, failed }: UnpinBatchResult): FailureAlert {
  return {
    surface: 'library.unpin_batch',
    title: 'Some downloads remain',
    message: `${failed} of ${requested} downloads could not be removed. Try removing them again.`,
  };
}

export function reportUnpinBatch(showFailure: ShowFailure, batch: UnpinBatchResult): void {
  if (batch.failed === 0) return;
  showFailure(unpinBatchFailedAlert(batch));
}

export function reportStorageFull(showFailure: ShowFailure): void {
  showFailure({
    surface: 'library.storage_full',
    title: 'Not enough storage',
    message:
      'Downloads are paused because storage is full. Remove some downloads or free up space, then try again.',
  });
}
