import type { UnpinAllOutcome } from '@features/settings/core/downloadsStore';
import type { DownloadStats } from '@features/settings/core/downloadStatsModel';

export interface RemoveDownloads {
  stats: DownloadStats;
  lastUnpinAll?: UnpinAllOutcome;
  unpinAll: () => void;
}
