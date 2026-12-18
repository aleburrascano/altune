import { ContractError } from '@shared/failure';
import {
  contentFetchFactory,
  discoverySearchResponseFactory,
  favoriteDtoFactory,
  favoritesResponseFactory,
  providerStatusFactory,
  relatedGroupFactory,
  searchHistoryItemFactory,
  searchHistoryResponseFactory,
  searchResultFactory,
  suggestionFactory,
  suggestResponseFactory,
} from '@testing/factories';
import type { ScriptedReply } from '@testing/scriptedFetch';
import { jsonReply } from '@testing/scriptedFetch';
import { httpSearchPorts } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const STATUS_OK = 200;
const SOURCE = { provider: 'deezer', externalId: '1' };
const HINT = { title: 'Dawn', artist: 'Ada' };
const FANS = 5300;
const TOTAL = 57;
const GROUPS = 2;
const DISC = 2;
const HISTORY_COUNT = 2;
const FAVORITES = 4;
const REQUEST = { q: 'dawn', offset: 0, limit: 20, searchId: null, kinds: [] } as const;

function wired(replies: readonly ScriptedReply[]) {
  return httpSearchPorts(replies);
}

describe('a list the server fetched from one source', () => {
  it('keeps why it served nothing, that it is incomplete and which source answered', async () => {
    const { detail } = wired([
      jsonReply(
        STATUS_OK,
        contentFetchFactory.build({
          status: 'timeout',
          code: 'discovery.provider_timeout',
          partial: true,
          provider_name: 'deezer',
        }),
      ),
      jsonReply(
        STATUS_OK,
        contentFetchFactory.build({ status: 'error', code: 'search.provider_rate_limited' }),
      ),
      jsonReply(STATUS_OK, contentFetchFactory.build({ code: 'search.content_unserved' })),
      jsonReply(STATUS_OK, { ...contentFetchFactory.build(), code: 'discovery.something_new' }),
    ]);

    expect(await detail.albumTracks(SOURCE, HINT)).toMatchObject({
      failure: 'timeout',
      partial: true,
      provider: 'deezer',
    });
    expect((await detail.albumTracks(SOURCE, HINT)).failure).toBe('rate_limited');
    expect((await detail.albumTracks(SOURCE, HINT)).failure).toBe('unserved');
    expect((await detail.albumTracks(SOURCE, HINT)).failure).toBe('unknown');
  });

  it('names no source when the server could not tell which one answered', async () => {
    const { detail } = wired([
      jsonReply(STATUS_OK, contentFetchFactory.build({ provider_name: 'unknown' })),
    ]);

    expect((await detail.albumTracks(SOURCE, HINT)).provider).toBeNull();
  });

  it('has no failure when the server sent no code', async () => {
    const { detail } = wired([jsonReply(STATUS_OK, contentFetchFactory.build())]);

    expect(await detail.relatedTracks(SOURCE)).toMatchObject({
      failure: null,
      partial: false,
    });
  });
});

describe('a search page with the details the server sends', () => {
  it('reads the total, each source status and the related groups with their heading fields', async () => {
    const owned = searchResultFactory.build({ title: 'Dawn Song' });
    const page = discoverySearchResponseFactory.build({
      total: TOTAL,
      providers: [
        providerStatusFactory.build({ provider: 'deezer', status: 'ok' }),
        providerStatusFactory.build({ provider: 'itunes', status: 'circuit_open' }),
      ],
      related: [
        relatedGroupFactory.build({
          relationship: 'library_matches',
          related_to: 'dawn',
          items: [owned],
        }),
        relatedGroupFactory.build({ relationship: 'artist_albums', related_to: 'Ada' }),
      ],
    });
    const newer = {
      ...page,
      providers: [
        ...page.providers,
        { ...providerStatusFactory.build({ provider: 'spotify' }), status: 'brand_new' },
      ],
    };
    const { search } = wired([jsonReply(STATUS_OK, newer)]);

    const read = await search.search(REQUEST);

    expect(read.total).toBe(TOTAL);
    expect(read.providers.map((outcome) => outcome.status)).toEqual([
      'ok',
      'circuit_open',
      'unknown',
    ]);
    expect(read.related).toHaveLength(GROUPS);
    expect(read.related[0]).toMatchObject({ relationship: 'library_matches', relatedTo: 'dawn' });
    expect(read.related[0]?.items[0]?.title).toBe('Dawn Song');
    expect(read.related[1]?.relationship).toBe('artist_albums');
  });

  it('reads the marks, the details, the sources links and the featured roles of a result', async () => {
    const result = searchResultFactory.build({
      kind: 'album',
      sources: [
        { provider: 'deezer', external_id: '100', url: 'https://deezer.example/100' },
        { provider: 'itunes', external_id: '9', url: 'javascript:alert(1)' },
      ],
      extras: {
        has_lyrics: true,
        source: 'library',
        disambiguation: 'the other one',
        collapsed_artists: [
          { title: 'Ada', subtitle: '', sources: [], extras: {} },
          { title: 'Ada B', subtitle: '', sources: [], extras: {} },
        ],
        composer: 'Cy Composer',
        copyright: '(c) Example',
        disc_number: DISC,
        record_label: 'Example Records',
        release_date: '2019-05-03',
        secondary_types: 'live, remix',
        mb_tags: 'rock, indie',
        area: 'Liverpool',
        artist_type: 'Group',
        bio: 'A band.',
        nb_fan: FANS,
        featured_artists: [{ name: 'Bo', role: 'featured' }],
      },
    });
    const withNewRole = {
      ...result,
      extras: {
        ...result.extras,
        featured_artists: [
          { name: 'Bo', role: 'featured' },
          { name: 'Cy', role: 'remixer' },
        ],
      },
    };
    const { search } = wired([
      jsonReply(STATUS_OK, {
        ...discoverySearchResponseFactory.build(),
        results: [withNewRole],
      }),
    ]);

    const hit = (await search.search(REQUEST)).results[0];

    expect(hit).toMatchObject({
      hasLyrics: true,
      inLibrary: true,
      collapsedArtists: 2,
      links: [{ provider: 'deezer', url: 'https://deezer.example/100' }],
      featuredArtists: [
        { name: 'Bo', role: 'featured' },
        { name: 'Cy', role: 'unknown' },
      ],
      details: {
        disambiguation: 'the other one',
        composer: 'Cy Composer',
        copyright: '(c) Example',
        discNumber: DISC,
        recordLabel: 'Example Records',
        releaseDate: '2019-05-03',
        secondaryTypes: 'live, remix',
        tags: 'rock, indie',
        area: 'Liverpool',
        artistType: 'Group',
        bio: 'A band.',
        fanCount: FANS,
      },
    });
  });

  it('marks nothing on a result that carries none of it', async () => {
    const { search } = wired([
      jsonReply(
        STATUS_OK,
        discoverySearchResponseFactory.build({ results: [searchResultFactory.build()] }),
      ),
    ]);

    const hit = (await search.search(REQUEST)).results[0];

    expect(hit).toMatchObject({ hasLyrics: false, inLibrary: false, collapsedArtists: 0 });
    expect(hit?.details.disambiguation).toBeNull();
  });
});

describe('each value the client knows', () => {
  function pageWith(fields: Record<string, unknown>) {
    return { ...discoverySearchResponseFactory.build(), ...fields };
  }

  it.each(['track', 'album', 'artist', 'playlist'] as const)(
    'reads the result kind %s as itself',
    async (kind) => {
      const { search } = wired([
        jsonReply(STATUS_OK, pageWith({ results: [searchResultFactory.build({ kind })] })),
      ]);

      expect((await search.search(REQUEST)).results[0]?.kind).toBe(kind);
    },
  );

  it.each(['pending', 'ready', 'failed'] as const)(
    'reads the owned status %s as itself',
    async (status) => {
      const result = searchResultFactory.build({
        extras: { owned_track_id: 'lib-1', owned_acquisition_status: status },
      });
      const { search } = wired([jsonReply(STATUS_OK, pageWith({ results: [result] }))]);

      expect((await search.search(REQUEST)).results[0]?.ownedStatus).toBe(status);
    },
  );

  it.each(['album', 'single', 'ep', 'compilation'] as const)(
    'reads the record type %s as itself, and an empty one as unknown',
    async (recordType) => {
      const { search } = wired([
        jsonReply(
          STATUS_OK,
          pageWith({
            results: [
              searchResultFactory.build({ extras: { record_type: recordType } }),
              searchResultFactory.build({ extras: { record_type: '' } }),
            ],
          }),
        ),
      ]);

      const { results } = await search.search(REQUEST);

      expect(results.map((hit) => hit.recordType)).toEqual([recordType, 'unknown']);
    },
  );

  it.each(['ok', 'timeout', 'error', 'rate_limited', 'circuit_open', 'pending'] as const)(
    'reads the source status %s as itself',
    async (status) => {
      const { search } = wired([
        jsonReply(
          STATUS_OK,
          pageWith({ providers: [providerStatusFactory.build({ provider: 'deezer', status })] }),
        ),
      ]);

      expect((await search.search(REQUEST)).providers).toEqual([{ provider: 'deezer', status }]);
    },
  );

  it.each(['library_matches', 'album_tracks', 'artist_albums'] as const)(
    'reads the related group %s as itself, and a new one as other',
    async (relationship) => {
      const { search } = wired([
        jsonReply(
          STATUS_OK,
          pageWith({
            related: [
              relatedGroupFactory.build({ relationship }),
              { ...relatedGroupFactory.build(), relationship: 'brand_new' },
            ],
          }),
        ),
      ]);

      const { related } = await search.search(REQUEST);

      expect(related.map((group) => group.relationship)).toEqual([relationship, 'other']);
    },
  );

  it.each([
    ['discovery.provider_circuit_open', 'circuit_open'],
    ['discovery.provider_error', 'error'],
  ] as const)('reads the list code %s as %s', async (code, failure) => {
    const { detail } = wired([jsonReply(STATUS_OK, contentFetchFactory.build({ code }))]);

    expect((await detail.relatedTracks(SOURCE)).failure).toBe(failure);
  });

  it('reads an empty list code as no failure', async () => {
    const { detail } = wired([jsonReply(STATUS_OK, { ...contentFetchFactory.build(), code: '' })]);

    expect((await detail.relatedTracks(SOURCE)).failure).toBeNull();
  });

  it('reads a page with no top result as one with none', async () => {
    const { search } = wired([jsonReply(STATUS_OK, pageWith({ top_result: null }))]);

    expect((await search.search(REQUEST)).topResult).toBeNull();
  });

  it.each([
    'offset',
    'has_more',
    'total',
    'partial',
    'search_id',
    'results',
    'sections',
    'providers',
  ])('refuses a page without the required %s, naming it', async (field) => {
    const { search } = wired([jsonReply(STATUS_OK, pageWith({ [field]: undefined }))]);

    const failure = await search.search(REQUEST).catch((error: unknown) => error);

    expect(failure).toBeInstanceOf(ContractError);
    expect(failure).toMatchObject({ at: `search.${field}` });
  });

  it('reads the top result the server picked', async () => {
    const top = searchResultFactory.build({ title: 'Top Pick' });
    const { search } = wired([jsonReply(STATUS_OK, pageWith({ top_result: top }))]);

    expect((await search.search(REQUEST)).topResult?.title).toBe('Top Pick');
  });

  it('reads a result with no favourite key and null extras as one that cannot be favourited and has no marks', async () => {
    const result = { ...searchResultFactory.build(), favorite_key: undefined, extras: null };
    const { search } = wired([jsonReply(STATUS_OK, pageWith({ results: [result] }))]);

    expect((await search.search(REQUEST)).results[0]).toMatchObject({
      favoriteKey: '',
      year: null,
      ownedStatus: null,
    });
  });

  it('reads a partial page as partial', async () => {
    const { search } = wired([jsonReply(STATUS_OK, pageWith({ partial: true }))]);

    expect((await search.search(REQUEST)).partial).toBe(true);
  });

  it('reads a hit list with no partial mark as whole', async () => {
    const { detail } = wired([
      jsonReply(STATUS_OK, { ...contentFetchFactory.build(), partial: undefined }),
    ]);

    expect((await detail.relatedTracks(SOURCE)).partial).toBe(false);
  });

  it('reads a favourite kind it knows as itself and a new one as other, with no source when it has no id', async () => {
    const { favorites } = wired([
      jsonReply(STATUS_OK, {
        ...favoritesResponseFactory.build(),
        items: [
          favoriteDtoFactory.build({ key: 'a', kind: 'artist', provider: 'deezer' }),
          favoriteDtoFactory.build({ key: 'b', kind: 'album', external_id: '9' }),
          favoriteDtoFactory.build({
            key: 'c',
            kind: 'track',
            provider: 'deezer',
            external_id: '',
          }),
          { ...favoriteDtoFactory.build({ key: 'd' }), kind: 'podcast' },
        ],
        total: FAVORITES,
      }),
    ]);

    const list = await favorites.list();

    expect(list.items.map((entry) => [entry.kind, entry.source])).toEqual([
      ['artist', null],
      ['album', null],
      ['track', null],
      ['other', null],
    ]);
  });
});

describe('the suggestions for what is typed', () => {
  it('reads each suggestion in the server order with its kind', async () => {
    const { search } = wired([
      jsonReply(
        STATUS_OK,
        suggestResponseFactory.build({
          suggestions: [
            suggestionFactory.build({ text: 'Ada Artist', kind: 'artist' }),
            suggestionFactory.build({ text: 'First Light', kind: 'track' }),
            suggestionFactory.build({ text: 'Dawn', kind: 'album' }),
            suggestionFactory.build({ text: 'ada live', kind: 'query' }),
          ],
        }),
      ),
    ]);

    expect(await search.suggest('ada')).toEqual([
      { text: 'Ada Artist', kind: 'artist' },
      { text: 'First Light', kind: 'track' },
      { text: 'Dawn', kind: 'album' },
      { text: 'ada live', kind: 'query' },
    ]);
  });

  it('reads a kind it does not know as other', async () => {
    const { search } = wired([
      jsonReply(STATUS_OK, {
        ...suggestResponseFactory.build(),
        suggestions: [{ ...suggestionFactory.build({ text: 'Mix' }), kind: 'playlist' }],
      }),
    ]);

    expect(await search.suggest('mi')).toEqual([{ text: 'Mix', kind: 'other' }]);
  });
});

describe('the recent searches', () => {
  it('reads each query with when it ran, in the server order', async () => {
    const { search } = wired([
      jsonReply(
        STATUS_OK,
        searchHistoryResponseFactory.build({
          items: [
            searchHistoryItemFactory.build({ query: 'a b', executed_at: 'later' }),
            searchHistoryItemFactory.build({ query: 'c', executed_at: 'earlier' }),
          ],
          total: HISTORY_COUNT,
        }),
      ),
    ]);

    expect(await search.listHistory()).toEqual([
      { query: 'a b', executedAt: 'later' },
      { query: 'c', executedAt: 'earlier' },
    ]);
  });
});
