import type { Offline } from '@features/offline';
import type { SettingsDownloads } from '@features/settings';

export function settingsDownloads(offline: Offline): SettingsDownloads {
  return {
    supported: offline.supported,
    store: offline.usePinnedStore,
    bytes: offline.pinnedBytes,
  };
}
