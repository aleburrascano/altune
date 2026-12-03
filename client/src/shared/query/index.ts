export { createQueryClient } from '@shared/query/shell/createQueryClient';
export {
  detailKeys,
  discoveryKeys,
  isSearchKeyFor,
  libraryKeys,
  playlistKeys,
} from '@shared/query/core/queryKeys';
export { createTransientRetryOptions, transientRetryOptions } from '@shared/query/core/retryDelay';
export {
  useAppMutation,
  type AppMutationOptions,
  type OptimisticMutationOptions,
  refetchWithoutEvent,
  useOptimisticMutation,
  appMutationCache,
  appQueryCache,
} from '@shared/query/shell/useAppMutation';
export { STALE } from '@shared/query/core/stalePolicy';
