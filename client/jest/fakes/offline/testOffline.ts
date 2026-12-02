import type { TrackId } from '@shared/catalog';
import { systemRandom } from '@shared/id';
import { onIdentityChange, onSignOut } from '@shared/session';
import { monotonicNow } from '@shared/timing';
import { createOffline, httpOfflinePort } from '@features/offline';

export const testOffline = createOffline({
  port: httpOfflinePort,
  now: monotonicNow,
  random: systemRandom,
  onSignOut,
  onIdentityChange,
});

afterAll(() => {
  testOffline.dispose();
});

type PinnedState = ReturnType<typeof testOffline.usePinnedStore.getState>;

export type PinnedEntry = PinnedState['entries'][string];

export type UnpinBatchResult = Awaited<ReturnType<PinnedState['unpinMany']>>;

export function readyEntry(trackId: TrackId, uri: string): PinnedEntry {
  return { trackId, status: 'ready', uri };
}

export const libraryPinned = {
  supported: testOffline.supported,
  store: testOffline.usePinnedStore,
};

export const settingsPinned = {
  supported: testOffline.supported,
  store: testOffline.usePinnedStore,
  bytes: testOffline.pinnedBytes,
};
