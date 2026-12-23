import type { LibraryPort, LibraryPorts, PlaylistsPort } from '@features/library';
import {
  AlbumLibraryScreen,
  ArtistLibraryScreen,
  FeaturingScreen,
  LIBRARY_PATH,
  LIBRARY_ROUTE_PATTERNS,
  LibraryProvider,
  LibraryScreen,
  PlaylistScreen,
} from '@features/library';
import type { Telemetry } from '@shared/telemetry';
import { TelemetryProvider } from '@shared/telemetry';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fakeLibraryPorts } from '@testing/libraryFakes';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { render, screen } from '@testing-library/react';
import type { UserEvent } from '@testing-library/user-event';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom';

export interface PortPatch {
  readonly library?: Partial<LibraryPort>;
  readonly downloads?: LibraryPorts['downloads'];
  readonly playlists?: Partial<PlaylistsPort>;
  readonly playback?: LibraryPorts['playback'];
  readonly newKey?: LibraryPorts['newKey'];
}

export function portsWith(patch: PortPatch): LibraryPorts {
  const base = fakeLibraryPorts();
  return {
    library: { ...base.library, ...patch.library },
    downloads: patch.downloads ?? base.downloads,
    playlists: { ...base.playlists, ...patch.playlists },
    playback: patch.playback ?? base.playback,
    newKey: patch.newKey ?? base.newKey,
  };
}

function LocationProbe() {
  const location = useLocation();
  return <p data-testid="location">{`${location.pathname}${location.search}`}</p>;
}

export function renderLibrary(
  ports: LibraryPorts,
  path = LIBRARY_PATH,
  cameFrom: string | null = null,
  telemetry: Telemetry = recordingTelemetry().telemetry,
) {
  const queries = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <TelemetryProvider telemetry={telemetry}>
      <QueryClientProvider client={queries}>
        <LibraryProvider ports={ports}>
          <MemoryRouter
            initialEntries={cameFrom === null ? [path] : [cameFrom, path]}
            initialIndex={cameFrom === null ? 0 : 1}
          >
            <Routes>
              <Route
                path={LIBRARY_PATH}
                element={
                  <>
                    <LibraryScreen />
                    <LocationProbe />
                  </>
                }
              />
              <Route
                path={LIBRARY_ROUTE_PATTERNS.featuring}
                element={
                  <FeaturingScreen
                    explore={(name) => (
                      <button type="button">{`Open the top match for ${name}`}</button>
                    )}
                  />
                }
              />
              <Route path={LIBRARY_ROUTE_PATTERNS.album} element={<AlbumLibraryScreen />} />
              <Route path={LIBRARY_ROUTE_PATTERNS.artist} element={<ArtistLibraryScreen />} />
              <Route
                path={LIBRARY_ROUTE_PATTERNS.playlist}
                element={
                  <>
                    <PlaylistScreen />
                    <LocationProbe />
                  </>
                }
              />
              <Route path="*" element={<LocationProbe />} />
            </Routes>
          </MemoryRouter>
        </LibraryProvider>
      </QueryClientProvider>
    </TelemetryProvider>,
  );
  return userEvent.setup();
}

export async function openRowMenu(user: UserEvent, title: string): Promise<void> {
  await user.click(await screen.findByRole('button', { name: `More actions for ${title}` }));
}

export async function chooseRowAction(user: UserEvent, title: string, item: string): Promise<void> {
  await openRowMenu(user, title);
  await user.click(screen.getByRole('button', { name: item }));
}

export async function choosePlaylistAction(
  user: UserEvent,
  playlist: string,
  item: string,
): Promise<void> {
  await user.click(await screen.findByRole('button', { name: `More actions for ${playlist}` }));
  await user.click(screen.getByRole('button', { name: item }));
}
