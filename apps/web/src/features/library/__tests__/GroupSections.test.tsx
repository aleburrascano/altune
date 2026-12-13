import { portsWith, renderLibrary } from '@features/library/__tests__/libraryHarness';
import type { AlbumRequest } from '@features/library/ports/libraryPorts';
import { ApiError } from '@shared/failure';
import { expectAccessible } from '@testing/axe';
import { albumOf, playlistOf, trackOf, trackPageOf } from '@testing/libraryFakes';
import { screen, waitFor, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const SERVER_ERROR = 500;
const ARTIST = '/library/artists/art-1?title=Ada+Artist';

async function findAlbumCard(name: string): Promise<HTMLElement> {
  const section = await screen.findByRole('region', { name: 'Albums' });
  return within(section).findByRole('link', { name });
}

function songs() {
  return () => Promise.resolve(trackPageOf([trackOf({ id: 'a', title: 'First Light' })]));
}

describe('the albums section of an artist page', () => {
  it('asks the server for the albums of the artist key and links each card to its page', async () => {
    const asked: AlbumRequest[] = [];
    renderLibrary(
      portsWith({
        library: {
          tracks: songs(),
          albums: (request) => {
            asked.push(request);
            return Promise.resolve({ items: [albumOf({ album: 'Dawn' })], total: 1 });
          },
        },
      }),
      ARTIST,
    );

    const link = await findAlbumCard('Dawn');

    expect(asked[0]).toMatchObject({ artistKey: 'art-1', q: '', sort: null });
    expect(link.getAttribute('href')).toContain('/library/albums/album-identity-1?');
    expect(screen.getByRole('heading', { name: 'Albums' })).toBeVisible();
    expect(screen.getByRole('heading', { name: 'Songs' })).toBeVisible();
  });

  it('leaves the section out when the artist has no albums in the library', async () => {
    renderLibrary(portsWith({ library: { tracks: songs() } }), ARTIST);
    await screen.findByText('First Light');

    expect(screen.queryByRole('heading', { name: 'Albums' })).toBeNull();
  });

  it('says it could not load the albums and retries', async () => {
    let calls = 0;
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: songs(),
          albums: () => {
            calls += 1;
            return calls === 1
              ? Promise.reject(new ApiError(SERVER_ERROR, 'boom', undefined))
              : Promise.resolve({ items: [albumOf({ album: 'Dawn' })], total: 1 });
          },
        },
      }),
      ARTIST,
    );

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load your albums.");
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await findAlbumCard('Dawn')).toBeVisible();
  });

  it('does not ask for albums on an album page', async () => {
    const asked: AlbumRequest[] = [];
    renderLibrary(
      portsWith({
        library: {
          tracks: songs(),
          albums: (request) => {
            asked.push(request);
            return Promise.resolve({ items: [], total: 0 });
          },
        },
      }),
      '/library/albums/alb-1?title=Dawn',
    );
    await screen.findByText('First Light');

    expect(asked).toEqual([]);
    expect(screen.queryByRole('heading', { name: 'Songs' })).toBeNull();
  });

  it('a11y: the artist page with albums and songs has no axe violations', async () => {
    renderLibrary(
      portsWith({
        library: {
          tracks: songs(),
          albums: () => Promise.resolve({ items: [albumOf({ album: 'Dawn' })], total: 1 }),
        },
      }),
      ARTIST,
    );
    await findAlbumCard('Dawn');
    await screen.findByText('First Light');

    await expectAccessible();
  });
});

function enclosing(element: HTMLElement, selector: string): HTMLElement {
  const found = element.closest<HTMLElement>(selector);
  if (found === null) throw new Error(`no ${selector} around the element`);
  return found;
}

describe('the empty states', () => {
  it('offers Find music from an empty library of songs, albums and artists', async () => {
    const user = renderLibrary(portsWith({}), '/library?view=tracks');
    expect(await screen.findByRole('heading', { name: 'No songs yet' })).toBeVisible();
    expect(screen.getByRole('link', { name: 'Find music' })).toHaveAttribute('href', '/search');

    await user.click(screen.getByRole('button', { name: 'Albums' }));
    expect(await screen.findByRole('heading', { name: 'No albums yet' })).toBeVisible();
    expect(screen.getByRole('link', { name: 'Find music' })).toHaveAttribute('href', '/search');

    await user.click(screen.getByRole('button', { name: 'Artists' }));
    expect(await screen.findByRole('heading', { name: 'No artists yet' })).toBeVisible();
    expect(screen.getByRole('link', { name: 'Find music' })).toHaveAttribute('href', '/search');
  });

  it('offers New playlist from an empty list of playlists and opens the name dialog', async () => {
    const user = renderLibrary(portsWith({}), '/library');
    const empty = enclosing(
      await screen.findByRole('heading', { name: 'No playlists yet' }),
      '.empty',
    );

    await user.click(within(empty).getByRole('button', { name: 'New playlist' }));

    expect(await screen.findByRole('dialog')).toBeVisible();
  });

  it('offers no Find music when a search matched nothing', async () => {
    renderLibrary(portsWith({}), '/library?view=tracks&q=zzz');

    expect(await screen.findByText('No songs match.')).toBeVisible();
    expect(screen.queryByRole('link', { name: 'Find music' })).toBeNull();
  });

  it('a11y: the empty library has no axe violations', async () => {
    renderLibrary(portsWith({}), '/library?view=tracks');
    await screen.findByRole('heading', { name: 'No songs yet' });

    await expectAccessible();
  });
});

describe('the search of the playlists', () => {
  it('shows the search box on the Playlists chip and sends what is typed as q', async () => {
    const asked: string[] = [];
    const user = renderLibrary(
      portsWith({
        playlists: {
          list: (request) => {
            asked.push(request.q);
            return Promise.resolve({ items: [playlistOf({ name: 'Morning' })], total: 1 });
          },
        },
      }),
      '/library',
    );
    await screen.findByRole('link', { name: 'Morning' });

    await user.type(screen.getByRole('searchbox', { name: 'Search your library' }), 'mor{Enter}');

    await waitFor(() => {
      expect(asked).toContain('mor');
    });
    expect(asked[0]).toBe('');
  });

  it('keeps what the address carries, and says nothing matched without offering New playlist', async () => {
    renderLibrary(portsWith({}), '/library?q=zzz');

    expect(await screen.findByText('No playlists match.')).toBeVisible();
    expect(screen.getByRole('searchbox')).toHaveValue('zzz');
    expect(screen.getAllByRole('button', { name: 'New playlist' })).toHaveLength(1);
  });

  it('asks for two characters, as the other searches do', async () => {
    const user = renderLibrary(portsWith({}), '/library');
    await screen.findByRole('heading', { name: 'No playlists yet' });

    await user.type(screen.getByRole('searchbox'), 'a');

    expect(screen.getByText('Type at least 2 characters to search.')).toBeVisible();
  });
});
