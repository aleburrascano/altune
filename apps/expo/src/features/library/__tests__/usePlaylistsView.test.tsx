import { TestPlaybackPorts } from '@testing/fakes/playback/TestPlaybackPorts';
import { testLibraryAcquisition } from '@testing/fakes/download/testAcquisition';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, renderHook, screen, waitFor } from '@testing-library/react-native';
import { isValidElement, type ReactElement, type ReactNode } from 'react';
import { asPlaylistId, type PlaylistDetailResponse } from '@shared/catalog';
import { playlistDetailResponseFactory } from '@testing/factories';
import { LibraryProvider } from '@features/library/view/LibraryProvider';
import { GROUP_PAGE_SIZE } from '@features/library/core/listPaging';
import { usePlaylistActions } from '@features/library/view/usePlaylistActions';
import { usePlaylistsView } from '@features/library/view/usePlaylistsView';
import { createMemoryLibraryPort } from '@testing/fakes/library/inMemoryLibraryPort';
import type { LibraryPort } from '@features/library/ports/ports';
import { SortControl } from '@shared/ui';
import { warmUpFirstRender } from '@testing/warmUpFirstRender';
import { createMemoryPlaylistsPort } from '@testing/fakes/library/inMemoryPlaylistsPort';
import { PlaylistsProvider, libraryPlaylists } from '@testing/fakes/mobile/playlistBridges';
import { libraryPinned } from '@testing/fakes/offline/testOffline';

const playlistsPort = createMemoryPlaylistsPort();

const FULL_PAGES = 2;
const PARTIAL_PAGE = 20;
const PLAYLIST_COUNT = GROUP_PAGE_SIZE * FULL_PAGES + PARTIAL_PAGE;
const FITS_IN_ONE_PAGE = 2;
const CREATED_YEAR = 2026;
const ONE_SECOND_MS = 1000;
const FIRST_CREATED_MS = Date.UTC(CREATED_YEAR, 0, 1);

interface WrapperProps {
  readonly children: ReactNode;
}

const playlists: PlaylistDetailResponse[] = Array.from({ length: PLAYLIST_COUNT }, (_unused, i) =>
  playlistDetailResponseFactory.build({
    id: asPlaylistId(`pl-${i}`),
    name: `Playlist ${i}`,
    created_at: new Date(FIRST_CREATED_MS - i * ONE_SECOND_MS).toISOString(),
    updated_at: new Date(FIRST_CREATED_MS - i * ONE_SECOND_MS).toISOString(),
  }),
);

const servedPlaylistCounts: number[] = [];

function recordingPort(seeded: PlaylistDetailResponse[]) {
  const memory = createMemoryLibraryPort({ playlists: seeded });
  async function getPlaylists(
    ...[page, signal]: Parameters<LibraryPort['getPlaylists']>
  ): ReturnType<LibraryPort['getPlaylists']> {
    const served = await memory.getPlaylists(page, signal);
    servedPlaylistCounts.push(served.items.length);
    return served;
  }
  return { ...memory, getPlaylists: jest.fn(getPlaylists) };
}

let port = recordingPort(playlists);

function noop(): undefined {
  return undefined;
}

function PlaylistsScreen(): ReactElement {
  const pl = usePlaylistActions();
  const { view } = usePlaylistsView({ pl, onPlaylistPress: noop });
  return (
    <>
      <SortControl
        action="library.sort.open"
        testID="library-sort"
        count={view.count}
        noun={view.noun}
        sortKey="recent"
        options={view.options}
        onSortChange={noop}
      />
      {view.content}
    </>
  );
}

let client: QueryClient;
function wrapper({ children }: WrapperProps) {
  return (
    <QueryClientProvider client={client}>
      <PlaylistsProvider port={playlistsPort}>
        <TestPlaybackPorts>
          <LibraryProvider
            acquisition={testLibraryAcquisition}
            playlists={libraryPlaylists(playlistsPort)}
            offline={libraryPinned}
            port={port}
          >
            {children}
          </LibraryProvider>
        </TestPlaybackPorts>
      </PlaylistsProvider>
    </QueryClientProvider>
  );
}

function scrollToEnd(): void {
  fireEvent(screen.getByTestId('library-playlists-grid'), 'endReached');
}

function showsPlaylistCount(count: number): Promise<void> {
  return waitFor(() => expect(screen.getByText(`${count} playlists`)).toBeTruthy());
}

function WarmUpPlaylistsScreen(): ReactElement {
  const pl = usePlaylistActions();
  const { content } = usePlaylistsView({ pl, onPlaylistPress: noop }).view;
  if (!isValidElement(content)) throw new Error('playlists view content is not an element');
  return content;
}

warmUpFirstRender(async () => {
  const warmUpClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const warmUpPort = recordingPort(playlists);
  render(
    <QueryClientProvider client={warmUpClient}>
      <PlaylistsProvider port={playlistsPort}>
        <TestPlaybackPorts>
          <LibraryProvider
            acquisition={testLibraryAcquisition}
            playlists={libraryPlaylists(playlistsPort)}
            offline={libraryPinned}
            port={warmUpPort}
          >
            <WarmUpPlaylistsScreen />
          </LibraryProvider>
        </TestPlaybackPorts>
      </PlaylistsProvider>
    </QueryClientProvider>,
  );
  await waitFor(() => expect(warmUpPort.getPlaylists).toHaveBeenCalledTimes(1));
});

beforeEach(() => {
  client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  servedPlaylistCounts.length = 0;
  port = recordingPort(playlists);
});

afterEach(() => client.clear());

describe('a library holding far more playlists than one page', () => {
  it('never takes more than a page of them in one response', async () => {
    render(<PlaylistsScreen />, { wrapper });

    await showsPlaylistCount(GROUP_PAGE_SIZE);

    expect(Math.max(...servedPlaylistCounts)).toBe(GROUP_PAGE_SIZE);
  });

  it('shows the next page of playlists once the grid is scrolled to its end', async () => {
    render(<PlaylistsScreen />, { wrapper });
    await showsPlaylistCount(GROUP_PAGE_SIZE);

    scrollToEnd();

    await showsPlaylistCount(GROUP_PAGE_SIZE * FULL_PAGES);
  });

  it('asks for each page once, from where the last one ended', async () => {
    render(<PlaylistsScreen />, { wrapper });
    await showsPlaylistCount(GROUP_PAGE_SIZE);

    scrollToEnd();
    await showsPlaylistCount(GROUP_PAGE_SIZE * FULL_PAGES);

    expect(port.getPlaylists.mock.calls.map(([page]) => page?.offset)).toEqual([
      0,
      GROUP_PAGE_SIZE,
    ]);
  });
});

describe('a library whose playlists all fit in one page', () => {
  it('stops asking once a page comes back short of a full one', async () => {
    port = recordingPort(playlists.slice(0, FITS_IN_ONE_PAGE));
    render(<PlaylistsScreen />, { wrapper });
    await showsPlaylistCount(FITS_IN_ONE_PAGE);

    scrollToEnd();
    scrollToEnd();

    expect(port.getPlaylists).toHaveBeenCalledTimes(1);
  });
});

interface SortProps {
  readonly sort: 'az' | 'recent';
}

describe('sorting playlists is the server job', () => {
  function viewWith(sort: 'az' | 'recent') {
    return renderHook(
      () => {
        const pl = usePlaylistActions(sort);
        return usePlaylistsView({ pl, onPlaylistPress: noop }).playlists;
      },
      { wrapper },
    );
  }

  it('asks the server for the A to Z order and shows the page in the order it came', async () => {
    const { result } = viewWith('az');

    await waitFor(() => expect(result.current).toHaveLength(GROUP_PAGE_SIZE));

    expect(port.getPlaylists.mock.calls.map(([page]) => page?.sort)).toEqual(['az']);
    expect(result.current.map((p) => p.id)).toEqual(
      playlists.slice(0, GROUP_PAGE_SIZE).map((p) => p.id),
    );
  });

  it('asks for recent by default and fetches no extra pages', async () => {
    const { result } = viewWith('recent');

    await waitFor(() => expect(result.current).toHaveLength(GROUP_PAGE_SIZE));

    expect(port.getPlaylists.mock.calls.map(([page]) => page?.sort)).toEqual(['recent']);
  });

  it('keeps each order in its own cache, so switching back does not show the other order', async () => {
    const { result, rerender } = renderHook(
      ({ sort }: SortProps) => usePlaylistActions(sort).playlists,
      { wrapper, initialProps: { sort: 'recent' } },
    );
    await waitFor(() => expect(result.current).toHaveLength(GROUP_PAGE_SIZE));

    rerender({ sort: 'az' });
    await waitFor(() =>
      expect(port.getPlaylists.mock.calls.map(([page]) => page?.sort)).toEqual(['recent', 'az']),
    );
  });
});
