import { use, useState, type ComponentProps, type ReactElement, type ReactNode } from 'react';
import { QueryClient, QueryClientContext } from '@tanstack/react-query';

import type { TrackPlayback } from '@shared/catalog';
import { TestServices } from '@testing/testServices';
import { makeIdlePlayback } from '@testing/factories';
import { createMemoryDiscoverPort } from '@testing/fakes/discovery/inMemoryDiscoverPort';
import { createMemoryFavoritesPort } from '@testing/fakes/discovery/inMemoryFavoritesPort';
import { discoverClearHistoryOverHttp } from '@testing/fakes/searchHistory/overHttp';
import {
  createSearchStateStore,
  type SearchStateStore,
} from '@features/discovery/core/searchStateStore';
import {
  DiscoveryPlaybackProvider,
  DiscoveryProvider,
} from '@features/discovery/view/DiscoveryProvider';

type Deps = Omit<ComponentProps<typeof DiscoveryProvider>, 'children'>;

type TestDiscoveryProps = Partial<Deps> & { playback?: TrackPlayback; children?: ReactNode };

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
  playback,
  children,
}: TestDiscoveryProps): ReactElement {
  const [fallbackClient] = useState(() => new QueryClient());
  const queryClient = use(QueryClientContext) ?? fallbackClient;
  return (
    <TestServices>
      <DiscoveryProvider
        discover={discover ?? createMemoryDiscoverPort()}
        favorites={favorites ?? createMemoryFavoritesPort()}
        searchState={searchState ?? memorySearchState()}
        unreleasedHits={unreleasedHits ?? rendersNothing}
        clearHistory={clearHistory ?? discoverClearHistoryOverHttp(queryClient)}
      >
        <DiscoveryPlaybackProvider playback={playback ?? makeIdlePlayback()}>
          {children}
        </DiscoveryPlaybackProvider>
      </DiscoveryProvider>
    </TestServices>
  );
}
