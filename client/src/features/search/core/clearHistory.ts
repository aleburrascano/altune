import type { QueryClient, UseMutationOptions } from '@tanstack/react-query';

import { discoveryKeys, refetchWithoutEvent } from '@shared/query';
import type { DiscoverySearchHistoryResponse } from '@shared/catalog';
import { guardedMutationOptions, type SessionLifecycle } from '@shared/session';
import type { SearchHistoryPort } from '@features/search/ports/searchHistoryPorts';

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

function clearMutationOptions(
  session: SessionLifecycle,
  queryClient: QueryClient,
  port: SearchHistoryPort,
) {
  return guardedMutationOptions(session, {
    mutationFn: () => port.clear(),
    onMutate: () => optimisticClear(queryClient),
    onSuccess: () => confirmClear(queryClient),
    onError: (_error, _vars, context) => rollbackClear(queryClient, context.previous),
  });
}

interface ClearSearchHistoryOptions {
  action: string;
  retryOptions: Pick<UseMutationOptions<void>, 'retry' | 'retryDelay'>;
  session: SessionLifecycle;
}

export function clearSearchHistoryMutation(
  queryClient: QueryClient,
  port: SearchHistoryPort,
  { action, retryOptions, session }: ClearSearchHistoryOptions,
) {
  return { action, ...clearMutationOptions(session, queryClient, port), ...retryOptions };
}
