import type { QueryClient } from '@tanstack/react-query';
import { lastRequest } from '@testing/typedDoubles';

import { renderHook, waitFor } from '@testing-library/react-native';
import { libraryKeys } from '@shared/query';
import { asTrackId, type TrackResponse } from '@shared/catalog';
import {
  discoveryResultFactory,
  listTracksResponseFactory,
  trackResponseFactory,
} from '@testing/factories';

import {
  useLibraryTracksForAlbum,
  useLibraryTracksForArtist,
  useLibraryAlbumsForArtist,
} from '@features/search/view/useLibraryMatches';
import { createTestQueryClient, createWrapper, signInTestUser } from '@testing/queryHarness';
import { flushPromises } from '@testing/flushPromises';

const { __http } = require('@testing/doubles/fetch.js');

const LOOKUP_LIMIT = 200;
const LOOKUP_MAX_PAGES = 5;
const HITS_ROW_ID = 900;
const TWO_LOOKUPS = 2;
const ALBUM_KEY = 'hits|artist';
const ARTIST_KEY = 'artist';

function keyed(
  kind: 'album' | 'artist',
  title: string,
  subtitle: string | null,
  identityKey: string | undefined,
) {
  return {
    ...discoveryResultFactory.build({ kind, title, subtitle, extras: {} }),
    identity_key: identityKey,
  };
}

function album(identityKey = ALBUM_KEY) {
  return keyed('album', 'Hits', 'Artist', identityKey);
}

function artist(identityKey = ARTIST_KEY) {
  return keyed('artist', 'Artist', null, identityKey);
}

function withoutKey(kind: 'album' | 'artist') {
  return kind === 'album'
    ? keyed('album', 'Hits', 'Artist', undefined)
    : keyed('artist', 'Artist', null, undefined);
}

describe('useLibraryTracks', () => {
  const TRACKS = 'GET /v1/tracks';

  function row(i: number, albumTitle: string) {
    return trackResponseFactory.build({
      id: asTrackId(`t${i}`),
      title: `T${i}`,
      artist: 'Artist',
      album: albumTitle,
      duration_seconds: null,
      added_at: '2024-01-01T00:00:00Z',
      acquisition_status: 'ready',
      artwork_url: null,
      failure_reason: null,
      year: null,
      genre: null,
      track_number: null,
      album_artist: 'Artist',
      isrc: null,
      audio_ref: null,
    });
  }

  function page(rows: TrackResponse[], hasMore: boolean) {
    const body = listTracksResponseFactory.build({
      items: rows,
      limit: LOOKUP_LIMIT,
      offset: 0,
      has_more: hasMore,
    });
    return { status: 200, json: body };
  }

  function filler(count: number) {
    return Array.from({ length: count }, (_, i) => row(i, 'Hits'));
  }

  let client: QueryClient;

  let wrapper: ReturnType<typeof createWrapper>;

  beforeEach(async () => {
    __http.reset();
    client = createTestQueryClient();
    wrapper = createWrapper(client);
    await signInTestUser();
  });

  describe('useLibraryTracksForAlbum pages the lookup', () => {
    it('finds album tracks that sit past the first page', async () => {
      __http.replyOnce(TRACKS, page(filler(LOOKUP_LIMIT), true));
      __http.replyOnce(TRACKS, page([row(HITS_ROW_ID, 'Hits')], false));
      const hook = renderHook(() => useLibraryTracksForAlbum(album()), { wrapper });
      await waitFor(() => expect(hook.result.current).toHaveLength(LOOKUP_LIMIT + 1));
      expect(hook.result.current.complete).toBe(true);
    });

    it('stops at the page ceiling and reports the lookup incomplete', async () => {
      __http.reply(TRACKS, page(filler(LOOKUP_LIMIT), true));
      const hook = renderHook(() => useLibraryTracksForAlbum(album()), { wrapper });
      await waitFor(() => expect(__http.countFor(TRACKS)).toBe(LOOKUP_MAX_PAGES));
      await waitFor(() => expect(hook.result.current.complete).toBe(false));
    });
  });

  describe('aborting on unmount', () => {
    let client: QueryClient;

    let wrapper: ReturnType<typeof createWrapper>;

    beforeEach(async () => {
      await signInTestUser();
      client = createTestQueryClient();
      wrapper = createWrapper(client);
    });

    afterEach(() => client.clear());

    describe.each([
      [
        'useLibraryTracksForAlbum',
        'GET /v1/tracks',
        (): void => void useLibraryTracksForAlbum(album('discovery|daft punk')),
      ],
      [
        'useLibraryTracksForArtist',
        'GET /v1/tracks',
        (): void => void useLibraryTracksForArtist(artist('daft punk')),
      ],
    ] as const)('%s, left before its request resolves', (_name, spec, useHook) => {
      it('aborts the in-flight request when the screen unmounts', async () => {
        __http.hang(spec);
        const { unmount } = renderHook(useHook, { wrapper });
        await waitFor(() => expect(__http.countFor(spec)).toBeGreaterThan(0));
        const { signal } = lastRequest<{ signal: AbortSignal }>();

        unmount();

        await waitFor(() => expect(signal.aborted).toBe(true));
      });
    });
  });

  describe('the server matches the library rows by identity key', () => {
    it('asks for an album by its identity key and returns what the server matched', async () => {
      __http.replyOnce(TRACKS, page([row(1, 'Hits')], false));
      const hook = renderHook(() => useLibraryTracksForAlbum(album()), { wrapper });

      await waitFor(() => expect(hook.result.current.map((t) => t.id)).toEqual(['t1']));

      const params = new URLSearchParams(__http.last().query);
      expect(params.get('album_key')).toBe(ALBUM_KEY);
      expect(params.has('q')).toBe(false);
    });

    it('finds the library tracks of an artist whose extras say nothing about ownership', async () => {
      __http.replyOnce(TRACKS, page([row(1, 'Hits')], false));
      const hook = renderHook(() => useLibraryTracksForArtist(artist()), { wrapper });

      await waitFor(() => expect(hook.result.current.map((t) => t.id)).toEqual(['t1']));

      const params = new URLSearchParams(__http.last().query);
      expect(params.get('artist_key')).toBe(ARTIST_KEY);
    });

    it('keeps the two lookups apart in the cache', async () => {
      __http.reply(TRACKS, page([row(1, 'Hits')], false));
      const same = 'same';
      renderHook(
        () => {
          useLibraryTracksForAlbum(album(same));
          useLibraryTracksForArtist(artist(same));
        },
        { wrapper },
      );

      await waitFor(() => expect(__http.countFor(TRACKS)).toBe(TWO_LOOKUPS));
    });

    it.each([
      ['an album', () => useLibraryTracksForAlbum(withoutKey('album'))],
      ['an album with an empty key', () => useLibraryTracksForAlbum(album(''))],
      ['an artist', () => useLibraryTracksForArtist(withoutKey('artist'))],
    ])('asks the library nothing for %s the server sent no identity key for', async (_n, use) => {
      const hook = renderHook(use, { wrapper });

      await flushPromises();

      expect(__http.countFor(TRACKS)).toBe(0);
      expect(hook.result.current).toHaveLength(0);
      expect(hook.result.current.complete).toBe(true);
    });
  });

  describe('a lookup that cannot be trusted as the whole library', () => {
    it('reports the album lookup incomplete when the request fails', async () => {
      __http.fail(TRACKS);
      const hook = renderHook(() => useLibraryTracksForAlbum(album()), { wrapper });
      await waitFor(() => expect(__http.countFor(TRACKS)).toBeGreaterThan(0));
      await waitFor(() => expect(hook.result.current.complete).toBe(false));
    });

    it('reports the artist lookup incomplete at the page ceiling', async () => {
      __http.reply(TRACKS, page(filler(LOOKUP_LIMIT), true));
      const hook = renderHook(() => useLibraryTracksForArtist(artist()), { wrapper });
      await waitFor(() => expect(__http.countFor(TRACKS)).toBe(LOOKUP_MAX_PAGES));
      await waitFor(() => expect(hook.result.current.complete).toBe(false));
    });
  });
});

describe('useLibraryAlbumsForArtist', () => {
  const LIBRARY_ALBUMS_PATH = 'GET /v1/library/albums';
  const DAFT_PUNK_KEY = 'daft punk';

  beforeEach(async () => {
    __http.reset();
    await signInTestUser();
  });

  describe('useLibraryAlbumsForArtist bounds the library albums fetch', () => {
    it('caps the request at the same limit as the sibling detail lists', async () => {
      __http.reply(LIBRARY_ALBUMS_PATH, { status: 200, json: { items: [], total: 0 } });
      const queryClient = createTestQueryClient();

      renderHook(() => useLibraryAlbumsForArtist(artist(DAFT_PUNK_KEY), true), {
        wrapper: createWrapper(queryClient),
      });

      await waitFor(() => expect(__http.last()?.path).toBe('/v1/library/albums'));

      const params = new URLSearchParams(__http.last().query);
      expect(params.get('limit')).toBe('100');
      expect(params.get('artist_key')).toBe(DAFT_PUNK_KEY);
      expect(params.has('q')).toBe(false);
    });

    it('caches under a key the library screen’s uncapped albums query cannot satisfy', async () => {
      __http.reply(LIBRARY_ALBUMS_PATH, { status: 200, json: { items: [], total: 0 } });
      const queryClient = createTestQueryClient();
      queryClient.setQueryData(libraryKeys.albums(DAFT_PUNK_KEY, 'recent'), {
        items: [],
        total: 0,
      });

      renderHook(() => useLibraryAlbumsForArtist(artist(DAFT_PUNK_KEY), true), {
        wrapper: createWrapper(queryClient),
      });

      await waitFor(() => expect(__http.countFor(LIBRARY_ALBUMS_PATH)).toBe(1));
    });

    it('asks nothing for an artist with no identity key', async () => {
      renderHook(() => useLibraryAlbumsForArtist(withoutKey('artist'), true), {
        wrapper: createWrapper(createTestQueryClient()),
      });

      await flushPromises();

      expect(__http.countFor(LIBRARY_ALBUMS_PATH)).toBe(0);
    });
  });

  describe('aborting on unmount', () => {
    let client: QueryClient;

    let wrapper: ReturnType<typeof createWrapper>;

    beforeEach(async () => {
      await signInTestUser();
      client = createTestQueryClient();
      wrapper = createWrapper(client);
    });

    afterEach(() => client.clear());

    describe.each([
      [
        'useLibraryAlbumsForArtist',
        'GET /v1/library/albums',
        (): void => void useLibraryAlbumsForArtist(artist(DAFT_PUNK_KEY), true),
      ],
    ] as const)('%s, left before its request resolves', (_name, spec, useHook) => {
      it('aborts the in-flight request when the screen unmounts', async () => {
        __http.hang(spec);
        const { unmount } = renderHook(useHook, { wrapper });
        await waitFor(() => expect(__http.countFor(spec)).toBeGreaterThan(0));
        const { signal } = lastRequest<{ signal: AbortSignal }>();

        unmount();

        await waitFor(() => expect(signal.aborted).toBe(true));
      });
    });
  });
});
