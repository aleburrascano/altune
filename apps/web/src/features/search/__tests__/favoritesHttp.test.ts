import { favoriteDtoFactory, favoritesResponseFactory } from '@testing/factories';
import { emptyReply, jsonReply } from '@testing/scriptedFetch';
import { API_BASE, httpSearchPorts } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const STATUS_OK = 200;
const FAVORITES_TOTAL = 4;

describe('the favourites over HTTP', () => {
  it('lists, adds and removes favourites at their own address', async () => {
    const { script, favorites } = httpSearchPorts([
      jsonReply(STATUS_OK, favoritesResponseFactory.build()),
      emptyReply(),
      emptyReply(),
    ]);
    const ref = {
      kind: 'track',
      title: 'T',
      subtitle: null,
      imageUrl: null,
      source: null,
    } as const;

    await favorites.list();
    await favorites.add(ref);
    await favorites.remove(ref);

    expect(script.requests.map((request) => `${request.method ?? 'GET'} ${request.url}`)).toEqual([
      `GET ${API_BASE}/v1/discovery/favorites`,
      `PUT ${API_BASE}/v1/discovery/favorites`,
      `DELETE ${API_BASE}/v1/discovery/favorites`,
    ]);
  });

  it('sends the artwork of a favourite, and no source without an id', async () => {
    const { script, favorites } = httpSearchPorts([emptyReply()]);

    await favorites.add({
      kind: 'album',
      title: 'Dawn',
      subtitle: 'Ada',
      imageUrl: 'https://img.example/d.jpg',
      source: { provider: 'deezer', externalId: '' },
    });

    expect(script.requests[0]?.body).toEqual({
      kind: 'album',
      title: 'Dawn',
      subtitle: 'Ada',
      image_url: 'https://img.example/d.jpg',
    });
  });

  it.each([
    'deezer',
    'musicbrainz',
    'soundcloud',
    'itunes',
    'theaudiodb',
    'discogs',
    'youtube',
    'applemusic',
    'spotify',
    'wikidata',
    'coverartarchive',
    'fanart',
    'genius',
    'ytmusic',
  ])('sends the source of a favourite from %s', async (provider) => {
    const { script, favorites } = httpSearchPorts([emptyReply()]);

    await favorites.add({
      kind: 'album',
      title: 'Dawn',
      subtitle: null,
      imageUrl: null,
      source: { provider, externalId: '5' },
    });

    expect(script.requests[0]?.body).toMatchObject({ provider, external_id: '5' });
  });

  it('lists favourites, and skips one with an empty key', async () => {
    const { favorites } = httpSearchPorts([
      jsonReply(
        STATUS_OK,
        favoritesResponseFactory.build({
          items: [
            favoriteDtoFactory.build({ key: 'k1', kind: 'album', title: 'Dawn' }),
            favoriteDtoFactory.build({
              key: 'k2',
              kind: 'playlist',
              title: 'Mix',
              provider: 'deezer',
              external_id: '9',
            }),
            favoriteDtoFactory.build({
              key: 'k3',
              kind: 'track',
              title: 'Odd',
              provider: 'unknown',
              external_id: '1',
            }),
            favoriteDtoFactory.build({ key: '', kind: 'track', title: 'Lost' }),
          ],
          total: FAVORITES_TOTAL,
        }),
      ),
    ]);

    const list = await favorites.list();

    expect(list.total).toBe(FAVORITES_TOTAL);
    expect(list.items).toEqual([
      {
        key: 'k1',
        kind: 'album',
        title: 'Dawn',
        subtitle: 'Ada Artist',
        imageUrl: null,
        source: null,
      },
      {
        key: 'k2',
        kind: 'playlist',
        title: 'Mix',
        subtitle: 'Ada Artist',
        imageUrl: null,
        source: { provider: 'deezer', externalId: '9' },
      },
      {
        key: 'k3',
        kind: 'track',
        title: 'Odd',
        subtitle: 'Ada Artist',
        imageUrl: null,
        source: null,
      },
    ]);
  });

  it('adds and removes a favourite with the same body', async () => {
    const { script, favorites } = httpSearchPorts([emptyReply(), emptyReply()]);
    const ref = {
      kind: 'track',
      title: 'First Light',
      subtitle: 'Ada',
      imageUrl: null,
      source: null,
    } as const;

    await favorites.add(ref);
    await favorites.remove(ref);

    expect(script.requests.map((request) => request.method)).toEqual(['PUT', 'DELETE']);
    expect(script.requests[0]?.body).toEqual({
      kind: 'track',
      title: 'First Light',
      subtitle: 'Ada',
    });
  });

  it('sends the source of a favourite, and never the provider "unknown"', async () => {
    const { script, favorites } = httpSearchPorts([emptyReply(), emptyReply(), emptyReply()]);
    const base = { kind: 'album', title: 'Dawn', subtitle: null, imageUrl: null } as const;

    await favorites.add({ ...base, source: { provider: 'deezer', externalId: '55' } });
    await favorites.add({ ...base, source: { provider: 'unknown', externalId: '55' } });
    await favorites.add({ ...base, source: { provider: 'nowhere', externalId: '55' } });

    expect(script.requests[0]?.body).toEqual({
      kind: 'album',
      title: 'Dawn',
      subtitle: '',
      provider: 'deezer',
      external_id: '55',
    });
    expect(script.requests[1]?.body).toEqual({ kind: 'album', title: 'Dawn', subtitle: '' });
    expect(script.requests[2]?.body).toEqual({ kind: 'album', title: 'Dawn', subtitle: '' });
  });
});
