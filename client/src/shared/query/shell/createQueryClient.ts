import { QueryClient } from '@tanstack/react-query';

import type { Telemetry } from '@shared/telemetry';
import { STALE } from '@shared/query/core/stalePolicy';
import { createTransientRetryOptions, type RetryClock } from '@shared/query/core/retryDelay';
import { appMutationCache, appQueryCache } from '@shared/query/shell/useAppMutation';

export function createQueryClient(
  clock: RetryClock,
  { reportClientError }: Pick<Telemetry, 'reportClientError'>,
): QueryClient {
  return new QueryClient({
    queryCache: appQueryCache(reportClientError),
    mutationCache: appMutationCache(reportClientError),
    defaultOptions: {
      queries: { staleTime: STALE.default, ...createTransientRetryOptions(clock) },
    },
  });
}
