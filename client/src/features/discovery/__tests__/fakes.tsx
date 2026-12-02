import { testDiscoveryPlayer } from '@testing/fakes/player/testPlayers';
import { useMemo, type ComponentProps, type ReactElement, type ReactNode } from 'react';

import { createMemoryDiscoverPort } from '@testing/fakes/discovery/inMemoryDiscoverPort';
import { createMemoryFavoritesPort } from '@testing/fakes/discovery/inMemoryFavoritesPort';
import {
  SearchHistoryOverHttp,
  useDiscoverClearHistoryOverHttp,
} from '@testing/fakes/searchHistory/overHttp';
import {
  createSearchStateStore,
  type SearchStateStore,
} from '@features/discovery/core/searchStateStore';
import { DiscoveryProvider } from '@features/discovery/view/DiscoveryProvider';

type Deps = Omit<ComponentProps<typeof DiscoveryProvider>, 'children'>;

type TestDiscoveryProps = Partial<Deps> & { children?: ReactNode };

export function memorySearchState(): SearchStateStore {
  return createSearchStateStore(() => () => undefined);
}

function rendersNothing(): null {
  return null;
}

export function TestDiscovery({
  discover,
  favorites,
  searchState,
  unreleasedHits,
  clearHistory,
  player,
  children,
}: TestDiscoveryProps): ReactElement {
  const deps = useMemo<Deps>(
    () => ({
      discover: discover ?? createMemoryDiscoverPort(),
      favorites: favorites ?? createMemoryFavoritesPort(),
      searchState: searchState ?? memorySearchState(),
      unreleasedHits: unreleasedHits ?? rendersNothing,
      clearHistory: clearHistory ?? useDiscoverClearHistoryOverHttp,
      player: player ?? testDiscoveryPlayer(),
    }),
    [discover, favorites, searchState, unreleasedHits, clearHistory, player],
  );
  return (
    <SearchHistoryOverHttp>
      <DiscoveryProvider {...deps}>{children}</DiscoveryProvider>
    </SearchHistoryOverHttp>
  );
}
