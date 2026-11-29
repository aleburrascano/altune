import type { TrackId } from '@shared/catalog';

export type PinnedStatus = 'queued' | 'downloading' | 'ready' | 'failed';

export type PinAdmission = 'accepted' | 'storage-full';

export type PinBatchResult = { requested: number; failed: number; refused?: 'storage-full' };

export type UnpinBatchResult = { requested: number; failed: number };

export interface PinnedState {
  entries: Record<string, { status: PinnedStatus }>;
  pin: (trackId: TrackId) => PinAdmission;
  unpin: (trackId: TrackId) => void;
  pinMany: (trackIds: TrackId[]) => Promise<PinBatchResult>;
  unpinMany: (trackIds: TrackId[]) => Promise<UnpinBatchResult>;
}

export interface PinnedStore {
  <Selected>(select: (state: PinnedState) => Selected): Selected;
  getState: () => PinnedState;
}

export interface LibraryOfflineSlot {
  supported: boolean;
  store: PinnedStore;
}
