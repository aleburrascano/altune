export type UnpinAllOutcome = 'all-removed' | 'partial';

export interface DownloadEntry {
  status: string;
}

export interface DownloadsState {
  entries: Record<string, DownloadEntry>;
  lastUnpinAll: UnpinAllOutcome | undefined;
  unpinAll: () => UnpinAllOutcome;
}

export type DownloadsStore = <Selected>(select: (state: DownloadsState) => Selected) => Selected;

export interface SettingsDownloads {
  supported: boolean;
  store: DownloadsStore;
  bytes: () => number;
}
