import { useClearSearchHistory } from '@features/searchHistory';
import type { UseClearHistory } from '@features/settings';

export function useSettingsClearHistory(
  retryOptions: Parameters<UseClearHistory>[0],
): ReturnType<UseClearHistory> {
  return useClearSearchHistory({ action: 'settings.clear_search_history', retryOptions });
}
