import { clearSearchHistory } from '@shared/apiClient';
import type { SearchHistoryPort } from '@features/searchHistory/ports/ports';

export const httpSearchHistoryPort: SearchHistoryPort = {
  clear: () => clearSearchHistory(),
};
