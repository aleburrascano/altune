import { createContext, useContext } from 'react';
import type { ReactNode } from 'react';
import type { SearchPorts } from '@features/search/ports/searchPorts';

const SearchPortsContext = createContext<SearchPorts | null>(null);

interface SearchProviderProps {
  ports: SearchPorts;
  children: ReactNode;
}

export function SearchProvider({ ports, children }: SearchProviderProps) {
  return <SearchPortsContext.Provider value={ports}>{children}</SearchPortsContext.Provider>;
}

export function useSearchPorts(): SearchPorts {
  const ports = useContext(SearchPortsContext);
  if (ports === null) throw new Error('useSearchPorts needs a SearchProvider above it');
  return ports;
}
