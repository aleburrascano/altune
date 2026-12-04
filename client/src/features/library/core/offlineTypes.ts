import type { StoreApi } from 'zustand';

import type { TrackId } from '@shared/catalog';

export type PinnedStatus = 'queued' | 'downloading' | 'ready' | 'failed';

export type PinAdmission = 'accepted' | 'storage-full';

export interface PinBatchResult {
  requested: number;
  failed: number;
  refused?: 'storage-full';
}

export interface UnpinBatchResult {
  requested: number;
  failed: number;
}

export interface PinnedState {
  entries: Record<string, { status: PinnedStatus }>;
  pin: (trackId: TrackId) => PinAdmission;
  unpin: (trackId: TrackId) => void;
  pinMany: (trackIds: readonly TrackId[]) => Promise<PinBatchResult>;
  unpinMany: (trackIds: readonly TrackId[]) => Promise<UnpinBatchResult>;
}

export type PinnedStore = Pick<StoreApi<PinnedState>, 'getState' | 'getInitialState' | 'subscribe'>;

export interface LibraryOfflineSlot {
  supported: boolean;
  store: PinnedStore;
}
