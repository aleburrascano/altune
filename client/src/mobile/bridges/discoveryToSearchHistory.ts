import type { UseClearHistory } from '@features/discovery';
import { useClearSearchHistory } from '@features/searchHistory';

export function useDiscoveryClearHistory(
  retryOptions: Parameters<UseClearHistory>[0],
): ReturnType<UseClearHistory> {
  return useClearSearchHistory({ action: 'discover.clear_search_history', retryOptions });
}
