import { useMemo } from 'react';

import type { DownloadEntry } from '@features/settings/core/downloadsStore';
import { useSettingsDownloads } from '@features/settings/view/SettingsProvider';
import { downloadStats, type DownloadStats } from '@features/settings/core/downloadStatsModel';
import type { RemoveDownloads } from '@features/settings/core/removeDownloads';

function measureAfter(bytes: () => number, _entries: Record<string, DownloadEntry>): number {
  return bytes();
}

export function useDownloadStats(): DownloadStats {
  const { store: usePinnedStore, bytes: pinnedBytes } = useSettingsDownloads();
  const entries = usePinnedStore((s) => s.entries);
  const bytes = useMemo(() => measureAfter(pinnedBytes, entries), [pinnedBytes, entries]);
  return downloadStats(entries, bytes);
}

export function useRemoveDownloads(stats: DownloadStats): RemoveDownloads {
  const { store: usePinnedStore } = useSettingsDownloads();
  const unpinAll = usePinnedStore((s) => s.unpinAll);
  const lastUnpinAll = usePinnedStore((s) => s.lastUnpinAll);
  return lastUnpinAll === undefined ? { stats, unpinAll } : { stats, lastUnpinAll, unpinAll };
}
