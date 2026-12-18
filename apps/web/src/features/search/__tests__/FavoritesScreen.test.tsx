import type { SearchPorts } from '@features/search';
import { FavoritesScreen, SearchProvider } from '@features/search';
import { portsWith } from '@features/search/__tests__/searchHarness';
import type { FavoriteEntry, FavoriteList } from '@features/search/core/favorites';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { expectAccessible } from '@testing/axe';
import { FakePlaylistSheet } from '@testing/playlistSheetFake';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom';
import { describe, expect, it } from 'vitest';

const SERVER_TOTAL = 12;
const REMOVE_FAILED = "Couldn't remove Stay from your favourites.";
const LOAD_FAILED = "Couldn't load your favourites.";

function entryOf(patch: Partial<FavoriteEntry>): FavoriteEntry {
  return {
    key: 'fav-1',
    kind: 'track',
    title: 'First Light',
    subtitle: 'Ada Artist',
    imageUrl: null,
    source: null,
    ...patch,
  };
}

function listOf(items: readonly FavoriteEntry[], total = items.length): FavoriteList {
  return { items, total };
}

function LocationProbe() {
  const location = useLocation();
  return <p data-testid="location">{`${location.pathname}${location.search}`}</p>;
}

function renderFavorites(ports: SearchPorts) {
  const queries = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={queries}>
      <SearchProvider ports={ports} playlistSheet={FakePlaylistSheet}>
        <MemoryRouter initialEntries={['/favorites']}>
          <Routes>
            <Route path="/favorites" element={<FavoritesScreen />} />
            <Route path="*" element={<LocationProbe />} />
          </Routes>
        </MemoryRouter>
      </SearchProvider>
    </QueryClientProvider>,
  );
  return userEvent.setup();
}

function portsListing(list: () => Promise<FavoriteList>, remove = () => Promise.resolve()) {
  return portsWith({}, { favorites: { list, add: () => Promise.resolve(), remove } });
}

const MIXED = listOf([
  entryOf({ key: 'p1', kind: 'playlist', title: 'Road Trip', subtitle: null }),
  entryOf({ key: 't1', kind: 'track', title: 'Newest Song' }),
  entryOf({ key: 'x1', kind: 'other', title: 'Mystery' }),
  entryOf({ key: 'a1', kind: 'artist', title: 'Ada Artist', subtitle: null }),
  entryOf({ key: 't2', kind: 'track', title: 'Older Song' }),
  entryOf({ key: 'b1', kind: 'album', title: 'Dawn', subtitle: 'Ada Artist' }),
]);

describe('the favourites page', () => {
  it('shows the server total and groups by kind in a fixed order, keeping the server order inside a group', async () => {
    renderFavorites(portsListing(() => Promise.resolve(listOf(MIXED.items, SERVER_TOTAL))));

    expect(await screen.findByText(`${SERVER_TOTAL} favourites`)).toBeVisible();
    const headings = screen.getAllByRole('heading', { level: 2 }).map((node) => node.textContent);
    expect(headings).toEqual(['Artists', 'Albums', 'Songs', 'Playlists']);
    const songs = screen.getByRole('region', { name: 'Songs' });
    expect(
      within(songs)
        .getAllByRole('link')
        .map((link) => link.textContent),
    ).toEqual(['Newest Song', 'Older Song']);
    expect(screen.queryByText('Mystery')).not.toBeInTheDocument();
  });

  it('says one favourite in the singular', async () => {
    renderFavorites(portsListing(() => Promise.resolve(listOf([entryOf({})]))));

    expect(await screen.findByText('1 favourite')).toBeVisible();
  });

  it('leaves out a group that has no favourite', async () => {
    renderFavorites(
      portsListing(() => Promise.resolve(listOf([entryOf({ kind: 'album', title: 'Dawn' })]))),
    );

    await screen.findByRole('heading', { name: 'Albums' });

    expect(screen.queryByRole('heading', { name: 'Artists' })).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Songs' })).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Playlists' })).not.toBeInTheDocument();
  });

  it('[favorites.item.open] opens the page of a favourite that has a source', async () => {
    const withSource = entryOf({ source: { provider: 'deezer', externalId: '42' } });
    const user = renderFavorites(portsListing(() => Promise.resolve(listOf([withSource]))));

    await user.click(await screen.findByRole('link', { name: 'First Light' }));

    expect(screen.getByTestId('location')).toHaveTextContent(
      '/track/deezer/42?q=First+Light+Ada+Artist',
    );
  });

  it('[favorites.item.open] opens a search for a favourite saved before sources', async () => {
    const old = entryOf({ key: 'old', kind: 'album', title: 'Dawn', subtitle: 'Ada Artist' });
    const user = renderFavorites(portsListing(() => Promise.resolve(listOf([old]))));

    await user.click(await screen.findByRole('link', { name: 'Dawn' }));
    expect(screen.getByTestId('location')).toHaveTextContent('/search?q=Dawn+Ada+Artist');
  });

  it('[favorites.item.open] opens a search for a playlist even when it has a source', async () => {
    const playlist = entryOf({
      key: 'pl',
      kind: 'playlist',
      title: 'Road Trip',
      subtitle: null,
      source: { provider: 'deezer', externalId: '7' },
    });
    const user = renderFavorites(portsListing(() => Promise.resolve(listOf([playlist]))));

    await user.click(await screen.findByRole('link', { name: 'Road Trip' }));

    expect(screen.getByTestId('location')).toHaveTextContent('/search?q=Road+Trip');
  });

  it('[favorites.item.remove] takes the row away when it is unfavourited', async () => {
    const removed: string[] = [];
    let items = [entryOf({ key: 'a', title: 'Keep' }), entryOf({ key: 'b', title: 'Drop' })];
    const user = renderFavorites(
      portsListing(
        () => Promise.resolve(listOf(items)),
        () => {
          removed.push('Drop');
          items = items.filter((item) => item.key !== 'b');
          return Promise.resolve();
        },
      ),
    );

    await user.click(await screen.findByRole('button', { name: 'Remove Drop from favourites' }));

    expect(screen.queryByRole('link', { name: 'Drop' })).not.toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Keep' })).toBeVisible();
    expect(removed).toEqual(['Drop']);
    expect(await screen.findByText('1 favourite')).toBeVisible();
  });

  it('keeps the row and says why when removing fails', async () => {
    const user = renderFavorites(
      portsListing(
        () => Promise.resolve(listOf([entryOf({ title: 'Stay' })])),
        () => Promise.reject(new Error('down')),
      ),
    );

    await user.click(await screen.findByRole('button', { name: 'Remove Stay from favourites' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(REMOVE_FAILED);
    expect(screen.getByRole('link', { name: 'Stay' })).toBeVisible();
  });

  it('shows the empty state when there are no favourites', async () => {
    renderFavorites(portsListing(() => Promise.resolve(listOf([]))));

    expect(await screen.findByRole('heading', { name: 'No favourites yet' })).toBeVisible();
    expect(
      screen.getByText('Tap the heart on an artist, album or song to keep it here.'),
    ).toBeVisible();
  });

  it('says it is loading until the list arrives', () => {
    renderFavorites(portsListing(() => new Promise<FavoriteList>(() => undefined)));

    expect(screen.getByText('Loading favourites…')).toBeVisible();
  });

  it('[favorites.list.retry] says the list failed to load and asks again on retry', async () => {
    let calls = 0;
    const user = renderFavorites(
      portsListing(() => {
        calls += 1;
        return calls === 1
          ? Promise.reject(new Error('down'))
          : Promise.resolve(listOf([entryOf({ title: 'Back Again' })]));
      }),
    );

    expect(await screen.findByRole('alert')).toHaveTextContent(LOAD_FAILED);
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('link', { name: 'Back Again' })).toBeVisible();
  });

  it('a11y: the screen with favourites has no axe violations', async () => {
    renderFavorites(portsListing(() => Promise.resolve(MIXED)));
    await screen.findByRole('heading', { name: 'Artists' });

    await expectAccessible();
  });

  it('a11y: the empty screen has no axe violations', async () => {
    renderFavorites(portsListing(() => Promise.resolve(listOf([]))));
    await screen.findByRole('heading', { name: 'No favourites yet' });

    await expectAccessible();
  });
});
