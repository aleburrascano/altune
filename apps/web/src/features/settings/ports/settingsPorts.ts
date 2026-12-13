export interface BackfillPage {
  readonly scanned: number;
  readonly updated: number;
  readonly failed: number;
  readonly truncated: boolean;
  readonly nextOffset: number;
}

export interface SettingsPort {
  backfillFeatured(offset: number): Promise<BackfillPage>;
  clearSearchHistory(): Promise<void>;
}

export interface SettingsPorts {
  readonly settings: SettingsPort;
  readonly libraryChanged: () => void;
  readonly historyCleared: () => void;
}
