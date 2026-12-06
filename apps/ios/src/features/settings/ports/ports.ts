import type { DiscoverySearchHistoryResponse } from '@shared/catalog';
import type { AppMutationOptions } from '@shared/query';
import type { SessionFenced } from '@shared/session';
import type { BackfillFeaturedResult } from '@features/settings/core/backfillResult';
import type { RetryOptions } from '@features/settings/core/retryOptions';

export interface SettingsPort {
  backfillFeaturedArtists(offset?: number): Promise<BackfillFeaturedResult>;
}

type ClearHistoryContext = SessionFenced<{ previous: DiscoverySearchHistoryResponse | undefined }>;

export type ClearHistoryMutation = (
  retryOptions: RetryOptions,
) => AppMutationOptions<void, Error, void, ClearHistoryContext>;
