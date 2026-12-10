import {
  createContext,
  createElement,
  use,
  useState,
  type ComponentType,
  type ReactElement,
  type ReactNode,
} from 'react';

import type { TrackPlayback } from '@shared/catalog';
import type { UnreleasedHitModel } from '@features/search/view/unreleasedRows';
import { createFavoriteLanes, type FavoriteLanes } from '@features/search/core/favoriteLanes';
import {
  createReportedFailures,
  type ReportedFailures,
} from '@features/search/core/reportedFailures';
import type { SearchStateStore } from '@features/search/core/searchStateStore';
import type {
  ClearHistoryMutation,
  DiscoverPort,
  FavoritesPort,
} from '@features/search/ports/ports';

export interface UnreleasedHitsViewProps {
  hits: readonly UnreleasedHitModel[];
  limit?: number;
}

type UnreleasedHitsView = ComponentType<UnreleasedHitsViewProps>;

interface DiscoveryDeps {
  discover: DiscoverPort;
  favorites: FavoritesPort;
  searchState: SearchStateStore;
  unreleasedHits: UnreleasedHitsView;
  clearHistory: ClearHistoryMutation;
}

type DiscoveryContextValue = DiscoveryDeps & {
  favoriteLanes: FavoriteLanes;
  reportedFailures: ReportedFailures;
};

const DiscoveryContext = createContext<DiscoveryContextValue | null>(null);
const DiscoveryPlaybackContext = createContext<TrackPlayback | null>(null);

interface DiscoveryProviderProps extends DiscoveryDeps {
  children: ReactNode;
}

interface DiscoveryPlaybackProviderProps {
  playback: TrackPlayback;
  children: ReactNode;
}

export function DiscoveryPlaybackProvider({
  playback,
  children,
}: DiscoveryPlaybackProviderProps): ReactElement {
  return (
    <DiscoveryPlaybackContext.Provider value={playback}>
      {children}
    </DiscoveryPlaybackContext.Provider>
  );
}

export function DiscoveryProvider({
  discover,
  favorites,
  searchState,
  unreleasedHits,
  clearHistory,
  children,
}: DiscoveryProviderProps): ReactElement {
  const [favoriteLanes] = useState(createFavoriteLanes);
  const [reportedFailures] = useState(createReportedFailures);
  const deps = {
    discover,
    favorites,
    searchState,
    unreleasedHits,
    clearHistory,
    favoriteLanes,
    reportedFailures,
  };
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

export function useClearHistoryPort(): ClearHistoryMutation {
  return useDiscoveryDeps().clearHistory;
}

export function useDiscoveryPlayback(): TrackPlayback {
  const playback = use(DiscoveryPlaybackContext);
  if (playback === null) throw new Error('no discovery playback provided: mount DiscoveryProvider');
  return playback;
}

export function UnreleasedHitsSlot(props: UnreleasedHitsViewProps): ReactElement {
  return createElement(useDiscoveryDeps().unreleasedHits, props);
}
