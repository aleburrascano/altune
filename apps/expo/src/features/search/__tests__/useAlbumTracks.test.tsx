import { act, renderHook, waitFor } from '@testing-library/react-native';

import { useAlbumTracks } from '@features/search/view/album/useTracks';
import { createTestQueryClient, createWrapper, signInTestUser } from '@testing/queryHarness';
import { freezeDate } from '@testing/freezeDate';
import { flushPromises } from '@testing/flushPromises';

const CLOCK_START = 1_700_000_000_000;
const JUST_BEFORE_WINDOW_MS = 1_799_999;
const JUST_AFTER_WINDOW_MS = 1_800_001;
const REFETCHED_REQUESTS = 2;

const { __http } = require('@testing/doubles/fetch.js');

const ALBUM_TRACKS_PATH = 'GET /v1/discovery/albums/spotify/album-1/tracks';

afterEach(() => {
  jest.useRealTimers();
});

beforeEach(async () => {
  await signInTestUser();
});

const emptyContent = {
  items: [],
  provider: 'spotify',
  status: 'ok',
  latency_ms: 3,
};

describe('useAlbumTracks bounds the album track fetch', () => {
  it('caps the request with an explicit limit instead of fetching an unbounded tracklist', async () => {
    __http.reply(ALBUM_TRACKS_PATH, { status: 200, json: emptyContent });
    const queryClient = createTestQueryClient();

    const { result } = renderHook(
      () => useAlbumTracks({ provider: 'spotify', externalId: 'album-1' }),
      { wrapper: createWrapper(queryClient) },
    );

    await waitFor(() => expect(result.current.isLoading).toBe(false));

    const params = new URLSearchParams(__http.last().query);
    expect(params.get('limit')).toBe('100');
  });
});

describe('useAlbumTracks sends the ids the album card knows', () => {
  it('lists every source so the server can take featured artists from Spotify', async () => {
    __http.reply(ALBUM_TRACKS_PATH, { status: 200, json: emptyContent });

    const { result } = renderHook(
      () =>
        useAlbumTracks({
          provider: 'spotify',
          externalId: 'album-1',
          allSources: [
            { provider: 'deezer', external_id: 'd-1', url: '' },
            { provider: 'spotify', external_id: 'album-1', url: '' },
          ],
        }),
      { wrapper: createWrapper(createTestQueryClient()) },
    );

    await waitFor(() => expect(result.current.isLoading).toBe(false));

    expect(new URLSearchParams(__http.last().query).get('ids')).toBe('deezer:d-1,spotify:album-1');
    expect(new URLSearchParams(__http.last().query).get('mbid')).toBeNull();
  });

  it('sends the MusicBrainz id when the album card knows one', async () => {
    __http.reply(ALBUM_TRACKS_PATH, { status: 200, json: emptyContent });

    const { result } = renderHook(
      () =>
        useAlbumTracks({
          provider: 'spotify',
          externalId: 'album-1',
          allSources: [
            { provider: 'deezer', external_id: 'd-1', url: '' },
            { provider: 'musicbrainz', external_id: 'mb-1', url: '' },
          ],
        }),
      { wrapper: createWrapper(createTestQueryClient()) },
    );

    await waitFor(() => expect(result.current.isLoading).toBe(false));

    expect(new URLSearchParams(__http.last().query).get('mbid')).toBe('mb-1');
  });
});

describe('useAlbumTracks cancels in-flight requests when the screen unmounts', () => {
  it('aborts the request on navigate-away instead of letting it run to the timeout', async () => {
    __http.hang(ALBUM_TRACKS_PATH);
    const queryClient = createTestQueryClient();

    const { unmount } = renderHook(
      () => useAlbumTracks({ provider: 'spotify', externalId: 'album-1' }),
      { wrapper: createWrapper(queryClient) },
    );

    await waitFor(() =>
      expect(__http.last()?.path).toBe('/v1/discovery/albums/spotify/album-1/tracks'),
    );
    const { signal } = __http.last();
    expect(signal.aborted).toBe(false);

    unmount();

    await waitFor(() => expect(signal.aborted).toBe(true));
  });
});

describe('useAlbumTracks surfaces transient provider failures as errors', () => {
  it.each(['timeout', 'rate_limited', 'circuit_open', 'error'] as const)(
    'flags isError and keeps tracks empty for status %s',
    async (status) => {
      __http.reply(ALBUM_TRACKS_PATH, {
        status: 200,
        json: { items: [], provider_name: 'spotify', status },
      });
      const queryClient = createTestQueryClient();

      const { result } = renderHook(
        () => useAlbumTracks({ provider: 'spotify', externalId: 'album-1' }),
        { wrapper: createWrapper(queryClient) },
      );

      await waitFor(() => expect(result.current.isLoading).toBe(false));

      expect(result.current.tracks).toEqual([]);
      expect(result.current.isError).toBe(true);
    },
  );

  it('does not flag isError for a genuinely empty but healthy album', async () => {
    __http.reply(ALBUM_TRACKS_PATH, {
      status: 200,
      json: { items: [], provider_name: 'spotify', status: 'ok' },
    });
    const queryClient = createTestQueryClient();

    const { result } = renderHook(
      () => useAlbumTracks({ provider: 'spotify', externalId: 'album-1' }),
      { wrapper: createWrapper(queryClient) },
    );

    await waitFor(() => expect(result.current.isLoading).toBe(false));

    expect(result.current.tracks).toEqual([]);
    expect(result.current.isError).toBe(false);
  });
});

describe('useAlbumTracks reopened against the 30-minute content cache window', () => {
  const CACHED_ALBUM_PATH = 'GET /v1/discovery/albums/spotify/album-cache/tracks';

  it.each([
    [
      'serves the cached tracklist without a request 1 ms before 30 minutes',
      JUST_BEFORE_WINDOW_MS,
      1,
    ],
    ['asks the server again 1 ms after 30 minutes', JUST_AFTER_WINDOW_MS, REFETCHED_REQUESTS],
  ])('%s', async (_behaviour, elapsedMs, expectedRequests) => {
    const clock = freezeDate(CLOCK_START);
    __http.reply(CACHED_ALBUM_PATH, {
      status: 200,
      json: { items: [], provider_name: 'spotify', status: 'ok' },
    });
    const wrapper = createWrapper(createTestQueryClient());
    function useHook() {
      return useAlbumTracks({ provider: 'spotify', externalId: 'album-cache' });
    }

    const first = renderHook(useHook, { wrapper });
    await waitFor(() => expect(first.result.current.isLoading).toBe(false));
    expect(first.result.current.isError).toBe(false);
    first.unmount();
    clock.advance(elapsedMs);
    renderHook(useHook, { wrapper });
    await act(async () => {
      await flushPromises();
    });

    expect(__http.countFor(CACHED_ALBUM_PATH)).toBe(expectedRequests);
  });
});

describe('useAlbumTracks refetch', () => {
  it('asks the server again when the caller retries', async () => {
    const requestsAfterRetry = 2;
    __http.reply(ALBUM_TRACKS_PATH, { status: 200, json: emptyContent });
    const { result } = renderHook(
      () => useAlbumTracks({ provider: 'spotify', externalId: 'album-1' }),
      { wrapper: createWrapper(createTestQueryClient()) },
    );
    await waitFor(() => expect(__http.countFor(ALBUM_TRACKS_PATH)).toBe(1));

    act(() => result.current.refetch());

    await waitFor(() => expect(__http.countFor(ALBUM_TRACKS_PATH)).toBe(requestsAfterRetry));
  });
});
