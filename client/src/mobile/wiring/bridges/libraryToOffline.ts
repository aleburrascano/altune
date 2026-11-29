import type { LibraryOfflineSlot } from '@features/library';
import type { Offline } from '@features/offline';

export function libraryOffline(offline: Offline): LibraryOfflineSlot {
  return { supported: offline.supported, store: offline.usePinnedStore };
}
