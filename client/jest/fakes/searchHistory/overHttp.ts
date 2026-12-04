import type { QueryClient } from '@tanstack/react-query';

import { clearSearchHistoryMutation } from '@features/searchHistory';
import { httpSearchHistoryPort } from '@testing/testApi';
import type { ClearHistoryMutation } from '@features/discovery';
import { testLifecycle } from '@testing/testServices';

export function discoverClearHistoryOverHttp(queryClient: QueryClient): ClearHistoryMutation {
  return (retryOptions) =>
    clearSearchHistoryMutation(queryClient, httpSearchHistoryPort, {
      action: 'discover.clear_search_history',
      retryOptions,
      session: testLifecycle,
    });
}
