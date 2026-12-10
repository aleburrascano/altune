import { testApis } from '@testing/test/api';
import { expectAbortsInFlight } from '@shared/apiClient/__tests__/abortInFlight';
import { signedInWith } from '@shared/apiClient/__tests__/sessionLookup';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';

const { __http } = require('@testing/doubles/fetch.js');
const { addFavorite, listFavorites, removeFavorite } = testApis.favorites;

beforeEach(() => {
  signedInWith();
});

describe('listFavorites', () => {
  it('GETs the discovery favorites collection and resolves the items and total', async () => {
    __http.reply('GET /v1/discovery/favorites', {
      status: 200,
      json: {
        items: [{ kind: 'artist', key: 'don toliver', title: 'Don Toliver' }],
        total: 1,
      },
    });

    await expect(listFavorites()).resolves.toEqual({
      items: [{ kind: 'artist', key: 'don toliver', title: 'Don Toliver' }],
      total: 1,
    });
    expect(__http.last().method).toBe('GET');
    expect(__http.last().path).toBe('/v1/discovery/favorites');
  });

  it('keeps the subtitle and image_url of an entry that carries them', async () => {
    __http.reply('GET /v1/discovery/favorites', {
      status: 200,
      json: {
        items: [
          {
            kind: 'track',
            key: 'don toliver|no idea',
            title: 'No Idea',
            subtitle: 'Don Toliver',
            image_url: 'https://img/1.jpg',
          },
        ],
        total: 1,
      },
    });

    const { items } = await listFavorites();

    expect(items[0]).toEqual({
      kind: 'track',
      key: 'don toliver|no idea',
      title: 'No Idea',
      subtitle: 'Don Toliver',
      image_url: 'https://img/1.jpg',
    });
  });

  it.each(['unknown', 'playlist', 'podcast'])(
    'leaves out an entry of the kind %s, which this client cannot show, and keeps the rest',
    async (kind) => {
      __http.reply('GET /v1/discovery/favorites', {
        status: 200,
        json: {
          items: [
            { kind, key: 'k', title: 'T' },
            { kind: 'artist', key: 'don toliver', title: 'Don Toliver' },
          ],
          total: 2,
        },
      });

      await expect(listFavorites()).resolves.toEqual({
        items: [{ kind: 'artist', key: 'don toliver', title: 'Don Toliver' }],
        total: 2,
      });
    },
  );

  it.each([
    ['an entry with a non-string kind', { kind: 7, key: 'k', title: 'T' }, 'kind'],
    ['an entry missing its key', { kind: 'artist', title: 'T' }, 'key'],
    ['an entry with a non-string title', { kind: 'artist', key: 'k', title: 7 }, 'title'],
  ])(
    'rejects %s with a ContractError naming the field, rather than seeding the saved set from it',
    async (_label, item, field) => {
      __http.reply('GET /v1/discovery/favorites', {
        status: 200,
        json: { items: [item], total: 1 },
      });

      await expect(listFavorites()).rejects.toMatchObject({
        name: 'ContractError',
        at: `FavoritesResponse.items[0].${field}`,
      });
    },
  );

  describe('an entry whose key is empty, as discovery treats a result with an empty favorite_key', () => {
    it('is left out of the list instead of failing the whole response', async () => {
      __http.reply('GET /v1/discovery/favorites', {
        status: 200,
        json: {
          items: [
            { kind: 'artist', key: '', title: '!!!' },
            { kind: 'artist', key: 'don toliver', title: 'Don Toliver' },
          ],
          total: 2,
        },
      });

      await expect(listFavorites()).resolves.toEqual({
        items: [{ kind: 'artist', key: 'don toliver', title: 'Don Toliver' }],
        total: 2,
      });
    });

    it('is logged once per skipped entry, naming the field and the running count and nothing the user typed', async () => {
      const logs = recordLogs();
      __http.reply('GET /v1/discovery/favorites', {
        status: 200,
        json: {
          items: [
            { kind: 'artist', key: '', title: 'Secret Title' },
            { kind: 'artist', key: 'kept', title: 'Kept' },
            { kind: 'track', key: '', title: 'Another Secret', subtitle: 'Private Artist' },
          ],
          total: 3,
        },
      });

      await listFavorites();

      expect(logs.warnings).toEqual([
        [
          '[api] ignored an empty favorite key',
          { field: 'FavoritesResponse.items[0].key', count: 1 },
        ],
        [
          '[api] ignored an empty favorite key',
          { field: 'FavoritesResponse.items[2].key', count: 2 },
        ],
      ]);
      const USER_TEXT_PATTERN = /Secret|Private/;
      expect(logs.text()).not.toMatch(USER_TEXT_PATTERN);
    });

    it('logs nothing when every key is present', async () => {
      const logs = recordLogs();
      __http.reply('GET /v1/discovery/favorites', {
        status: 200,
        json: { items: [{ kind: 'artist', key: 'k', title: 'T' }], total: 1 },
      });

      await listFavorites();

      expect(logs.warnings).toEqual([]);
    });

    it('is refused as a ContractError when the server hands it back for a favorite just added', async () => {
      __http.reply('PUT /v1/discovery/favorites', {
        status: 200,
        json: { kind: 'artist', key: '', title: '!!!' },
      });

      const logs = recordLogs();

      await expect(
        addFavorite({ kind: 'artist', title: '!!!', subtitle: '' }),
      ).rejects.toMatchObject({ name: 'ContractError' });
      expect(logs.warnings).toEqual([]);
    });
  });

  it('rejects a body whose items is null with a ContractError', async () => {
    __http.reply('GET /v1/discovery/favorites', { status: 200, json: { items: null, total: 0 } });

    await expect(listFavorites()).rejects.toMatchObject({
      name: 'ContractError',
      at: 'FavoritesResponse.items',
    });
  });
});

describe('addFavorite', () => {
  it('PUTs the entity by kind/title/subtitle and lets the server derive the key it answers with', async () => {
    __http.reply('PUT /v1/discovery/favorites', {
      status: 200,
      json: {
        kind: 'track',
        key: 'don toliver|no idea',
        title: 'No Idea',
        subtitle: 'Don Toliver',
      },
    });

    const added = await addFavorite({
      kind: 'track',
      title: 'No Idea',
      subtitle: 'Don Toliver',
      image_url: 'https://img/1.jpg',
    });

    expect(added.key).toBe('don toliver|no idea');
    expect(__http.last().method).toBe('PUT');
    expect(JSON.parse(__http.last().body)).toEqual({
      kind: 'track',
      title: 'No Idea',
      subtitle: 'Don Toliver',
      image_url: 'https://img/1.jpg',
    });
  });

  it('never sends a client-derived key — the request body carries only the entity it names', async () => {
    __http.reply('PUT /v1/discovery/favorites', {
      status: 200,
      json: { kind: 'artist', key: 'don toliver', title: 'Don Toliver' },
    });

    await addFavorite({ kind: 'artist', title: 'Don Toliver', subtitle: '' });

    expect(JSON.parse(__http.last().body)).not.toHaveProperty('key');
    expect(JSON.parse(__http.last().body)).not.toHaveProperty('favorite_key');
  });

  it('rejects an added favorite that comes back without the key the saved set is looked up by', async () => {
    __http.reply('PUT /v1/discovery/favorites', {
      status: 200,
      json: { kind: 'artist', title: 'Don Toliver' },
    });

    await expect(
      addFavorite({ kind: 'artist', title: 'Don Toliver', subtitle: '' }),
    ).rejects.toMatchObject({ name: 'ContractError', at: 'Favorite.key' });
  });
});

describe('removeFavorite', () => {
  it('DELETEs with the entity in the body and resolves undefined on the 204', async () => {
    __http.reply('DELETE /v1/discovery/favorites', { status: 204 });

    await expect(
      removeFavorite({ kind: 'album', title: 'Heaven Or Hell', subtitle: 'Don Toliver' }),
    ).resolves.toBeUndefined();
    expect(__http.last().method).toBe('DELETE');
    expect(JSON.parse(__http.last().body)).toEqual({
      kind: 'album',
      title: 'Heaven Or Hell',
      subtitle: 'Don Toliver',
    });
  });
});

describe('listFavorites abort', () => {
  it('aborts its in-flight request when the caller signal fires', async () => {
    await expectAbortsInFlight('GET /v1/discovery/favorites', (signal) => listFavorites(signal));
  });
});
