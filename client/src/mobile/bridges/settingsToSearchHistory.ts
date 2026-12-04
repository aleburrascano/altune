import type { QueryClient } from '@tanstack/react-query';

import type { SessionLifecycle } from '@shared/session';
import { clearSearchHistoryMutation, type SearchHistoryPort } from '@features/searchHistory';
import type { ClearHistoryMutation } from '@features/settings';

export function settingsClearHistory(
  queryClient: QueryClient,
  port: SearchHistoryPort,
  session: SessionLifecycle,
): ClearHistoryMutation {
  return (retryOptions) =>
    clearSearchHistoryMutation(queryClient, port, {
      action: 'settings.clear_search_history',
      retryOptions,
      session,
    });
}
