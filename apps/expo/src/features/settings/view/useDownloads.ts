import { useStore } from 'zustand';

import type { DownloadEntry } from '@features/settings/core/downloadsStore';
import { useSettingsDownloads } from '@features/settings/view/settings/Provider';
import { downloadStats, type DownloadStats } from '@features/settings/core/downloadStatsModel';
import type { RemoveDownloads } from '@features/settings/core/removeDownloads';

function measureAfter(bytes: () => number, _entries: Record<string, DownloadEntry>): number {
  return bytes();
}

export function useDownloadStats(): DownloadStats {
  const { store, bytes: pinnedBytes } = useSettingsDownloads();
  const entries = useStore(store, (s) => s.entries);
  return downloadStats(entries, measureAfter(pinnedBytes, entries));
}

export function useRemoveDownloads(stats: DownloadStats): RemoveDownloads {
  const { store } = useSettingsDownloads();
  const unpinAll = useStore(store, (s) => s.unpinAll);
  const lastUnpinAll = useStore(store, (s) => s.lastUnpinAll);
  return lastUnpinAll === undefined ? { stats, unpinAll } : { stats, lastUnpinAll, unpinAll };
}
