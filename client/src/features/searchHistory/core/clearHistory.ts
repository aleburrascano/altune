import type { QueryClient, UseMutationOptions } from '@tanstack/react-query';

import { discoveryKeys, refetchWithoutEvent } from '@shared/query';
import type { DiscoverySearchHistoryResponse } from '@shared/catalog';
import { guardedMutationOptions } from '@shared/session';
import type { SearchHistoryPort } from '@features/searchHistory/ports/ports';

function emptyHistory(queryClient: QueryClient) {
  queryClient.setQueryData(discoveryKeys.history, { items: [] });
}

function optimisticClear(queryClient: QueryClient) {
  void queryClient.cancelQueries({ queryKey: discoveryKeys.history });
  const previous = queryClient.getQueryData<DiscoverySearchHistoryResponse>(discoveryKeys.history);
  emptyHistory(queryClient);
  return { previous };
}

async function confirmClear(queryClient: QueryClient) {
  await queryClient.cancelQueries({ queryKey: discoveryKeys.history });
  emptyHistory(queryClient);
}

function rollbackClear(
  queryClient: QueryClient,
  previous: DiscoverySearchHistoryResponse | undefined,
) {
  queryClient.setQueryData(discoveryKeys.history, previous);
  refetchWithoutEvent(queryClient, [discoveryKeys.history]);
}

function clearMutationOptions(queryClient: QueryClient, port: SearchHistoryPort) {
  return guardedMutationOptions({
    mutationFn: () => port.clear(),
    onMutate: () => optimisticClear(queryClient),
    onSuccess: () => confirmClear(queryClient),
    onError: (_error, _vars, context) => rollbackClear(queryClient, context.previous),
  });
}

interface ClearSearchHistoryOptions {
  action: string;
  retryOptions: Pick<UseMutationOptions<void>, 'retry' | 'retryDelay'>;
}

export function clearSearchHistoryMutation(
  queryClient: QueryClient,
  port: SearchHistoryPort,
  { action, retryOptions }: ClearSearchHistoryOptions,
) {
  return { action, ...clearMutationOptions(queryClient, port), ...retryOptions };
}
