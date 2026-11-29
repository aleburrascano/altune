import type { TrackId } from '@shared/catalog';

import type { PinnedStore } from '@features/offline/core/pinnedState';

export interface ResolvedAudio {
  trackId: string;
  url: string;
  version: string;
}

export interface OfflinePort {
  fetchAudioUrls(trackIds: string[]): Promise<ResolvedAudio[]>;
}

export interface Offline {
  usePinnedStore: PinnedStore;
  supported: boolean;
  pinnedBytes: () => number;
  resolvePinnedUri: (trackId: TrackId, expectedVersion?: string) => string | undefined;
  repinIfPinned: (trackId: TrackId) => void;
  dispose: () => void;
}
