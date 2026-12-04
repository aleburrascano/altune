import { QueryClient } from '@tanstack/react-query';

import { STALE } from '@shared/query/core/stalePolicy';
import { createTransientRetryOptions, type RetryClock } from '@shared/query/core/retryDelay';
import { appMutationCache, appQueryCache } from '@shared/query/shell/useAppMutation';

export function createQueryClient(clock: RetryClock): QueryClient {
  return new QueryClient({
    queryCache: appQueryCache(),
    mutationCache: appMutationCache(),
    defaultOptions: {
      queries: { staleTime: STALE.default, ...createTransientRetryOptions(clock) },
    },
  });
}
