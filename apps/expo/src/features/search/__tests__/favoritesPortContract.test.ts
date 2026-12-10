import type { Favorite, FavoriteRef } from '@features/search/core/favorites';
import { installFetch, parseJson, presentOrFail } from '@testing/typedDoubles';
import { asFavoriteKey } from '@shared/catalog';
import { signInTestUser } from '@testing/signInTestUser';
import { httpFavoritesPort } from '@testing/test/api';
import { createMemoryFavoritesPort } from '@testing/fakes/search/inMemory/favoritesPort';
import type { FavoritesPort } from '@features/search/ports/ports';

const { __http, fakeFetch } = require('@testing/doubles/fetch.js');

const FAVORITES_PATH = '/v1/discovery/favorites';
const NO_CONTENT_STATUS = 204;
const URL_ORIGIN_PATTERN = /^[a-z]+:\/\/[^/]+/;

const artist: FavoriteRef = { kind: 'artist', title: 'Artist One', subtitle: 'Artist' };
const lookAlike: FavoriteRef = { ...artist, kind: 'album' };

function wireFavorite(ref: FavoriteRef): Favorite {
  return {
    kind: ref.kind,
    key: asFavoriteKey(ref.title),
    title: ref.title,
    subtitle: ref.subtitle,
  };
}

function serveFavoritesOverHttp(): FavoritesPort {
  let stored: Favorite[] = [];
  installFetch((url: string, init?: RequestInit) => {
    const method = String(init?.method ?? 'GET').toUpperCase();
    const path = String(url).replace(URL_ORIGIN_PATTERN, '');
    if (path === FAVORITES_PATH) {
      const body = init?.body === undefined ? undefined : parseJson<FavoriteRef>(String(init.body));
      if (method === 'GET') {
        __http.replyOnce(`GET ${FAVORITES_PATH}`, {
          json: { items: stored, total: stored.length },
        });
      } else if (method === 'PUT') {
        const added = wireFavorite(presentOrFail(body));
        if (!stored.some((f) => f.kind === added.kind && f.key === added.key)) {
          stored = [added, ...stored];
        }
        __http.replyOnce(`PUT ${FAVORITES_PATH}`, { json: added });
      } else if (method === 'DELETE') {
        const removed = wireFavorite(presentOrFail(body));
        stored = stored.filter((f) => !(f.kind === removed.kind && f.key === removed.key));
        __http.replyOnce(`DELETE ${FAVORITES_PATH}`, { status: NO_CONTENT_STATUS });
      }
    }
    return fakeFetch(url, init);
  });
  return httpFavoritesPort;
}

beforeEach(async () => {
  await signInTestUser();
});

afterEach(() => {
  global.fetch = fakeFetch;
  __http.reset();
});

describe.each<[string, () => FavoritesPort]>([
  ['createMemoryFavoritesPort', () => createMemoryFavoritesPort()],
  ['httpFavoritesPort over HTTP', serveFavoritesOverHttp],
])('%s satisfies the FavoritesPort contract', (_name, freshPort) => {
  it('lists an empty store as no items', async () => {
    const port = freshPort();

    expect(await port.listFavorites()).toEqual({ items: [], total: 0 });
  });

  it('lists exactly the one favorite added', async () => {
    const port = freshPort();

    await port.addFavorite(artist);

    const listed = await port.listFavorites();
    expect(listed.total).toBe(1);
    expect(listed.items).toEqual([wireFavorite(artist)]);
  });

  it('lists a favorite added twice once', async () => {
    const port = freshPort();

    await port.addFavorite(artist);
    await port.addFavorite(artist);

    const listed = await port.listFavorites();
    expect(listed.items).toEqual([wireFavorite(artist)]);
    expect(listed.total).toBe(1);
  });

  it('empties the list again once the favorite is removed', async () => {
    const port = freshPort();
    await port.addFavorite(artist);
    expect((await port.listFavorites()).total).toBe(1);

    await port.removeFavorite(artist);

    expect(await port.listFavorites()).toEqual({ items: [], total: 0 });
  });

  it('keeps the original when a look-alike with the same key but another kind is removed', async () => {
    const port = freshPort();
    await port.addFavorite(artist);

    await port.removeFavorite(lookAlike);

    expect((await port.listFavorites()).items).toEqual([wireFavorite(artist)]);
  });
});
