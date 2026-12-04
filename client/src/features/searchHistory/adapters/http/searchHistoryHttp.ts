import type { DiscoveryApi } from '@shared/apiClient';
import type { SearchHistoryPort } from '@features/searchHistory/ports/ports';

interface SearchHistoryPortDeps {
  discovery: Pick<DiscoveryApi, 'clearSearchHistory'>;
}

export function createHttpSearchHistoryPort({
  discovery,
}: SearchHistoryPortDeps): SearchHistoryPort {
  const { clearSearchHistory } = discovery;
  return {
    clear: () => clearSearchHistory(),
  };
}
