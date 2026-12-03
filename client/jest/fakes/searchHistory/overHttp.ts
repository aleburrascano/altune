import type { QueryClient } from '@tanstack/react-query';

import { clearSearchHistoryMutation, httpSearchHistoryPort } from '@features/searchHistory';
import type { ClearHistoryMutation } from '@features/discovery';

export function discoverClearHistoryOverHttp(queryClient: QueryClient): ClearHistoryMutation {
  return (retryOptions) =>
    clearSearchHistoryMutation(queryClient, httpSearchHistoryPort, {
      action: 'discover.clear_search_history',
      retryOptions,
    });
}
