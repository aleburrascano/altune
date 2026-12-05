import { TestPlaybackPorts } from '@testing/fakes/playback/TestPlaybackPorts';
import { TestServices } from '@testing/testServices';
import { libraryAcquisitionOn } from '@testing/fakes/download/testAcquisition';
import { TestAcquisitionProvider } from '@testing/fakes/download/TestAcquisitionProvider';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactNode } from 'react';

import type { Navigator } from '@shared/navigation';
import { fireEvent, render, screen, waitFor } from '@testing-library/react-native';

import { ApiError } from '@shared/failure';
import { libraryKeys } from '@shared/query';

import { LibraryProvider } from '@features/library/view/LibraryProvider';
import { LibraryScreen } from '@features/library/view/LibraryScreen';
import { createMemoryLibraryPort } from '@testing/fakes/library/inMemoryLibraryPort';
import { playlist, track } from '@features/library/__tests__/trackMutationFixtures';
import { idlePlayback } from '@testing/queryHarness';
import type { LibraryPort } from '@features/library/ports/ports';
import { warmUpFirstRender } from '@testing/warmUpFirstRender';
import { createMemoryPlaylistsPort } from '@testing/fakes/library/inMemoryPlaylistsPort';
import { createMemoryAcquisitionPort } from '@testing/fakes/download/inMemoryAcquisitionPort';
import { testOffline, libraryPinned } from '@testing/fakes/offline/testOffline';
import { signInTestUser } from '@testing/signInTestUser';
import {
  acceptTelemetry,
  reportedFailure,
  shownFailureSurfaces,
} from '@features/library/__tests__/failureShown';
import { PlaylistsProvider, libraryPlaylists } from '@testing/fakes/mobile/playlistBridges';

const { pinnedStore } = testOffline;

const acquisitionPort = createMemoryAcquisitionPort().port;

const playlistsPort = createMemoryPlaylistsPort();

const SKELETON_TILES = 4;
const SERVICE_UNAVAILABLE = 503;

const navigator: Navigator = {
  push: jest.fn(),
  replace: jest.fn(),
  back: jest.fn(),
  canGoBack: () => false,
};
const push = jest.mocked(navigator.push);

let client: QueryClient;
let port: LibraryPort;

interface WrapperProps {
  children: ReactNode;
}

function wrapper({ children }: WrapperProps) {
  return (
    <TestServices>
      <QueryClientProvider client={client}>
        <TestAcquisitionProvider>
          <PlaylistsProvider port={playlistsPort}>
            <TestPlaybackPorts playback={idlePlayback}>
              <LibraryProvider
                acquisition={libraryAcquisitionOn(acquisitionPort)}
                playlists={libraryPlaylists(playlistsPort)}
                offline={libraryPinned}
                port={port}
              >
                {children}
              </LibraryProvider>
            </TestPlaybackPorts>
          </PlaylistsProvider>
        </TestAcquisitionProvider>
      </QueryClientProvider>
    </TestServices>
  );
}

beforeEach(() => {
  client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  push.mockReset();
  port = createMemoryLibraryPort();
});

afterEach(() => client.clear());

warmUpFirstRender(async () => {
  const warmUpClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <TestServices>
      <QueryClientProvider client={warmUpClient}>
        <TestAcquisitionProvider>
          <PlaylistsProvider port={playlistsPort}>
            <TestPlaybackPorts playback={idlePlayback}>
              <LibraryProvider
                acquisition={libraryAcquisitionOn(acquisitionPort)}
                playlists={libraryPlaylists(playlistsPort)}
                offline={libraryPinned}
                port={createMemoryLibraryPort()}
              >
                <LibraryScreen navigator={navigator} />
              </LibraryProvider>
            </TestPlaybackPorts>
          </PlaylistsProvider>
        </TestAcquisitionProvider>
      </QueryClientProvider>
    </TestServices>,
  );
  await waitFor(() => expect(screen.getByTestId('library-empty')).toBeTruthy());
  warmUpClient.clear();
});

describe('LibraryScreen states', () => {
  it('shows four skeleton tiles while loading', async () => {
    port = { ...createMemoryLibraryPort(), getTracks: () => new Promise(() => undefined) };
    render(<LibraryScreen navigator={navigator} />, { wrapper });

    fireEvent.press(screen.getByTestId('library-chip-tracks'));

    await waitFor(() =>
      expect(screen.getByTestId('library-loading').children).toHaveLength(SKELETON_TILES),
    );
    expect(screen.queryByTestId('library-error')).toBeNull();
    expect(screen.queryByTestId('library-empty')).toBeNull();
  });

  it('shows the error and retries through the retry button', async () => {
    const memory = createMemoryLibraryPort({ playlists: [playlist([track('t1')])] });
    port = {
      ...memory,
      getPlaylists: jest
        .fn(memory.getPlaylists)
        .mockRejectedValueOnce(new ApiError(SERVICE_UNAVAILABLE, 'down')),
    };
    render(<LibraryScreen navigator={navigator} />, { wrapper });

    await waitFor(() => expect(screen.getByTestId('library-error')).toBeTruthy());
    expect(screen.queryByText('Road Trip')).toBeNull();

    fireEvent.press(screen.getByTestId('library-retry'));

    await waitFor(() => expect(screen.getByText('Road Trip')).toBeTruthy());
    expect(screen.queryByTestId('library-error')).toBeNull();
  });

  it('shows the empty screen for an empty library and routes to discover', async () => {
    render(<LibraryScreen navigator={navigator} />, { wrapper });

    await waitFor(() => expect(screen.getByTestId('library-empty')).toBeTruthy());
    fireEvent.press(screen.getByText('Discover Music'));
    expect(push).toHaveBeenCalledWith('/discover');
  });

  it('keeps the ready screen when the active chip is empty but the library is not', async () => {
    port = createMemoryLibraryPort({ tracks: [track('t1')] });
    render(<LibraryScreen navigator={navigator} />, { wrapper });

    await waitFor(() =>
      expect(client.getQueryData<{ total: number }>(libraryKeys.summary)?.total).toBe(1),
    );
    expect(screen.queryByTestId('library-empty')).toBeNull();
    expect(screen.getByTestId('library-search-input')).toBeTruthy();
  });
});

describe('LibraryScreen selection downloads', () => {
  const realPinMany = pinnedStore.getState().pinMany;

  afterEach(() => {
    pinnedStore.setState({ pinMany: realPinMany });
  });

  it('shows the app failure alert when a selected download fails', async () => {
    await signInTestUser();
    acceptTelemetry();
    pinnedStore.setState({
      pinMany: jest.fn().mockResolvedValue({ requested: 1, failed: 1, refused: null }),
    });
    port = createMemoryLibraryPort({ tracks: [track('t1')], showFailure: reportedFailure });
    render(<LibraryScreen navigator={navigator} />, { wrapper });
    fireEvent.press(screen.getByTestId('library-chip-tracks'));
    await waitFor(() => expect(screen.getByTestId('library-row-t1')).toBeTruthy());

    fireEvent(screen.getByTestId('library-row-t1'), 'longPress');
    fireEvent.press(screen.getByText('Download'));

    await waitFor(() => expect(shownFailureSurfaces()).toEqual(['library.pin_batch']));
  });
});
