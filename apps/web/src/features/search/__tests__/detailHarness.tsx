import type {
  DetailPort,
  FavoritesPort,
  LibraryPort,
  PlaybackPort,
  SearchPort,
  SearchPorts,
} from '@features/search';
import {
  AlbumScreen,
  ArtistScreen,
  SEARCH_ROUTE_PATTERNS,
  SearchProvider,
  TopMatchButton,
  TrackScreen,
  UnreleasedScreen,
} from '@features/search';
import type { Hit } from '@features/search/core/hit';
import { SEARCH_PATH } from '@shared/routes';
import type { Telemetry } from '@shared/telemetry';
import { TelemetryProvider } from '@shared/telemetry';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { FakePlaylistSheet } from '@testing/playlistSheetFake';
import { fakeSearchPorts, pageOf } from '@testing/searchFakes';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { render } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Link, MemoryRouter, Route, Routes } from 'react-router-dom';

export interface PortPatch {
  readonly search?: Partial<SearchPort>;
  readonly detail?: Partial<DetailPort>;
  readonly favorites?: Partial<FavoritesPort>;
  readonly library?: Partial<LibraryPort>;
  readonly downloads?: SearchPorts['downloads'];
  readonly playback?: PlaybackPort;
}

export const PLAYER_NOTICE = 'Player coming soon';

export function portsResolving(hit: Hit, patch: PortPatch = {}): SearchPorts {
  const base = fakeSearchPorts();
  return {
    ...base,
    search: {
      ...base.search,
      search: () => Promise.resolve(pageOf({ results: [hit] })),
      ...patch.search,
    },
    detail: { ...base.detail, ...patch.detail },
    favorites: { ...base.favorites, ...patch.favorites },
    library: { ...base.library, ...patch.library },
    downloads: patch.downloads ?? base.downloads,
    playback: patch.playback ?? base.playback,
  };
}

export function renderDetail(
  path: string,
  ports: SearchPorts,
  telemetry: Telemetry = recordingTelemetry().telemetry,
) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <TelemetryProvider telemetry={telemetry}>
      <QueryClientProvider client={client}>
        <SearchProvider ports={ports} playlistSheet={FakePlaylistSheet}>
          <MemoryRouter initialEntries={[path]}>
            <nav aria-label="test navigation">
              <Link to="/track/deezer/100?q=first+light">Go to track 100</Link>
              <Link to="/track/deezer/200?q=first+light">Go to track 200</Link>
            </nav>
            <Routes>
              <Route path={SEARCH_PATH} element={<p>search page</p>} />
              <Route path={SEARCH_ROUTE_PATTERNS.track} element={<TrackScreen />} />
              <Route path={SEARCH_ROUTE_PATTERNS.album} element={<AlbumScreen />} />
              <Route path={SEARCH_ROUTE_PATTERNS.artist} element={<ArtistScreen />} />
              <Route path={SEARCH_ROUTE_PATTERNS.artistUnreleased} element={<UnreleasedScreen />} />
              <Route path="/top-match" element={<TopMatchButton name="Ada Artist" />} />
            </Routes>
          </MemoryRouter>
        </SearchProvider>
      </QueryClientProvider>
    </TelemetryProvider>,
  );
  return userEvent.setup();
}
