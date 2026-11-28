import type { ReactElement, ReactNode } from 'react';

import {
  SearchHistoryProvider,
  httpSearchHistoryPort,
  useClearSearchHistory,
} from '@features/searchHistory';

type Retry = Parameters<typeof useClearSearchHistory>[0]['retryOptions'];

export function useDiscoverClearHistoryOverHttp(retryOptions: Retry) {
  return useClearSearchHistory({ action: 'discover.clear_search_history', retryOptions });
}

export function SearchHistoryOverHttp({ children }: { children: ReactNode }): ReactElement {
  return <SearchHistoryProvider port={httpSearchHistoryPort}>{children}</SearchHistoryProvider>;
}
