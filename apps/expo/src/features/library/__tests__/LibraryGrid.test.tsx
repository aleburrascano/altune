import { fireEvent, render, screen, within } from '@testing-library/react-native';
import { styleOf } from '@testing/nodeProps';
import type { ReactTestInstance } from 'react-test-renderer';
import type { AlbumGroup } from '@features/library/core/library/groups';
import type { ListRefresh } from '@features/library/core/library/view';
import { toAlbumTile, toArtistTile, toPlaylistTile } from '@features/library/core/library/rows';
import { AlbumsGrid, ArtistsGrid } from '@features/library/view/GroupGrids';
import { PlaylistsGrid } from '@features/library/view/playlists/Grid';
import { setPlatformOS } from '@testing/setPlatformOS';
import { playlistResponseFactory } from '@testing/factories';
import { WINDOW_WIDTH, setWindowWidth } from '@features/library/__tests__/setWindowWidth';

const THREE_COLUMNS = 3;
const FOUR_COLUMNS = 4;
const FIVE_COLUMNS = 5;
const NARROW_MEASURED_WIDTH = 400;
const TABLET_MEASURED_WIDTH = 688;
const WIDE_NATIVE_MEASURED_WIDTH = 968;
const TINY_MEASURED_WIDTH = 10;
const TABLET_PLAYLIST_COVER_SIZE = 221;
const NO_PREFIX_PATTERN = /^No /;

function idleRefresh(): ListRefresh {
  return { onRefresh: jest.fn(), refreshing: false };
}

describe('library list shells — empty state', () => {
  it('shows the albums empty label when there are no albums', () => {
    render(
      <AlbumsGrid
        albums={[]}
        emptyLabel="No albums yet"
        refresh={idleRefresh()}
        onAlbumPress={jest.fn()}
      />,
    );

    expect(screen.getByText('No albums yet')).toBeTruthy();
  });

  it('shows the artists empty label when there are no artists', () => {
    render(
      <ArtistsGrid
        artists={[]}
        emptyLabel="No artists yet"
        refresh={idleRefresh()}
        onArtistPress={jest.fn()}
      />,
    );

    expect(screen.getByText('No artists yet')).toBeTruthy();
  });

  it('offers only the create cell — no empty message — when there are no playlists', () => {
    render(
      <PlaylistsGrid
        playlists={[]}
        refresh={idleRefresh()}
        onPlaylistPress={jest.fn()}
        onCreatePress={jest.fn()}
      />,
    );

    expect(screen.getByTestId('library-create-playlist')).toBeTruthy();
    expect(screen.queryByText(NO_PREFIX_PATTERN)).toBeNull();
  });
});

describe('library list shells — pull to refresh', () => {
  it.each([
    [
      'albums',
      'library-albums-grid',
      (refresh: ListRefresh) =>
        render(
          <AlbumsGrid
            albums={[]}
            emptyLabel="No albums yet"
            refresh={refresh}
            onAlbumPress={jest.fn()}
          />,
        ),
    ],
    [
      'artists',
      'library-artists-grid',
      (refresh: ListRefresh) =>
        render(
          <ArtistsGrid
            artists={[]}
            emptyLabel="No artists yet"
            refresh={refresh}
            onArtistPress={jest.fn()}
          />,
        ),
    ],
    [
      'playlists',
      'library-playlists-grid',
      (refresh: ListRefresh) =>
        render(
          <PlaylistsGrid
            playlists={[]}
            refresh={refresh}
            onPlaylistPress={jest.fn()}
            onCreatePress={jest.fn()}
          />,
        ),
    ],
  ])('asks the %s list to refresh when the user pulls it down', (_name, gridTestId, renderList) => {
    const refresh = idleRefresh();
    renderList(refresh);

    fireEvent(screen.getByTestId(gridTestId), 'refresh');

    expect(refresh.onRefresh).toHaveBeenCalledTimes(1);
  });
});

const { Platform } = require('react-native');

beforeEach(() => {
  setWindowWidth(WINDOW_WIDTH.phone);
});

const { asPlaylistId: probeAsPlaylistId } = require('@shared/catalog');

const probeAlbumList: AlbumGroup[] = Array.from({ length: 12 }, (_, i) => ({
  key: `al-${i}`,
  identity_key: `album ${i}|artist`,
  album: `Album ${i}`,
  artist: 'Artist',
  artwork_url: null,
  year: null,
  track_count: 1,
  most_recent_added_at: '2026-01-01T00:00:00Z',
}));

const probeArtistList = Array.from({ length: 12 }, (_, i) => ({
  key: `ar-${i}`,
  identity_key: `artist ${i}`,
  artist: `Artist ${i}`,
  artwork_url: null,
  track_count: 1,
  most_recent_added_at: '2026-01-01T00:00:00Z',
}));

const probePlaylistList = Array.from({ length: 11 }, (_, i) =>
  playlistResponseFactory.build({
    id: probeAsPlaylistId(i === 0 ? 'pl-probe' : `pl-${i}`),
    name: `Road Trip ${i}`,
    track_count: 12,
    preview_artwork_urls: [],
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
  }),
);

function probeAlbums(paging?: ReturnType<typeof probePaging>) {
  const pagingProps = paging ? { paging } : undefined;
  return render(
    <AlbumsGrid
      albums={probeAlbumList.map(toAlbumTile)}
      emptyLabel="No albums yet"
      refresh={idleRefresh()}
      onAlbumPress={jest.fn()}
      {...pagingProps}
    />,
  );
}

function probeArtists() {
  return render(
    <ArtistsGrid
      artists={probeArtistList.map(toArtistTile)}
      emptyLabel="No artists yet"
      refresh={idleRefresh()}
      onArtistPress={jest.fn()}
    />,
  );
}

function probePlaylists(paging?: ReturnType<typeof probePaging>) {
  const pagingProps = paging ? { paging } : undefined;
  return render(
    <PlaylistsGrid
      playlists={probePlaylistList.map(toPlaylistTile)}
      refresh={idleRefresh()}
      onPlaylistPress={jest.fn()}
      onCreatePress={jest.fn()}
      {...pagingProps}
    />,
  );
}

const GRID = /^library-(albums|artists|playlists)-grid$/;
const CELL = /^library-(album-|artist-|playlist-|create-playlist$)/;

function measureGrid(width: number) {
  fireEvent(screen.getByTestId(GRID), 'layout', {
    nativeEvent: { layout: { x: 0, y: 0, width, height: 800 } },
  });
}

function firstRow(): ReactTestInstance {
  let row: ReactTestInstance | null = screen.getAllByTestId(CELL)[0]!.parent;
  while (row != null && typeof row.type !== 'string') row = row.parent;
  return row!;
}

function gridColumnCount(): number {
  return within(firstRow()).getAllByTestId(CELL).length;
}

function playlistCover(): ReactTestInstance {
  const cell = screen.getByTestId('library-playlist-pl-probe');
  return cell.findAll((node) => node !== cell && typeof node.type === 'string')[0]!;
}

function playlistCoverSize(): number {
  const { width } = styleOf(playlistCover());
  if (typeof width !== 'number') throw new Error('the playlist cover has no numeric width');
  return width;
}

describe('library grids — wide web layout', () => {
  const originalOS = Platform.OS;
  const wideWeb = { minColumns: 5 };

  beforeEach(() => {
    setPlatformOS('web');
    setWindowWidth(WINDOW_WIDTH.desktop);
  });

  afterEach(() => {
    setPlatformOS(originalOS);
  });

  it('gives the albums grid at least 5 columns at 1440px', () => {
    probeAlbums();

    expect(gridColumnCount()).toBeGreaterThanOrEqual(wideWeb.minColumns);
  });

  it('gives the playlists grid at least 5 columns at 1440px', () => {
    probePlaylists();

    expect(gridColumnCount()).toBeGreaterThanOrEqual(wideWeb.minColumns);
  });

  it('widens the gap between albums-grid columns at a wide width', () => {
    probeAlbums();
    expect(firstRow()).toHaveStyle({ gap: 24 });

    setPlatformOS('ios');
    screen.unmount();
    probeAlbums();

    expect(firstRow()).toHaveStyle({ gap: 12 });
  });
});

interface PagingOverrides {
  isFetchingNextPage: boolean;
  nextPageFailed: boolean;
}

function probePaging(overrides: Partial<PagingOverrides> = {}) {
  return {
    onEndReached: jest.fn(),
    isFetchingNextPage: false,
    nextPageFailed: false,
    onRetryNextPage: jest.fn(),
    ...overrides,
  };
}

describe('library grids — wide web, measured inside the app shell (#2842)', () => {
  const originalOS = Platform.OS;
  const MEASURED_AT_1440 = 1168;

  beforeEach(() => {
    setPlatformOS('web');
    setWindowWidth(WINDOW_WIDTH.desktop);
  });

  afterEach(() => {
    setPlatformOS(originalOS);
  });

  it('gives the artists grid at least 5 columns at 1440px', () => {
    probeArtists();

    expect(gridColumnCount()).toBeGreaterThanOrEqual(FIVE_COLUMNS);
  });

  it.each([
    ['albums', probeAlbums],
    ['artists', probeArtists],
    ['playlists', probePlaylists],
  ])(
    'keeps the %s grid at 5 or more columns once it measures its real width beside the sidebar',
    (_name, renderGrid) => {
      renderGrid();

      measureGrid(MEASURED_AT_1440);

      expect(gridColumnCount()).toBeGreaterThanOrEqual(FIVE_COLUMNS);
    },
  );

  it('fits every playlist cover of a row inside the measured width', () => {
    probePlaylists();

    measureGrid(MEASURED_AT_1440);

    expect(playlistCoverSize()).toBeGreaterThan(0);
    expect(gridColumnCount() * playlistCoverSize()).toBeLessThanOrEqual(MEASURED_AT_1440);
  });

  it('follows the measured width across a resize and back', () => {
    probePlaylists();
    measureGrid(MEASURED_AT_1440);
    const wideColumns = gridColumnCount();
    const wideCover = playlistCoverSize();

    measureGrid(NARROW_MEASURED_WIDTH);
    const narrowColumns = gridColumnCount();

    measureGrid(MEASURED_AT_1440);

    expect(narrowColumns).toBeLessThan(wideColumns);
    expect(gridColumnCount()).toBe(wideColumns);
    expect(playlistCoverSize()).toBe(wideCover);
  });

  it('asks the wide albums grid for its next page at the end of the list', () => {
    const paging = probePaging();
    probeAlbums(paging);
    measureGrid(MEASURED_AT_1440);

    fireEvent(screen.getByTestId('library-albums-grid'), 'endReached');

    expect(paging.onEndReached).toHaveBeenCalledTimes(1);
  });

  it('offers the load-more retry under the wide playlists grid when its next page failed', () => {
    const paging = probePaging({ nextPageFailed: true });
    probePlaylists(paging);
    measureGrid(MEASURED_AT_1440);

    fireEvent.press(screen.getByTestId('library-load-more-retry'));

    expect(paging.onRetryNextPage).toHaveBeenCalledTimes(1);
  });

  it('shows the loading-more footer under the wide albums grid while its next page loads', () => {
    probeAlbums(probePaging({ isFetchingNextPage: true }));

    expect(screen.getByText('Loading more…')).toBeTruthy();
  });

  it('keeps the tablet tier of 3 cover columns at 999px on web', () => {
    setWindowWidth(WINDOW_WIDTH.justUnderWideWeb);
    probeAlbums();

    expect(gridColumnCount()).toBe(THREE_COLUMNS);
  });
});

describe('library grids — native and narrow web keep their pre-#2842 columns once measured', () => {
  const originalOS = Platform.OS;

  afterEach(() => {
    setPlatformOS(originalOS);
  });

  it('keeps 3 albums columns on a 720pt native tablet whose grid measures 688 inside the padding', () => {
    setPlatformOS('ios');
    setWindowWidth(WINDOW_WIDTH.tablet);
    probeAlbums();

    measureGrid(TABLET_MEASURED_WIDTH);

    expect(gridColumnCount()).toBe(THREE_COLUMNS);
  });

  it('keeps 221pt playlist covers on a 720pt native tablet once measured', () => {
    setPlatformOS('ios');
    setWindowWidth(WINDOW_WIDTH.tablet);
    probePlaylists();

    measureGrid(TABLET_MEASURED_WIDTH);

    expect(gridColumnCount()).toBe(THREE_COLUMNS);
    expect(playlistCoverSize()).toBe(TABLET_PLAYLIST_COVER_SIZE);
  });

  it('keeps 4 albums columns on a 1000pt native tablet whose grid measures 968', () => {
    setPlatformOS('android');
    setWindowWidth(WINDOW_WIDTH.wideWeb);
    probeAlbums();

    measureGrid(WIDE_NATIVE_MEASURED_WIDTH);

    expect(gridColumnCount()).toBe(FOUR_COLUMNS);
  });

  it('keeps 5 artists columns on a 720pt native tablet once measured', () => {
    setPlatformOS('ios');
    setWindowWidth(WINDOW_WIDTH.tablet);
    probeArtists();

    measureGrid(TABLET_MEASURED_WIDTH);

    expect(gridColumnCount()).toBe(FIVE_COLUMNS);
  });

  it('keeps 3 albums columns on a 720px narrow web window whose grid measures 688', () => {
    setPlatformOS('web');
    setWindowWidth(WINDOW_WIDTH.tablet);
    probeAlbums();

    measureGrid(TABLET_MEASURED_WIDTH);

    expect(gridColumnCount()).toBe(THREE_COLUMNS);
  });
});

describe('library grids — playlist cover size at a tiny measured width', () => {
  const originalOS = Platform.OS;

  beforeEach(() => {
    setPlatformOS('web');
    setWindowWidth(WINDOW_WIDTH.desktop);
  });

  afterEach(() => {
    setPlatformOS(originalOS);
  });

  it('never returns a negative playlist cover size once the grid measures a very narrow width', () => {
    probePlaylists();

    measureGrid(TINY_MEASURED_WIDTH);

    expect(playlistCoverSize()).toBeGreaterThanOrEqual(0);
  });

  it('ignores a zero-width layout event and keeps the window-fallback cover size', () => {
    probePlaylists();
    const fallbackSize = playlistCoverSize();

    measureGrid(0);

    expect(playlistCoverSize()).toBe(fallbackSize);
  });
});
