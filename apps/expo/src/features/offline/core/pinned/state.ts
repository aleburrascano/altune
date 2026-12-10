import type { StoreApi, UseBoundStore } from 'zustand';
import type { TrackId } from '@shared/catalog';

import type { EntriesChange, PinnedEntry } from '@features/offline/core/pinned/entry';

type PinAdmission = 'accepted' | 'storage-full';

export interface PinBatchResult {
  requested: number;
  failed: number;
  refused?: 'storage-full';
}

interface UnpinBatchResult {
  requested: number;
  failed: number;
}

type UnpinAllOutcome = 'all-removed' | 'partial';

export interface PinnedState {
  entries: Record<string, PinnedEntry>;
  lastChange: EntriesChange | undefined;
  queue: readonly TrackId[];
  isWorking: boolean;
  lastUnpinAll: UnpinAllOutcome | undefined;
  pin: (trackId: TrackId) => PinAdmission;
  pinMany: (trackIds: readonly TrackId[]) => Promise<PinBatchResult>;
  unpin: (trackId: TrackId) => void;
  unpinMany: (trackIds: readonly TrackId[]) => Promise<UnpinBatchResult>;
  unpinAll: () => UnpinAllOutcome;
  reconcile: () => void;
}

export type PinnedStore = UseBoundStore<StoreApi<PinnedState>>;
