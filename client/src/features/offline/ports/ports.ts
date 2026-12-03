import type { TrackId } from '@shared/catalog';

import type { PinnedStore } from '@features/offline/core/pinnedState';

export interface ResolvedAudio {
  trackId: TrackId;
  url: string;
  version: string;
}

export interface OfflinePort {
  fetchAudioUrls(trackIds: readonly TrackId[]): Promise<ResolvedAudio[]>;
}

export interface Offline {
  usePinnedStore: PinnedStore;
  supported: boolean;
  pinnedBytes: () => number;
  resolvePinnedUri: (trackId: TrackId, expectedVersion?: string) => string | undefined;
  repinIfPinned: (trackId: TrackId) => void;
  dispose: () => void;
}
