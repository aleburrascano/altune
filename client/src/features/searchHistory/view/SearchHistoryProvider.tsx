import { createContext, use } from 'react';
import type { ReactElement, ReactNode } from 'react';

import type { SearchHistoryPort } from '@features/searchHistory/ports/ports';

const SearchHistoryContext = createContext<SearchHistoryPort | null>(null);

interface SearchHistoryProviderProps {
  port: SearchHistoryPort;
  children: ReactNode;
}

export function SearchHistoryProvider({
  port,
  children,
}: SearchHistoryProviderProps): ReactElement {
  return <SearchHistoryContext.Provider value={port}>{children}</SearchHistoryContext.Provider>;
}

export function useSearchHistoryPort(): SearchHistoryPort {
  const port = use(SearchHistoryContext);
  if (port === null)
    throw new Error('no search history port provided: mount SearchHistoryProvider');
  return port;
}
