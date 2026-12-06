import { createContext, useContext } from 'react';
import type { ReactNode } from 'react';
import type { LibraryPorts } from '@features/library/ports/libraryPorts';

const LibraryPortsContext = createContext<LibraryPorts | null>(null);

interface LibraryProviderProps {
  ports: LibraryPorts;
  children: ReactNode;
}

export function LibraryProvider({ ports, children }: LibraryProviderProps) {
  return <LibraryPortsContext.Provider value={ports}>{children}</LibraryPortsContext.Provider>;
}

export function useLibraryPorts(): LibraryPorts {
  const ports = useContext(LibraryPortsContext);
  if (ports === null) throw new Error('useLibraryPorts needs a LibraryProvider above it');
  return ports;
}
