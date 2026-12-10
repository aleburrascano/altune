import { deviceFileStore, type FileStore } from '@shared/files';
import { systemRandom } from '@shared/id';
import { onIdentityChange, onSignOut, testTelemetry } from '@testing/test/services';
import { monotonicNow } from '@shared/timing';
import { httpOfflinePort } from '@testing/test/api';
import { createPinnedFiles } from '@features/offline/adapters/storage/pinnedFiles';
import { createPinnedIndex } from '@features/offline/adapters/storage/pinnedIndex';
import { createOffline, type OfflineDeps } from '@features/offline/shell/pinnedStore';

export function createTestOffline(
  overrides: Partial<OfflineDeps> = {},
  fileStore: FileStore = deviceFileStore,
) {
  const files = createPinnedFiles(fileStore);
  const index = createPinnedIndex(fileStore);
  const offline = createOffline({
    port: httpOfflinePort,
    now: monotonicNow,
    random: systemRandom,
    onSignOut,
    onIdentityChange,
    fileStore,
    telemetry: testTelemetry,
    files,
    index,
    ...overrides,
  });
  return { offline, files, index };
}
