import type { BackfillFeaturedResult } from '@features/settings/core/backfillResult';
import type { ClearHistoryState } from '@features/settings/core/dangerZoneActions';
import type { RetryOptions } from '@features/settings/core/retryOptions';

export interface SettingsPort {
  backfillFeaturedArtists(offset?: number): Promise<BackfillFeaturedResult>;
}

export type UseClearHistory = (retryOptions: RetryOptions) => ClearHistoryState;
