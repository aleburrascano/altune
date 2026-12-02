import { testLibraryPlayer } from '@testing/fakes/player/testPlayers';
import { testLibraryQueue } from '@testing/fakes/queue/testQueues';
import { TestQueueProvider } from '@testing/fakes/queue/TestQueueProvider';
import { testLibraryAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { renderHook, waitFor } from '@testing-library/react-native';
import type { ReactNode } from 'react';
import { ApiError, NetworkError } from '@shared/failure';
import { LibraryProvider } from '@features/library/view/LibraryProvider';
import { useLibraryAlbums, useLibraryArtists } from '@features/library/view/useLibraryGroups';
import { useLibraryTracks } from '@features/library/view/useLibraryTracks';
import { usePlaylistActions } from '@features/library/view/usePlaylistActions';
import { usePlaylistsView } from '@features/library/view/usePlaylistsView';
import { createMemoryLibraryPort } from '@testing/fakes/library/inMemoryLibraryPort';
import type { LibraryPort } from '@features/library/ports/ports';
import { createMemoryPlaylistsPort } from '@testing/fakes/playlists/inMemoryPlaylistsPort';
import { PlaylistsProvider, libraryPlaylists } from '@testing/fakes/playlists/testPlaylists';
import { libraryPinned } from '@testing/fakes/offline/testOffline';

const playlistsPort = createMemoryPlaylistsPort();
const SECRET = 'daft punk discovery bootleg';
const SERVICE_UNAVAILABLE = 503;

type FailingMethod = 'getTracks' | 'getLibraryAlbums' | 'getLibraryArtists';

let client: QueryClient;
let warn: jest.Mock;

function wrapperFor(port: LibraryPort) {
  return function Wrapper({ children }: { children: ReactNode }) {
    return (
      <QueryClientProvider client={client}>
        <PlaylistsProvider port={playlistsPort}>
          <TestQueueProvider>
            <LibraryProvider
              player={testLibraryPlayer()}
              queue={testLibraryQueue()}
              acquisition={testLibraryAcquisition}
              playlists={libraryPlaylists}
              offline={libraryPinned}
              port={port}
            >
              {children}
            </LibraryProvider>
          </TestQueueProvider>
        </PlaylistsProvider>
      </QueryClientProvider>
    );
  };
}

function failingPort(method: FailingMethod, err: Error): LibraryPort {
  return { ...createMemoryLibraryPort({ warn }), [method]: jest.fn(() => Promise.reject(err)) };
}

function loggedText(): string {
  return JSON.stringify(warn.mock.calls, (_key, value: unknown) =>
    value instanceof Error ? `${value.name}: ${value.message} ${value.stack ?? ''}` : value,
  );
}

beforeEach(() => {
  client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  warn = jest.fn();
});

afterEach(() => {
  client.clear();
});

describe.each([
  ['tracks', useLibraryTracks, 'getTracks'],
  ['albums', useLibraryAlbums, 'getLibraryAlbums'],
  ['artists', useLibraryArtists, 'getLibraryArtists'],
] as const)('a failed useLibrary%s load', (chip, useHook, method) => {
  it('logs the chip, its sort, the status and the failure class', async () => {
    const port = failingPort(
      method,
      new ApiError(SERVICE_UNAVAILABLE, SECRET, 'catalog.temporarily_unavailable', 'corr-1'),
    );
    const { result } = renderHook(() => useHook('', 'az', true), { wrapper: wrapperFor(port) });

    await waitFor(() => expect(result.current.error).not.toBeNull());

    expect(warn).toHaveBeenCalledWith(`[library] ${chip} query failed`, {
      sort: 'az',
      isSearching: false,
      status: 503,
      code: 'catalog.temporarily_unavailable',
      failure: 'server',
      corr_id: 'corr-1',
    });
  });

  it('classifies an unreachable API as a network failure of a search', async () => {
    const port = failingPort(method, new NetworkError('transport', `API ${SECRET} is unreachable`));
    const { result } = renderHook(() => useHook(SECRET, 'recent', true), {
      wrapper: wrapperFor(port),
    });

    await waitFor(() => expect(result.current.error).not.toBeNull());

    expect(loggedText()).not.toContain(SECRET);
    expect(warn).toHaveBeenCalledWith(`[library] ${chip} query failed`, {
      sort: 'recent',
      isSearching: true,
      failure: 'network',
    });
  });

  it('logs nothing while the query keeps answering', async () => {
    const { result } = renderHook(() => useHook('', 'recent', true), {
      wrapper: wrapperFor(createMemoryLibraryPort({ warn })),
    });

    await waitFor(() => expect(result.current.isLoading).toBe(false));

    expect(warn).not.toHaveBeenCalled();
  });
});

describe('a failed usePlaylistActions load', () => {
  it('logs the chip and surfaces the error on the playlists view', async () => {
    const memory = createMemoryLibraryPort({ warn });
    const port = {
      ...memory,
      getPlaylists: jest.fn(() => Promise.reject(new ApiError(500, SECRET, 'internal', 'corr-2'))),
    };
    const { result } = renderHook(
      () => {
        const pl = usePlaylistActions();
        return usePlaylistsView({ pl, sort: 'az', onPlaylistPress: jest.fn() });
      },
      { wrapper: wrapperFor(port) },
    );

    await waitFor(() => expect(result.current.view.error).not.toBeNull());

    expect(loggedText()).not.toContain(SECRET);
    expect(warn).toHaveBeenCalledWith('[library] playlists query failed', {
      isSearching: false,
      status: 500,
      code: 'internal',
      failure: 'server',
      corr_id: 'corr-2',
    });
  });
});
