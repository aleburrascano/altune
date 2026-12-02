import {
  createContext,
  createElement,
  use,
  useMemo,
  useState,
  type ComponentType,
  type ReactElement,
  type ReactNode,
} from 'react';

import type { TrackPlayback, UnreleasedSearchHit } from '@shared/catalog';
import { createFavoriteLanes, type FavoriteLanes } from '@features/discovery/core/favoriteLanes';
import {
  createReportedFailures,
  type ReportedFailures,
} from '@features/discovery/core/reportedFailures';
import type { SearchStateStore } from '@features/discovery/core/searchStateStore';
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

type DiscoveryContextValue = DiscoveryDeps & {
  favoriteLanes: FavoriteLanes;
  reportedFailures: ReportedFailures;
};

const DiscoveryContext = createContext<DiscoveryContextValue | null>(null);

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
  const [favoriteLanes] = useState(createFavoriteLanes);
  const [reportedFailures] = useState(createReportedFailures);
  const deps = useMemo(
    () => ({
      discover,
      favorites,
      searchState,
      unreleasedHits,
      clearHistory,
      player,
      favoriteLanes,
      reportedFailures,
    }),
    [
      discover,
      favorites,
      searchState,
      unreleasedHits,
      clearHistory,
      player,
      favoriteLanes,
      reportedFailures,
    ],
  );
  return <DiscoveryContext.Provider value={deps}>{children}</DiscoveryContext.Provider>;
}

function useDiscoveryDeps(): DiscoveryContextValue {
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

export function useFavoriteLanes(): FavoriteLanes {
  return useDiscoveryDeps().favoriteLanes;
}

export function useReportedFailures(): ReportedFailures {
  return useDiscoveryDeps().reportedFailures;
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
