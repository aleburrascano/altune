import type { TrackId } from '@shared/catalog';
import { deviceFileStore } from '@shared/files';
import { systemRandom } from '@shared/id';
import { monotonicNow } from '@shared/timing';
import { createOffline } from '@features/offline';
import { httpOfflinePort } from '@testing/test/api';
import { testLifecycle, testTelemetry } from '@testing/test/services';

export const testOffline = createOffline({
  port: httpOfflinePort,
  now: monotonicNow,
  random: systemRandom,
  onSignOut: testLifecycle.onSignOut,
  onIdentityChange: testLifecycle.onIdentityChange,
  fileStore: deviceFileStore,
  telemetry: testTelemetry,
});

afterAll(() => {
  testOffline.dispose();
});

type PinnedState = ReturnType<typeof testOffline.pinnedStore.getState>;

export type PinnedEntry = PinnedState['entries'][string];

export type UnpinBatchResult = Awaited<ReturnType<PinnedState['unpinMany']>>;

export function readyEntry(trackId: TrackId, uri: string): PinnedEntry {
  return { trackId, status: 'ready', uri };
}

export const libraryPinned = {
  supported: testOffline.supported,
  store: testOffline.pinnedStore,
};

export const settingsPinned = {
  supported: testOffline.supported,
  store: testOffline.pinnedStore,
  bytes: testOffline.pinnedBytes,
};
