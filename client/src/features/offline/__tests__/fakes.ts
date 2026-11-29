import { onIdentityChange, onSignOut } from '@shared/session';
import { httpOfflinePort } from '@features/offline/adapters/http/offlineHttp';
import { createPinnedFiles } from '@features/offline/adapters/storage/pinnedFiles';
import { createPinnedIndex } from '@features/offline/adapters/storage/pinnedIndex';
import { createOffline, type OfflineDeps } from '@features/offline/shell/pinnedStore';

export function createTestOffline(overrides: Partial<OfflineDeps> = {}) {
  const files = createPinnedFiles();
  const index = createPinnedIndex();
  const offline = createOffline({
    port: httpOfflinePort,
    now: () => performance.now(),
    random: () => Math.random(),
    onSignOut,
    onIdentityChange,
    files,
    index,
    ...overrides,
  });
  return { offline, files, index };
}
