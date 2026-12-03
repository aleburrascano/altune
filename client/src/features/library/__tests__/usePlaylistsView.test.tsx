import { testLibraryPlayer } from '@testing/fakes/player/testPlayers';
import { testLibraryQueue } from '@testing/fakes/queue/testQueues';
import { TestQueueProvider } from '@testing/fakes/queue/TestQueueProvider';
import { testLibraryAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, renderHook, screen, waitFor } from '@testing-library/react-native';
import { isValidElement, type ReactElement, type ReactNode } from 'react';
import { asPlaylistId, type PlaylistDetailResponse } from '@shared/catalog';
import { LibraryProvider } from '@features/library/view/LibraryProvider';
import { GROUP_PAGE_SIZE } from '@features/library/core/listPaging';
import { usePlaylistActions } from '@features/library/view/usePlaylistActions';
import { usePlaylistsView } from '@features/library/view/usePlaylistsView';
import { createMemoryLibraryPort } from '@testing/fakes/library/inMemoryLibraryPort';
import type { LibraryPort } from '@features/library/ports/ports';
import { SortControl } from '@shared/ui';
import { warmUpFirstRender } from '@testing/warmUpFirstRender';
import { createMemoryPlaylistsPort } from '@testing/fakes/playlists/inMemoryPlaylistsPort';
import { PlaylistsProvider, libraryPlaylists } from '@testing/fakes/mobile/playlistBridges';
import { libraryPinned } from '@testing/fakes/offline/testOffline';

const playlistsPort = createMemoryPlaylistsPort();

const FULL_PAGES = 2;
const PARTIAL_PAGE = 20;
const PLAYLIST_COUNT = GROUP_PAGE_SIZE * FULL_PAGES + PARTIAL_PAGE;
const FITS_IN_ONE_PAGE = 2;

const playlists: PlaylistDetailResponse[] = Array.from(
  { length: PLAYLIST_COUNT },
  (_unused, i) => ({
    id: asPlaylistId(`pl-${i}`),
    name: `Playlist ${i}`,
    track_count: 0,
    preview_artwork_urls: [],
    created_at: new Date(Date.UTC(2026, 0, 1) - i * 1000).toISOString(),
    updated_at: new Date(Date.UTC(2026, 0, 1) - i * 1000).toISOString(),
    total_duration_seconds: 0,
    tracks: [],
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

const noop = () => undefined;

function PlaylistsScreen(): ReactElement {
  const pl = usePlaylistActions();
  const { view } = usePlaylistsView({ pl, sort: 'recent', onPlaylistPress: noop });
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
function wrapper({ children }: { children: ReactNode }) {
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
}

function scrollToEnd(): void {
  fireEvent(screen.getByTestId('library-playlists-grid'), 'endReached');
}

function showsPlaylistCount(count: number): Promise<void> {
  return waitFor(() => expect(screen.getByText(`${count} playlists`)).toBeTruthy());
}

function WarmUpPlaylistsScreen(): ReactElement {
  const pl = usePlaylistActions();
  const { content } = usePlaylistsView({ pl, sort: 'recent', onPlaylistPress: noop }).view;
  if (!isValidElement(content)) throw new Error('playlists view content is not an element');
  return content;
}

warmUpFirstRender(async () => {
  const warmUpClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const warmUpPort = recordingPort(playlists);
  render(
    <QueryClientProvider client={warmUpClient}>
      <PlaylistsProvider port={playlistsPort}>
        <TestQueueProvider>
          <LibraryProvider
            player={testLibraryPlayer()}
            queue={testLibraryQueue()}
            acquisition={testLibraryAcquisition}
            playlists={libraryPlaylists}
            offline={libraryPinned}
            port={warmUpPort}
          >
            <WarmUpPlaylistsScreen />
          </LibraryProvider>
        </TestQueueProvider>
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

    await showsPlaylistCount(GROUP_PAGE_SIZE * 2);
  });

  it('asks for each page once, from where the last one ended', async () => {
    render(<PlaylistsScreen />, { wrapper });
    await showsPlaylistCount(GROUP_PAGE_SIZE);

    scrollToEnd();
    await showsPlaylistCount(GROUP_PAGE_SIZE * 2);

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

describe('sorting playlists A to Z', () => {
  function viewWith(sort: 'az' | 'recent') {
    return renderHook(
      () => {
        const pl = usePlaylistActions();
        return usePlaylistsView({ pl, sort, onPlaylistPress: noop }).playlists;
      },
      { wrapper },
    );
  }

  it('loads every remaining page and orders all of them A to Z', async () => {
    const { result } = viewWith('az');

    await waitFor(() => expect(result.current).toHaveLength(PLAYLIST_COUNT));

    const names = result.current.map((p) => p.name);
    expect(names).toEqual([...names].sort((a, b) => a.localeCompare(b)));
  });

  it('fetches no extra pages for the recent sort', async () => {
    const { result } = viewWith('recent');

    await waitFor(() => expect(result.current).toHaveLength(GROUP_PAGE_SIZE));

    expect(port.getPlaylists).toHaveBeenCalledTimes(1);
  });
});
