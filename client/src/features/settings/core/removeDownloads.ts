import type { UnpinAllOutcome } from '@features/settings/core/downloadsStore';
import type { DownloadStats } from '@features/settings/core/downloadStatsModel';

export type RemoveDownloads = {
  stats: DownloadStats;
  lastUnpinAll?: UnpinAllOutcome;
  unpinAll: () => void;
};
