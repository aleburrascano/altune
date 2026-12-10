import type { QueryClient } from '@tanstack/react-query';

import { clearSearchHistoryMutation } from '@features/search';
import { httpSearchHistoryPort } from '@testing/test/api';
import type { ClearHistoryMutation } from '@features/search';
import { testLifecycle } from '@testing/test/services';

export function discoverClearHistoryOverHttp(queryClient: QueryClient): ClearHistoryMutation {
  return (retryOptions) =>
    clearSearchHistoryMutation(queryClient, httpSearchHistoryPort, {
      action: 'discover.clear_search_history',
      retryOptions,
      session: testLifecycle,
    });
}
