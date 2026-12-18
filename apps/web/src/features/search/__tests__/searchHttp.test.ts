import { ContractError } from '@shared/failure';
import {
  artistContentFactory,
  contentFetchFactory,
  deezerEnrichmentFactory,
  discoverySearchResponseFactory,
  enrichmentFactory,
  favoriteDtoFactory,
  favoritesResponseFactory,
  listTracksResponseFactory,
  resultSectionFactory,
  searchHistoryItemFactory,
  searchHistoryResponseFactory,
  searchResultFactory,
  suggestionFactory,
  suggestResponseFactory,
  trackDtoFactory,
  unreleasedItemFactory,
  unreleasedResponseFactory,
  unreleasedSearchItemFactory,
  unreleasedSearchResponseFactory,
  unreleasedVersionFactory,
} from '@testing/factories';
import { acceptedReply, emptyReply, jsonReply } from '@testing/scriptedFetch';
import { API_BASE, httpSearchPorts } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const CLOCK_MS = 1000;
const STATUS_OK = 200;
const STATUS_CREATED = 201;
const BASE = API_BASE;
const SOURCE = { provider: 'deezer', externalId: 'a/1' };
const PAGE_SIZE = 20;
const OFFSET = 20;
const DURATION = 215.5;
const OWNED_COUNT = 3;
const MB_YEAR = 2019;
const FAVORITES_TOTAL = 4;

describe('the search port over HTTP', () => {
  it('asks without saving history and reads the page, the owned fields and the sections', async () => {
    const owned = searchResultFactory.build({
      extras: {
        owned_track_id: 'lib-1',
        owned_acquisition_status: 'ready',
        duration: DURATION,
        featured_artists: [{ name: 'Bo', role: 'featured' }],
        owned_count: OWNED_COUNT,
      },
    });
    const body = discoverySearchResponseFactory.build({
      results: [owned],
      top_result: owned,
      sections: [resultSectionFactory.build({ has_more: true, items: [owned] })],
      has_more: true,
      corrected_query: 'beatles',
      original_query: 'beatels',
    });
    const { script, search } = httpSearchPorts([jsonReply(STATUS_OK, body)]);

    const page = await search.search({
      q: 'first light',
      offset: OFFSET,
      limit: PAGE_SIZE,
      searchId: 's-1',
      kinds: ['album'],
    });

    expect(script.requests[0]?.url).toBe(
      `${BASE}/v1/discovery/search?q=first+light&kinds=album&limit=20&offset=20&save_history=false&search_id=s-1`,
    );
    expect(page.hasMore).toBe(true);
    expect(page.correctedQuery).toBe('beatles');
    expect(page.sections[0]).toMatchObject({ kind: 'track', hasMore: true });
    expect(page.results[0]).toMatchObject({
      kind: 'track',
      identityKey: 'id-1',
      ownedTrackId: 'lib-1',
      ownedStatus: 'ready',
      durationSeconds: DURATION,
      featuredArtists: [{ name: 'Bo', role: 'featured' }],
      ownedCount: OWNED_COUNT,
      sources: [{ provider: 'deezer', externalId: '100' }],
    });
  });

  it('reads a kind or status it does not know as a fallback, never as a known one', async () => {
    const newerServerResult = {
      ...searchResultFactory.build(),
      kind: 'podcast',
      extras: { owned_track_id: 'lib-1', owned_acquisition_status: 'paused' },
    };
    const { search } = httpSearchPorts([
      jsonReply(STATUS_OK, {
        ...discoverySearchResponseFactory.build(),
        results: [newerServerResult],
      }),
    ]);

    const page = await search.search({
      q: 'x',
      offset: 0,
      limit: PAGE_SIZE,
      searchId: null,
      kinds: [],
    });

    expect(page.results[0]).toMatchObject({ kind: 'other', ownedStatus: 'unknown' });
  });

  it('reads a playlist result as a playlist', async () => {
    const { search } = httpSearchPorts([
      jsonReply(
        STATUS_OK,
        discoverySearchResponseFactory.build({
          results: [searchResultFactory.build({ kind: 'playlist' })],
        }),
      ),
    ]);

    const page = await search.search({
      q: 'x',
      offset: 0,
      limit: PAGE_SIZE,
      searchId: null,
      kinds: [],
    });

    expect(page.results[0]?.kind).toBe('playlist');
  });

  it('drops an image address that is not http or https', async () => {
    const body = discoverySearchResponseFactory.build({
      results: [searchResultFactory.build({ image_url: 'javascript:alert(1)' })],
    });
    const { search } = httpSearchPorts([jsonReply(STATUS_OK, body)]);

    const page = await search.search({
      q: 'x',
      offset: 0,
      limit: PAGE_SIZE,
      searchId: null,
      kinds: [],
    });

    expect(page.results[0]?.imageUrl).toBeNull();
  });

  it('refuses a reply that is not a search page, naming the field', async () => {
    const { search } = httpSearchPorts([jsonReply(STATUS_OK, { query: 3 })]);

    const failure = await search
      .search({ q: 'x', offset: 0, limit: PAGE_SIZE, searchId: null, kinds: [] })
      .catch((error: unknown) => error);

    expect(failure).toBeInstanceOf(ContractError);
    expect(failure).toMatchObject({ at: 'search.query' });
  });

  it('records a search in the history with its query', async () => {
    const { script, search } = httpSearchPorts([emptyReply()]);

    await search.recordHistory('a b');

    expect(script.requests[0]).toMatchObject({
      method: 'POST',
      url: `${BASE}/v1/discovery/search-history`,
      body: { query: 'a b' },
    });
  });

  it('lists the last twenty searches', async () => {
    const { script, search } = httpSearchPorts([
      jsonReply(
        STATUS_OK,
        searchHistoryResponseFactory.build({
          items: [searchHistoryItemFactory.build({ query: 'a b', executed_at: 'now' })],
          total: 1,
        }),
      ),
    ]);

    const entries = await search.listHistory();

    expect(script.requests[0]?.url).toBe(`${BASE}/v1/discovery/search-history?limit=20`);
    expect(entries).toEqual([{ query: 'a b', executedAt: 'now' }]);
  });

  it('clears the history', async () => {
    const { script, search } = httpSearchPorts([emptyReply()]);

    await search.clearHistory();

    expect(script.requests[0]).toMatchObject({
      method: 'DELETE',
      url: `${BASE}/v1/discovery/search-history`,
    });
  });

  it('asks for eight suggestions for what is typed', async () => {
    const { script, search } = httpSearchPorts([
      jsonReply(
        STATUS_OK,
        suggestResponseFactory.build({ suggestions: [suggestionFactory.build({ text: 'Ada' })] }),
      ),
    ]);

    const suggestions = await search.suggest('ad a');

    expect(script.requests[0]?.url).toBe(`${BASE}/v1/discovery/suggest?q=ad+a&limit=8`);
    expect(suggestions).toEqual([{ text: 'Ada', kind: 'artist' }]);
  });

  it('searches the unreleased tracks of every artist by the query', async () => {
    const { script, search } = httpSearchPorts([
      jsonReply(
        STATUS_OK,
        unreleasedSearchResponseFactory.build({
          items: [unreleasedSearchItemFactory.build({ title: 'Lost Demo' })],
        }),
      ),
    ]);

    const found = await search.searchUnreleased('lost demo');

    expect(script.requests[0]?.url).toBe(`${BASE}/v1/discovery/unreleased/search?q=lost+demo`);
    expect(found.map((track) => [track.title, track.artistName])).toEqual([
      ['Lost Demo', 'Ada Artist'],
    ]);
  });

  it('reads an empty unreleased search as no tracks', async () => {
    const { search } = httpSearchPorts([
      jsonReply(STATUS_OK, unreleasedSearchResponseFactory.build()),
    ]);

    expect(await search.searchUnreleased('x')).toEqual([]);
  });
});

describe('what each call asks for', () => {
  it('asks the first page of every kind with no offset or kinds', async () => {
    const { script, search } = httpSearchPorts([
      jsonReply(STATUS_OK, discoverySearchResponseFactory.build()),
    ]);

    await search.search({
      q: 'dawn',
      offset: 0,
      limit: PAGE_SIZE,
      searchId: null,
      kinds: [],
    });

    expect(script.requests[0]?.url).toBe(
      `${BASE}/v1/discovery/search?q=dawn&limit=20&save_history=false`,
    );
  });

  it('joins several kinds with commas', async () => {
    const { script, search } = httpSearchPorts([
      jsonReply(STATUS_OK, discoverySearchResponseFactory.build()),
    ]);

    await search.search({
      q: 'dawn',
      offset: 0,
      limit: PAGE_SIZE,
      searchId: null,
      kinds: ['artist', 'track'],
    });

    expect(script.requests[0]?.url).toContain('kinds=artist%2Ctrack');
  });

  it('asks the related tracks of a track by its source', async () => {
    const { script, detail } = httpSearchPorts([jsonReply(STATUS_OK, contentFetchFactory.build())]);

    await detail.relatedTracks(SOURCE);

    expect(script.requests[0]?.url).toBe(`${BASE}/v1/discovery/tracks/deezer/a%2F1/related`);
  });

  it('asks the content of an artist with fifty albums and ten top tracks', async () => {
    const { script, detail } = httpSearchPorts([
      jsonReply(STATUS_OK, artistContentFactory.build()),
    ]);

    await detail.artistContent(SOURCE);

    expect(script.requests[0]?.url).toBe(
      `${BASE}/v1/discovery/artists/deezer/a%2F1/content?albums_limit=50&tracks_limit=10`,
    );
  });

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
      `GET ${BASE}/v1/discovery/favorites`,
      `PUT ${BASE}/v1/discovery/favorites`,
      `DELETE ${BASE}/v1/discovery/favorites`,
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

  it('saves a track with a POST to the tracks address', async () => {
    const { script, library } = httpSearchPorts([
      jsonReply(STATUS_CREATED, trackDtoFactory.build()),
    ]);

    await library.addTrack({
      title: 'T',
      artist: 'A',
      album: null,
      artworkUrl: null,
      durationSeconds: null,
      isrc: null,
      genre: null,
      year: null,
      trackNumber: null,
      mbid: null,
      explicit: null,
      featuredArtists: [],
      sources: [SOURCE],
    });

    expect(script.requests[0]).toMatchObject({ method: 'POST', url: `${BASE}/v1/tracks` });
  });
});

describe('the detail port over HTTP', () => {
  it('asks for the library tracks of an album by its identity key', async () => {
    const track = trackDtoFactory.build({ acquisition_status: 'failed' });
    const { script, detail } = httpSearchPorts([
      jsonReply(STATUS_OK, listTracksResponseFactory.build({ items: [track], total: 1 })),
    ]);

    const page = await detail.libraryTracks({
      by: 'album',
      identityKey: 'album-key',
    });

    expect(script.requests[0]?.url).toBe(`${BASE}/v1/tracks?limit=100&album_key=album-key`);
    expect(page.items[0]).toMatchObject({ id: 'track-1', status: 'failed' });
  });

  it('asks for the library tracks of an artist by its identity key', async () => {
    const { script, detail } = httpSearchPorts([
      jsonReply(STATUS_OK, listTracksResponseFactory.build()),
    ]);

    await detail.libraryTracks({ by: 'artist', identityKey: 'artist-key' });

    expect(script.requests[0]?.url).toContain('artist_key=artist-key');
  });

  it('encodes the ids in the path and maps a provider that is still working', async () => {
    const { script, detail } = httpSearchPorts([
      jsonReply(STATUS_OK, contentFetchFactory.build({ status: 'pending' })),
    ]);

    const list = await detail.albumTracks(SOURCE, {
      title: 'Dawn',
      artist: null,
    });

    expect(script.requests[0]?.url).toBe(
      `${BASE}/v1/discovery/albums/deezer/a%2F1/tracks?title=Dawn`,
    );
    expect(list.outcome).toBe('pending');
  });

  it('maps any other provider status, even a new one, to failed', async () => {
    const { detail } = httpSearchPorts([
      jsonReply(STATUS_OK, { ...contentFetchFactory.build(), status: 'brand_new' }),
    ]);

    const list = await detail.relatedTracks(SOURCE);

    expect(list.outcome).toBe('failed');
  });

  it('asks the artist unreleased list for a filter only when there is one, and reads versions', async () => {
    const item = unreleasedItemFactory.build({
      quality: 'high',
      versions: [
        unreleasedVersionFactory.build({ title: 'Demo', label: 'Early demo', quality: 'low' }),
        unreleasedVersionFactory.build({ title: 'Final' }),
      ],
    });
    const { script, detail } = httpSearchPorts([
      jsonReply(STATUS_OK, unreleasedResponseFactory.build({ items: [item] })),
      jsonReply(STATUS_OK, unreleasedResponseFactory.build({ pending: true })),
    ]);

    const filtered = await detail.artistUnreleased(SOURCE, 'Ada', 'lost');
    await detail.artistUnreleased(SOURCE, 'Ada', '');

    expect(script.requests[0]?.url).toBe(
      `${BASE}/v1/discovery/artists/deezer/a%2F1/unreleased?name=Ada&q=lost`,
    );
    expect(script.requests[1]?.url).toBe(
      `${BASE}/v1/discovery/artists/deezer/a%2F1/unreleased?name=Ada`,
    );
    expect(filtered.items[0]).toMatchObject({
      quality: 'high',
      versions: [
        { title: 'Demo', label: 'Early demo', quality: 'low' },
        { title: 'Final', label: null, quality: null },
      ],
    });
  });

  it('reads the year and the featured artists only when the enrichment has content', async () => {
    const { script, detail } = httpSearchPorts([
      jsonReply(STATUS_OK, enrichmentFactory.build({ year: MB_YEAR })),
      jsonReply(STATUS_OK, enrichmentFactory.build({ has_content: false, year: MB_YEAR })),
      jsonReply(
        STATUS_OK,
        deezerEnrichmentFactory.build({ featured_artists: [{ name: 'Bo', role: 'featured' }] }),
      ),
    ]);
    const lookup = { kind: 'track', title: 'Dawn', subtitle: 'Ada', mbid: 'mb-1' } as const;

    expect((await detail.releaseFacts(lookup)).year).toBe(MB_YEAR);
    expect((await detail.releaseFacts(lookup)).year).toBeNull();
    expect((await detail.credits(lookup)).featuredArtists).toEqual([
      { name: 'Bo', role: 'featured' },
    ]);
    expect(script.requests[0]?.url).toBe(
      `${BASE}/v1/discovery/enrichment?kind=track&title=Dawn&subtitle=Ada&mbid=mb-1`,
    );
    expect(script.requests[2]?.url).toBe(
      `${BASE}/v1/discovery/enrichment/deezer?kind=track&title=Dawn&subtitle=Ada`,
    );
  });

  it('sends a wrong-album report as an event with an id and a time', async () => {
    const { script, detail } = httpSearchPorts([emptyReply()], () => CLOCK_MS);

    await detail.reportWrongAlbum({
      eventId: 'event-1',
      searchId: 's-1',
      kind: 'track',
      provider: 'deezer',
      externalId: '100',
      resultSignature: 'sig-1',
    });

    expect(script.requests[0]).toMatchObject({
      method: 'POST',
      url: `${BASE}/v1/discovery/events`,
    });
    expect(script.requests[0]?.body).toEqual({
      type: 'wrong_album',
      event_id: 'event-1',
      client_occurred_at: '1970-01-01T00:00:01.000Z',
      search_id: 's-1',
      payload: {
        kind: 'track',
        provider: 'deezer',
        external_id: '100',
        result_signature: 'sig-1',
      },
    });
  });

  it('leaves search_id out of a wrong-album report from a page that did not come from a search', async () => {
    const { script, detail } = httpSearchPorts([emptyReply()], () => CLOCK_MS);

    await detail.reportWrongAlbum({
      eventId: 'event-2',
      searchId: null,
      kind: 'track',
      provider: null,
      externalId: null,
      resultSignature: null,
    });

    expect(script.requests[0]?.body).toEqual({
      type: 'wrong_album',
      event_id: 'event-2',
      client_occurred_at: '1970-01-01T00:00:01.000Z',
      payload: { kind: 'track', provider: null, external_id: null },
    });
  });
});

describe('the favourites and library ports over HTTP', () => {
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

  it('saves a track with its sources and reads back the new id and status', async () => {
    const { script, library } = httpSearchPorts([
      jsonReply(
        STATUS_CREATED,
        trackDtoFactory.build({ id: 'new-1', acquisition_status: 'pending' }),
      ),
    ]);

    const saved = await library.addTrack({
      title: 'First Light',
      artist: 'Ada',
      album: null,
      artworkUrl: null,
      durationSeconds: null,
      isrc: null,
      genre: null,
      year: null,
      trackNumber: null,
      mbid: null,
      explicit: null,
      featuredArtists: ['Bo'],
      sources: [SOURCE],
    });

    expect(saved).toEqual({ id: 'new-1', status: 'pending' });
    expect(script.requests[0]?.body).toMatchObject({
      title: 'First Light',
      featured_artists: [{ name: 'Bo' }],
      sources: [{ provider: 'deezer', external_id: 'a/1' }],
    });
  });

  it('retries a failed download by track id', async () => {
    const { script, library } = httpSearchPorts([acceptedReply()]);

    await library.retryDownload('t/1');

    expect(script.requests[0]).toMatchObject({ method: 'POST' });
    expect(script.requests[0]?.url).toBe(`${BASE}/v1/tracks/t%2F1/retry`);
  });
});
