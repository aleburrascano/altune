import type { QueryClient } from '@tanstack/react-query';

import type { ClearHistoryMutation } from '@features/discovery';
import { clearSearchHistoryMutation, type SearchHistoryPort } from '@features/searchHistory';

export function discoveryClearHistory(
  queryClient: QueryClient,
  port: SearchHistoryPort,
): ClearHistoryMutation {
  return (retryOptions) =>
    clearSearchHistoryMutation(queryClient, port, {
      action: 'discover.clear_search_history',
      retryOptions,
    });
}
