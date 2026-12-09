import fc from 'fast-check';
import { partialOf } from '@testing/typedDoubles';
import { QueryClient } from '@tanstack/react-query';
import { asPlaylistId } from '@shared/catalog';
import { expectType, type IsAssignable, type Not } from '@testing/typeAssertions';

import {
  detailKeys,
  discoveryKeys,
  libraryKeys,
  playlistKeys,
  isSearchKeyFor,
} from '@shared/query';

const CAPPED_LIMIT = 100;
const LONG_ARGUMENT_LENGTH = 2000;
const LONG_A = 'a'.repeat(LONG_ARGUMENT_LENGTH);
const LONG_B = 'b'.repeat(LONG_ARGUMENT_LENGTH);

function makeClient(): QueryClient {
  return new QueryClient({ defaultOptions: { queries: { retry: false } } });
}

describe('detailKeys — literal shape', () => {
  it('albumTracksPrefix is the fixed one-segment prefix', () => {
    expect(detailKeys.albumTracksPrefix).toEqual(['album-tracks']);
  });

  it('albumTracks appends provider, externalId, mbExternalId, then the known ids (empty when absent)', () => {
    expect(detailKeys.albumTracks('spotify', 'x1', 'mb1', 'deezer:d1,spotify:x1')).toEqual([
      'album-tracks',
      'spotify',
      'x1',
      'mb1',
      'deezer:d1,spotify:x1',
    ]);
    expect(detailKeys.albumTracks('spotify', 'x1', undefined)).toEqual([
      'album-tracks',
      'spotify',
      'x1',
      '',
      '',
    ]);
  });

  it.each([
    ['musicbrainz', 'enrichment'],
    ['deezer', 'deezer-enrichment'],
  ] as const)('enrichment for %s is root, kind, then cache key', (provider, root) => {
    expect(detailKeys.enrichment(provider, 'album', 't|a')).toEqual([root, 'album', 't|a']);
  });

  it('resolveEntity, albumDiscoveryTracks, artistContent, relatedTracks and unreleasedTracks keep their literal shapes', () => {
    expect(detailKeys.resolveEntity('album', 'q', 1)).toEqual(['resolve-entity', 'album', 'q', 1]);
    expect(detailKeys.albumDiscoveryTracks('deezer', '9')).toEqual([
      'album-discovery-tracks',
      'deezer',
      '9',
    ]);
    expect(detailKeys.artistContent('deezer', '9', 'ids')).toEqual([
      'artist-content',
      'deezer',
      '9',
      'ids',
    ]);
    expect(detailKeys.relatedTracks('42')).toEqual(['related-tracks', '42']);
    expect(detailKeys.unreleasedTracks('deezer:1,spotify:2')).toEqual([
      'unreleased-tracks',
      'deezer:1,spotify:2',
    ]);
    expect(detailKeys.unreleasedTracks('deezer:1', 'ken')).toEqual([
      'unreleased-tracks',
      'deezer:1',
      'ken',
    ]);
  });
});

describe('libraryKeys — literal shape', () => {
  it('summary is the fixed two-segment key', () => {
    expect(libraryKeys.summary).toEqual(['library', 'summary']);
  });

  it('tracksPrefix is the fixed two-segment prefix', () => {
    expect(libraryKeys.tracksPrefix).toEqual(['library', 'tracks']);
  });

  it('tracks(query, sort) appends query then sort, in that order', () => {
    expect(libraryKeys.tracks('rock', 'title')).toEqual(['library', 'tracks', 'rock', 'title']);
  });

  it('lookupPrefix is the fixed two-segment prefix', () => {
    expect(libraryKeys.lookupPrefix).toEqual(['library', 'lookup']);
  });

  it('lookup(query) appends the query as the third segment', () => {
    expect(libraryKeys.lookup('needle')).toEqual(['library', 'lookup', 'needle']);
  });

  it('albumsPrefix is the fixed two-segment prefix', () => {
    expect(libraryKeys.albumsPrefix).toEqual(['library', 'albums']);
  });

  it('albums(query, sort) appends query then sort, in that order, and nothing after', () => {
    expect(libraryKeys.albums('beatles', 'recent')).toStrictEqual([
      'library',
      'albums',
      'beatles',
      'recent',
    ]);
  });

  it('albums(query, sort, limit) appends the limit, so a capped read never reuses the uncapped entry', () => {
    expect(libraryKeys.albums('beatles', 'recent', CAPPED_LIMIT)).toEqual([
      'library',
      'albums',
      'beatles',
      'recent',
      CAPPED_LIMIT,
    ]);
    expect(libraryKeys.albums('beatles', 'recent', CAPPED_LIMIT)).not.toEqual(
      libraryKeys.albums('beatles', 'recent'),
    );
  });

  it('artistsPrefix is the fixed two-segment prefix', () => {
    expect(libraryKeys.artistsPrefix).toEqual(['library', 'artists']);
  });

  it('artists(query, sort) appends query then sort, in that order', () => {
    expect(libraryKeys.artists('beatles', 'recent')).toEqual([
      'library',
      'artists',
      'beatles',
      'recent',
    ]);
  });

  it('featuringPrefix is the fixed two-segment prefix', () => {
    expect(libraryKeys.featuringPrefix).toEqual(['library', 'featuring']);
  });

  it('featuring(identity) appends the identity as the third segment', () => {
    expect(libraryKeys.featuring('artist-42')).toEqual(['library', 'featuring', 'artist-42']);
  });
});

describe('discoveryKeys — literal shape', () => {
  it('history is the fixed two-segment key', () => {
    expect(discoveryKeys.history).toEqual(['discovery', 'history']);
  });

  it('searchPrefix is the fixed two-segment prefix', () => {
    expect(discoveryKeys.searchPrefix).toEqual(['discovery', 'search']);
  });

  it('search(query) appends the query as the third segment', () => {
    expect(discoveryKeys.search('daft punk')).toEqual(['discovery', 'search', 'daft punk']);
  });

  it('suggest(query) appends the query under its own "suggest" segment, distinct from search', () => {
    expect(discoveryKeys.suggest('daft punk')).toEqual(['discovery', 'suggest', 'daft punk']);
  });

  it('lyrics(title, artist) appends title then artist, in that order, as two distinct segments', () => {
    expect(discoveryKeys.lyrics('Get Lucky', 'Daft Punk')).toEqual([
      'discovery',
      'lyrics',
      'Get Lucky',
      'Daft Punk',
    ]);
  });
});

describe('playlistKeys — literal shape', () => {
  it('list is the singleton "playlists" key', () => {
    expect(playlistKeys.list).toEqual(['playlists']);
  });

  it("paged is the grid's own key under list", () => {
    expect(playlistKeys.paged).toEqual(['playlists', 'paged']);
    expect(playlistKeys.pagedBy('az')).toEqual(['playlists', 'paged', 'az']);
  });

  it('details is the singleton "playlist" prefix, spelled differently from list', () => {
    expect(playlistKeys.details).toEqual(['playlist']);
  });

  it('detail(playlistId) appends the id under the "playlist" segment', () => {
    expect(playlistKeys.detail(asPlaylistId('pl-1'))).toEqual(['playlist', 'pl-1']);
  });

  it('refuses a bare string where a PlaylistId belongs', () => {
    expectType<Not<IsAssignable<string, Parameters<typeof playlistKeys.detail>[0]>>>();
  });
});

describe('query-key factories — arguments a real screen can produce, for the five never-exercised factories', () => {
  it.each<[string, string]>([
    ['', ''],
    [' ', ' '],
    ['日本語', 'アーティスト'],
    [LONG_A, LONG_B],
  ])('albums(%j, %j) keeps both arguments verbatim, in position', (query, sort) => {
    expect(libraryKeys.albums(query, sort)).toEqual(['library', 'albums', query, sort]);
  });

  it.each<[string, string]>([
    ['', ''],
    [' ', ' '],
    ['日本語', 'アーティスト'],
    [LONG_A, LONG_B],
  ])('artists(%j, %j) keeps both arguments verbatim, in position', (query, sort) => {
    expect(libraryKeys.artists(query, sort)).toEqual(['library', 'artists', query, sort]);
  });

  it.each<[string]>([[''], [' '], ['日本語検索'], [LONG_A]])(
    'search(%j) keeps the argument verbatim',
    (query) => {
      expect(discoveryKeys.search(query)).toEqual(['discovery', 'search', query]);
    },
  );

  it.each<[string]>([[''], [' '], ['日本語検索'], [LONG_A]])(
    'suggest(%j) keeps the argument verbatim',
    (query) => {
      expect(discoveryKeys.suggest(query)).toEqual(['discovery', 'suggest', query]);
    },
  );

  it.each<[string, string]>([
    ['', ''],
    [' ', ' '],
    ['歌詞', 'アーティスト'],
    [LONG_A, LONG_B],
  ])(
    'lyrics(%j, %j) keeps both arguments as two distinct segments, never joined',
    (title, artist) => {
      expect(discoveryKeys.lyrics(title, artist)).toEqual(['discovery', 'lyrics', title, artist]);
    },
  );
});

describe('law: every <x>Prefix is a strict prefix of its <x>(...) factory output', () => {
  const singleArgPairs = [
    { name: 'lookup', prefix: libraryKeys.lookupPrefix, factory: libraryKeys.lookup },
    { name: 'featuring', prefix: libraryKeys.featuringPrefix, factory: libraryKeys.featuring },
    { name: 'search', prefix: discoveryKeys.searchPrefix, factory: discoveryKeys.search },
  ];

  const twoArgPairs = [
    { name: 'tracks', prefix: libraryKeys.tracksPrefix, factory: libraryKeys.tracks },
    { name: 'albums', prefix: libraryKeys.albumsPrefix, factory: libraryKeys.albums },
    { name: 'artists', prefix: libraryKeys.artistsPrefix, factory: libraryKeys.artists },
  ];

  it.each(singleArgPairs)(
    '$name: the prefix leads the factory output for any string argument',
    ({ prefix, factory }) => {
      fc.assert(
        fc.property(fc.string(), (arg) => {
          const output: readonly unknown[] = factory(arg);
          expect(output.slice(0, prefix.length)).toEqual(prefix);
          expect(output.length).toBeGreaterThan(prefix.length);
        }),
      );
    },
  );

  it.each(twoArgPairs)(
    '$name: the prefix leads the factory output for any pair of string arguments',
    ({ prefix, factory }) => {
      fc.assert(
        fc.property(fc.string(), fc.string(), (a, b) => {
          const output: readonly unknown[] = factory(a, b);
          expect(output.slice(0, prefix.length)).toEqual(prefix);
          expect(output.length).toBeGreaterThan(prefix.length);
        }),
      );
    },
  );
});

describe('invalidation — the real QueryClient prefix matcher, and no others', () => {
  it('tracksPrefix reaches tracks(q, sort) for arbitrary q/sort', async () => {
    const client = makeClient();
    client.setQueryData(libraryKeys.tracks('rock', 'title'), { items: ['a'] });
    client.setQueryData(libraryKeys.tracks('', 'recent'), { items: ['b'] });

    await client.invalidateQueries({ queryKey: libraryKeys.tracksPrefix });

    expect(client.getQueryState(libraryKeys.tracks('rock', 'title'))?.isInvalidated).toBe(true);
    expect(client.getQueryState(libraryKeys.tracks('', 'recent'))?.isInvalidated).toBe(true);
  });

  it('albumsPrefix reaches albums(...) but not artists(...) — a one-segment difference', async () => {
    const client = makeClient();
    client.setQueryData(libraryKeys.albums('q', 'recent'), { items: ['album'] });
    client.setQueryData(libraryKeys.albums('q', 'recent', CAPPED_LIMIT), {
      items: ['capped album'],
    });
    client.setQueryData(libraryKeys.artists('q', 'recent'), { items: ['artist'] });

    await client.invalidateQueries({ queryKey: libraryKeys.albumsPrefix });

    expect(client.getQueryState(libraryKeys.albums('q', 'recent'))?.isInvalidated).toBe(true);
    expect(
      client.getQueryState(libraryKeys.albums('q', 'recent', CAPPED_LIMIT))?.isInvalidated,
    ).toBe(true);
    expect(client.getQueryState(libraryKeys.artists('q', 'recent'))?.isInvalidated).toBe(false);
  });

  it('searchPrefix reaches search(q) but not suggest(q)', async () => {
    const client = makeClient();
    client.setQueryData(discoveryKeys.search('daft punk'), { items: ['result'] });
    client.setQueryData(discoveryKeys.suggest('daft punk'), { items: ['suggestion'] });

    await client.invalidateQueries({ queryKey: discoveryKeys.searchPrefix });

    expect(client.getQueryState(discoveryKeys.search('daft punk'))?.isInvalidated).toBe(true);
    expect(client.getQueryState(discoveryKeys.suggest('daft punk'))?.isInvalidated).toBe(false);
  });

  it('playlistKeys.details reaches playlistKeys.detail(id), and playlistKeys.list does not', async () => {
    const client = makeClient();
    client.setQueryData(playlistKeys.detail(asPlaylistId('pl-1')), { id: 'pl-1' });
    client.setQueryData(playlistKeys.list, { items: [{ id: 'pl-1' }] });

    await client.invalidateQueries({ queryKey: playlistKeys.details });

    expect(client.getQueryState(playlistKeys.detail(asPlaylistId('pl-1')))?.isInvalidated).toBe(
      true,
    );
    expect(client.getQueryState(playlistKeys.list)?.isInvalidated).toBe(false);
  });

  it('playlistKeys.list reaches playlistKeys.paged, and not playlistKeys.detail(id)', async () => {
    const client = makeClient();
    client.setQueryData(playlistKeys.paged, { pages: [], pageParams: [] });
    client.setQueryData(playlistKeys.detail(asPlaylistId('pl-1')), { id: 'pl-1' });

    await client.invalidateQueries({ queryKey: playlistKeys.list });

    expect(client.getQueryState(playlistKeys.paged)?.isInvalidated).toBe(true);
    expect(client.getQueryState(playlistKeys.detail(asPlaylistId('pl-1')))?.isInvalidated).toBe(
      false,
    );
  });

  it('libraryKeys.summary is not reached by tracksPrefix — summary and tracks are siblings under library', async () => {
    const client = makeClient();
    client.setQueryData(libraryKeys.summary, { total: 0 });

    await client.invalidateQueries({ queryKey: libraryKeys.tracksPrefix });

    expect(client.getQueryState(libraryKeys.summary)?.isInvalidated).toBe(false);
  });
});

type Namespace = Record<string, unknown>;

function sampleOutputs(namespace: Namespace): (readonly unknown[])[] {
  return Object.values(namespace).map((value) => {
    if (typeof value === 'function') {
      const arity = value.length;
      const args = Array.from({ length: arity }, (_unused, i) => `sample-arg-${i}`);
      return partialOf<readonly unknown[]>(Reflect.apply(value, undefined, args));
    }
    return partialOf<readonly unknown[]>(value);
  });
}

function isPrefixOrEqual(a: readonly unknown[], b: readonly unknown[]): boolean {
  const shorter = Math.min(a.length, b.length);
  for (let i = 0; i < shorter; i += 1) {
    if (a[i] !== b[i]) return false;
  }
  return true;
}

describe('invariant — the three namespaces never collide', () => {
  const namespaces: [string, Namespace][] = [
    ['libraryKeys', libraryKeys],
    ['discoveryKeys', discoveryKeys],
    ['playlistKeys', playlistKeys],
  ];

  it.each([
    ['libraryKeys', 'discoveryKeys'],
    ['libraryKeys', 'playlistKeys'],
    ['discoveryKeys', 'playlistKeys'],
  ])(
    'no key or factory output in %s is a prefix of, or equal to, any output in %s',
    (nameA, nameB) => {
      const outputsA = sampleOutputs(namespaces.find(([n]) => n === nameA)![1]);
      const outputsB = sampleOutputs(namespaces.find(([n]) => n === nameB)![1]);

      for (const outA of outputsA) {
        for (const outB of outputsB) {
          expect(isPrefixOrEqual(outA, outB)).toBe(false);
          expect(isPrefixOrEqual(outB, outA)).toBe(false);
        }
      }
    },
  );
});

describe('search key matching', () => {
  describe('isSearchKeyFor', () => {
    it('matches the key built by discoveryKeys.search for the same query', () => {
      expect(isSearchKeyFor(discoveryKeys.search('abba'), 'abba')).toBe(true);
    });

    it('matches when trailing segments are appended to the search key', () => {
      expect(isSearchKeyFor([...discoveryKeys.search('abba'), true], 'abba')).toBe(true);
    });

    it('rejects a key built for a different query', () => {
      expect(isSearchKeyFor(discoveryKeys.search('abba'), 'queen')).toBe(false);
    });
  });
});
