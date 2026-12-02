import {
  createContext,
  createElement,
  use,
  useMemo,
  type ComponentType,
  type ReactElement,
  type ReactNode,
} from 'react';

import type { TrackPlayback } from '@shared/catalog';
import type { SearchStateStore } from '@features/discovery/core/searchStateStore';
import type { UnreleasedSearchHit } from '@features/discovery/core/unreleased';
import type { DiscoverPort, FavoritesPort, UseClearHistory } from '@features/discovery/ports/ports';

export interface UnreleasedHitsViewProps {
  hits: UnreleasedSearchHit[];
  limit?: number;
}

type UnreleasedHitsView = ComponentType<UnreleasedHitsViewProps>;

export interface DiscoveryPlayer {
  usePlayback: () => TrackPlayback;
}

type DiscoveryDeps = {
  discover: DiscoverPort;
  favorites: FavoritesPort;
  searchState: SearchStateStore;
  unreleasedHits: UnreleasedHitsView;
  clearHistory: UseClearHistory;
  player: DiscoveryPlayer;
};

const DiscoveryContext = createContext<DiscoveryDeps | null>(null);

interface DiscoveryProviderProps extends DiscoveryDeps {
  children: ReactNode;
}

export function DiscoveryProvider({
  discover,
  favorites,
  searchState,
  unreleasedHits,
  clearHistory,
  player,
  children,
}: DiscoveryProviderProps): ReactElement {
  const deps = useMemo(
    () => ({ discover, favorites, searchState, unreleasedHits, clearHistory, player }),
    [discover, favorites, searchState, unreleasedHits, clearHistory, player],
  );
  return <DiscoveryContext.Provider value={deps}>{children}</DiscoveryContext.Provider>;
}

function useDiscoveryDeps(): DiscoveryDeps {
  const deps = use(DiscoveryContext);
  if (deps === null) throw new Error('no discovery deps provided: mount DiscoveryProvider');
  return deps;
}

export function useDiscoverPort(): DiscoverPort {
  return useDiscoveryDeps().discover;
}

export function useFavoritesPort(): FavoritesPort {
  return useDiscoveryDeps().favorites;
}

export function useSearchState(): SearchStateStore {
  return useDiscoveryDeps().searchState;
}

export function useClearHistoryPort(): UseClearHistory {
  return useDiscoveryDeps().clearHistory;
}

export function useDiscoveryPlayback(): TrackPlayback {
  return useDiscoveryDeps().player.usePlayback();
}

export function UnreleasedHitsSlot(props: UnreleasedHitsViewProps): ReactElement {
  return createElement(useDiscoveryDeps().unreleasedHits, props);
}
