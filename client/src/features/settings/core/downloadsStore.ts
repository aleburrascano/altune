import type { StoreApi } from 'zustand';

export type UnpinAllOutcome = 'all-removed' | 'partial';

export interface DownloadEntry {
  status: string;
}

export interface DownloadsState {
  entries: Record<string, DownloadEntry>;
  lastUnpinAll: UnpinAllOutcome | undefined;
  unpinAll: () => UnpinAllOutcome;
}

export interface SettingsDownloads {
  supported: boolean;
  store: Pick<StoreApi<DownloadsState>, 'getState' | 'getInitialState' | 'subscribe'>;
  bytes: () => number;
}
