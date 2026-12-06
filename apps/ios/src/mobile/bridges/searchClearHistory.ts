import type { QueryClient } from '@tanstack/react-query';

import type { SessionLifecycle } from '@shared/session';
import {
  clearSearchHistoryMutation,
  type ClearHistoryMutation,
  type SearchHistoryPort,
} from '@features/search';

export function discoveryClearHistory(
  queryClient: QueryClient,
  port: SearchHistoryPort,
  session: SessionLifecycle,
): ClearHistoryMutation {
  return (retryOptions) =>
    clearSearchHistoryMutation(queryClient, port, {
      action: 'discover.clear_search_history',
      retryOptions,
      session,
    });
}
