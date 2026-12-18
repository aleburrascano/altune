import type { SearchPorts } from '@features/search/ports/searchPorts';
import type { ComponentType, ReactNode } from 'react';
import { createContext, useContext, useState } from 'react';

export interface PlaylistRequest {
  readonly trackIds: readonly string[];
  readonly label: string;
}

export interface PlaylistSheetProps {
  readonly trackIds: readonly string[];
  readonly label: string;
  readonly onClose: () => void;
}

const SearchPortsContext = createContext<SearchPorts | null>(null);
const OpenSheetContext = createContext<((request: PlaylistRequest) => void) | null>(null);

interface SearchProviderProps {
  ports: SearchPorts;
  playlistSheet: ComponentType<PlaylistSheetProps>;
  children: ReactNode;
}

export function SearchProvider({
  ports,
  playlistSheet: PlaylistSheet,
  children,
}: SearchProviderProps) {
  const [request, setRequest] = useState<PlaylistRequest | null>(null);
  return (
    <SearchPortsContext.Provider value={ports}>
      <OpenSheetContext.Provider value={setRequest}>
        {children}
        {request !== null && (
          <PlaylistSheet
            trackIds={request.trackIds}
            label={request.label}
            onClose={() => {
              setRequest(null);
            }}
          />
        )}
      </OpenSheetContext.Provider>
    </SearchPortsContext.Provider>
  );
}

export function useSearchPorts(): SearchPorts {
  const ports = useContext(SearchPortsContext);
  if (ports === null) throw new Error('useSearchPorts needs a SearchProvider above it');
  return ports;
}

export function useOpenPlaylistSheet(): (request: PlaylistRequest) => void {
  const open = useContext(OpenSheetContext);
  if (open === null) throw new Error('useOpenPlaylistSheet needs a SearchProvider above it');
  return open;
}
