import { TestPlaybackPorts } from '@testing/fakes/playback/TestPlaybackPorts';
import { testDetailAcquisition } from '@testing/fakes/download/testAcquisition';
import type { QueryClient } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react-native';
import { parseJson } from '@testing/typedDoubles';

import type { ArtistContentResponse } from '@features/search/core/content';
import type { DiscoverySource } from '@shared/catalog';
import { discoveryResultFactory } from '@testing/factories';
import { detailKeys } from '@shared/query';
import { useArtistContent } from '@features/search/view/useArtistContent';
import { httpDetailPort } from '@testing/testApi';
import { DetailProvider } from '@features/search/view/DetailProvider';
import { createMemoryDetailPort } from '@testing/fakes/search/inMemoryDetailPort';
import type { DetailPort } from '@features/search/ports/detailPorts';
import { createTestQueryClient, createWrapper, signInTestUser } from '@testing/queryHarness';
import { freezeDate } from '@testing/freezeDate';
import { flushPromises } from '@testing/flushPromises';
import { EVENT_ROUTES, isEventPath } from '@testing/eventRoutes';
import { detailPlaylistSheet } from '@testing/fakes/mobile/playlistBridges';

const CLOCK_START = 1_700_000_000_000;
const JUST_BEFORE_WINDOW_MS = 1_799_999;
const JUST_AFTER_WINDOW_MS = 1_800_001;
const REFETCHED_REQUESTS = 2;

interface PortWrapperProps {
  children: React.ReactNode;
}

const { __http } = require('@testing/doubles/fetch.js');

const ARTIST_CONTENT_PATH = 'GET /v1/discovery/artists/spotify/artist-1/content';

const servedList = { items: [], provider_name: 'spotify', status: 'ok' };

function createPortWrapper(port: DetailPort) {
  const Base = createWrapper(createTestQueryClient());
  return function PortWrapper({ children }: PortWrapperProps) {
    return (
      <Base>
        <TestPlaybackPorts>
          <DetailProvider
            acquisition={testDetailAcquisition}
            playlistSheet={detailPlaylistSheet}
            port={port}
          >
            {children}
          </DetailProvider>
        </TestPlaybackPorts>
      </Base>
    );
  };
}

const emptyContentFetch = {
  items: [],
  provider: 'spotify',
  status: 'ok',
  latency_ms: 3,
};

afterEach(() => {
  jest.useRealTimers();
});

beforeEach(async () => {
  await signInTestUser();
});

describe('useArtistContent bounds the artist albums fetch', () => {
  it('caps the albums request at the same limit as the sibling album track fetches', async () => {
    __http.reply(ARTIST_CONTENT_PATH, {
      status: 200,
      json: { top_tracks: emptyContentFetch, albums: emptyContentFetch },
    });
    const queryClient = createTestQueryClient();

    const { result } = renderHook(
      () =>
        useArtistContent({
          sources: [{ provider: 'spotify', external_id: 'artist-1', url: 'https://s.example/1' }],
        }),
      { wrapper: createWrapper(queryClient) },
    );

    await waitFor(() => expect(result.current.isLoading).toBe(false));

    const params = new URLSearchParams(__http.last().query);
    expect(params.get('albums_limit')).toBe('100');
  });
});

describe('useArtistContent sends the ids the search card knows', () => {
  it('asks with the first source and lists every source', async () => {
    __http.reply(ARTIST_CONTENT_PATH, {
      status: 200,
      json: { top_tracks: emptyContentFetch, albums: emptyContentFetch },
    });

    const { result } = renderHook(
      () =>
        useArtistContent({
          sources: [
            { provider: 'spotify', external_id: 'artist-1', url: '' },
            { provider: 'applemusic', external_id: '42', url: '' },
          ],
        }),
      { wrapper: createWrapper(createTestQueryClient()) },
    );

    await waitFor(() => expect(result.current.isLoading).toBe(false));

    const params = new URLSearchParams(__http.last().query);
    expect(params.get('ids')).toBe('spotify:artist-1,applemusic:42');
  });
});

interface ContentOverrides {
  topStatus?: string;
  albumsStatus?: string;
}

interface SentEvent {
  type: string;
  payload: Record<string, unknown>;
}

describe('logging degraded content', () => {
  function contentResponse(overrides: ContentOverrides): ArtistContentResponse {
    return parseJson<ArtistContentResponse>(
      JSON.stringify({
        top_tracks: {
          items: [],
          provider: 'spotify',
          status: overrides.topStatus ?? 'ok',
          latency_ms: 1,
        },
        albums: {
          items: [],
          provider: 'spotify',
          status: overrides.albumsStatus ?? 'ok',
          latency_ms: 1,
        },
      }),
    );
  }

  describe('useArtistContent logs degraded per-provider content statuses', () => {
    it('logs which side/provider/artist failed when top_tracks status is not ok', async () => {
      const port = createMemoryDetailPort({
        artistContent: {
          'artist-1': contentResponse({ topStatus: 'timeout' }),
        },
      });

      const { result } = renderHook(
        () =>
          useArtistContent({
            sources: [{ provider: 'spotify', external_id: 'artist-1', url: 'https://x' }],
          }),
        { wrapper: createPortWrapper(port) },
      );

      await waitFor(() => expect(result.current.tracksFailure).not.toBeNull(), { timeout: 5000 });

      expect(port.warnings).toContainEqual([
        '[detail] artist top_tracks fetch degraded',
        expect.objectContaining({
          status: 'timeout',
          provider: 'spotify',
          externalId: 'artist-1',
        }),
      ]);
    });

    it('logs when the whole content request throws', async () => {
      const port = createMemoryDetailPort();
      const failing: DetailPort = {
        ...port,
        getArtistContent: () => Promise.reject(new Error('network down')),
      };

      const { result } = renderHook(
        () =>
          useArtistContent({
            sources: [{ provider: 'deezer', external_id: 'artist-2', url: 'https://x' }],
          }),
        { wrapper: createPortWrapper(failing) },
      );

      await waitFor(() => expect(result.current.tracksFailure).not.toBeNull(), { timeout: 5000 });

      expect(port.warnings).toContainEqual([
        '[detail] artist content fetch failed',
        expect.objectContaining({
          provider: 'deezer',
          externalId: 'artist-2',
          error: 'network down',
        }),
      ]);
    });

    it('does not log when both statuses are ok', async () => {
      const port = createMemoryDetailPort({
        artistContent: { 'artist-3': contentResponse({}) },
      });

      const { result } = renderHook(
        () =>
          useArtistContent({
            sources: [{ provider: 'spotify', external_id: 'artist-3', url: 'https://x' }],
          }),
        { wrapper: createPortWrapper(port) },
      );

      await waitFor(() => expect(result.current.isLoading).toBe(false), { timeout: 5000 });

      expect(port.warnings).toEqual([]);
    });
  });
});

describe('aborting on unmount', () => {
  let client: QueryClient;

  let wrapper: ReturnType<typeof createWrapper>;

  beforeEach(async () => {
    await signInTestUser();
    httpDetailPort.health.reset();
    client = createTestQueryClient();
    wrapper = createWrapper(client);
  });

  afterEach(() => client.clear());

  describe.each([
    [
      'useArtistContent',
      'GET /v1/discovery/artists/spotify/a-1/content',
      (): void =>
        void useArtistContent({
          sources: [{ provider: 'spotify', external_id: 'a-1', url: 'https://x' }],
        }),
    ],
  ] as const)('%s, left before its request resolves', (_name, spec, useHook) => {
    it('aborts the in-flight request when the screen unmounts', async () => {
      __http.hang(spec);
      const { unmount } = renderHook(useHook, { wrapper });
      await waitFor(() => expect(__http.countFor(spec)).toBeGreaterThan(0));
      const lastRequest: { signal: AbortSignal } = __http.last();
      const { signal } = lastRequest;
      expect(signal.aborted).toBe(false);

      unmount();

      await waitFor(() => expect(signal.aborted).toBe(true));
    });
  });
});

describe('useArtistContent reopened against the 30-minute content cache window', () => {
  const CACHED_ARTIST_PATH = 'GET /v1/discovery/artists/spotify/artist-cache/content';
  const okList = { items: [], provider_name: 'spotify', status: 'ok' };

  it.each([
    [
      'serves the cached artist page without a request 1 ms before 30 minutes',
      JUST_BEFORE_WINDOW_MS,
      1,
    ],
    ['asks the server again 1 ms after 30 minutes', JUST_AFTER_WINDOW_MS, REFETCHED_REQUESTS],
  ])('%s', async (_behaviour, elapsedMs, expectedRequests) => {
    const clock = freezeDate(CLOCK_START);
    __http.reply(CACHED_ARTIST_PATH, {
      status: 200,
      json: { top_tracks: okList, albums: okList },
    });
    const wrapper = createWrapper(createTestQueryClient());
    function useHook() {
      return useArtistContent({
        sources: [{ provider: 'spotify', external_id: 'artist-cache', url: 'https://s.example/c' }],
      });
    }

    const first = renderHook(useHook, { wrapper });
    await waitFor(() => expect(first.result.current.isLoading).toBe(false));
    expect(first.result.current.tracksFailure).toBeNull();
    expect(first.result.current.albumsFailure).toBeNull();
    first.unmount();
    clock.advance(elapsedMs);
    renderHook(useHook, { wrapper });
    await act(async () => {
      await flushPromises();
    });

    expect(__http.countFor(CACHED_ARTIST_PATH)).toBe(expectedRequests);
  });
});

interface ArtistContentProps {
  sources: DiscoverySource[];
}

describe('useArtistContent through the detail port', () => {
  function track(title: string): ArtistContentResponse['top_tracks']['items'][number] {
    return discoveryResultFactory.build({
      kind: 'track',
      title,
      subtitle: null,
      image_url: null,
      confidence: 'high',
      sources: [],
      extras: {},
    });
  }
  function served(title: string): ArtistContentResponse {
    return {
      top_tracks: { items: [track(title)], provider_name: 'memory', status: 'ok' },
      albums: { items: [], provider_name: 'memory', status: 'ok' },
    };
  }
  const radiohead = [{ provider: 'spotify', external_id: 'radiohead', url: 'https://x' }];
  const bjork = [{ provider: 'spotify', external_id: 'bjork', url: 'https://x' }];
  const unknown = [{ provider: 'spotify', external_id: 'unknown', url: 'https://x' }];
  const port = createMemoryDetailPort({
    artistContent: { radiohead: served('Creep'), bjork: served('Joga') },
  });

  it('returns content seeded for the artist', async () => {
    const { result } = renderHook(() => useArtistContent({ sources: radiohead }), {
      wrapper: createPortWrapper(port),
    });

    await waitFor(() => expect(result.current.topTracks).toHaveLength(1));
    expect(result.current.topTracks[0]).toMatchObject({ title: 'Creep' });
  });

  it('returns no content for an unseeded artist', async () => {
    const { result } = renderHook(() => useArtistContent({ sources: unknown }), {
      wrapper: createPortWrapper(port),
    });

    await waitFor(() => expect(result.current.isLoading).toBe(false));
    expect(result.current.topTracks).toEqual([]);
    expect(result.current.albums).toEqual([]);
  });

  it('returns the new artist content, not the previous one, after a rerender', async () => {
    const { result, rerender } = renderHook(
      ({ sources }: ArtistContentProps) => useArtistContent({ sources }),
      { wrapper: createPortWrapper(port), initialProps: { sources: radiohead } },
    );
    await waitFor(() => expect(result.current.topTracks[0]).toMatchObject({ title: 'Creep' }));

    rerender({ sources: bjork });

    await waitFor(() => expect(result.current.topTracks[0]).toMatchObject({ title: 'Joga' }));
  });
});

describe('useArtistContent tallies each fetch for the detail health metric', () => {
  const EVENTS = EVENT_ROUTES;
  const spotifyArtist = [{ provider: 'spotify', external_id: 'artist-1', url: '' }];

  function sentHealth(): Record<string, unknown>[] {
    const requests: { method: string; path: string; body: string }[] = __http.requests;
    return requests
      .filter((request) => request.method === 'POST' && isEventPath(request.path))
      .map((request) => parseJson<SentEvent>(request.body))
      .filter((event) => event.type === 'search_detail_health')
      .map((event) => event.payload);
  }

  async function renderAndFlush(): Promise<void> {
    const { result } = renderHook(() => useArtistContent({ sources: spotifyArtist }), {
      wrapper: createWrapper(createTestQueryClient()),
    });
    await waitFor(() => expect(result.current.isLoading).toBe(false));
    httpDetailPort.health.flush();
  }

  beforeEach(() => {
    httpDetailPort.health.reset();
    __http.reply(EVENTS, { status: 204 });
  });

  it('counts a fully served artist page as a success', async () => {
    __http.reply(ARTIST_CONTENT_PATH, {
      status: 200,
      json: { top_tracks: servedList, albums: servedList },
    });

    await renderAndFlush();

    await waitFor(() =>
      expect(sentHealth()).toEqual([
        expect.objectContaining({ content_artist_content_ok: 1, content_artist_content_failed: 0 }),
      ]),
    );
  });

  it('counts a request the provider refused as a failure', async () => {
    __http.reply(ARTIST_CONTENT_PATH, {
      status: 502,
      json: { status: 'error', code: 'discovery.provider_error' },
    });

    await renderAndFlush();

    await waitFor(() =>
      expect(sentHealth()).toEqual([
        expect.objectContaining({ content_artist_content_ok: 0, content_artist_content_failed: 1 }),
      ]),
    );
  });
});

describe('useArtistContent albums', () => {
  const spotifyArtist = [{ provider: 'spotify', external_id: 'artist-1', url: '' }];
  const album = discoveryResultFactory.build({
    kind: 'album',
    title: 'Kid A',
    subtitle: 'Radiohead',
    image_url: null,
    confidence: 'high',
    sources: [{ provider: 'spotify', external_id: 'kid-a', url: '' }],
    extras: {},
  });

  function replyAlbums(status: string): void {
    __http.reply(ARTIST_CONTENT_PATH, {
      status: 200,
      json: {
        top_tracks: servedList,
        albums: { ...servedList, items: [album], status },
      },
    });
  }

  it('shows the albums of a served page', async () => {
    replyAlbums('ok');

    const { result } = renderHook(() => useArtistContent({ sources: spotifyArtist }), {
      wrapper: createWrapper(createTestQueryClient()),
    });

    await waitFor(() => expect(result.current.albums).toHaveLength(1));
    expect(result.current.albums[0]).toMatchObject({ title: 'Kid A' });
    expect(result.current.isErrorAlbums).toBe(false);
  });

  it('shows no albums and an albums error when the albums side is degraded', async () => {
    replyAlbums('timeout');

    const { result } = renderHook(() => useArtistContent({ sources: spotifyArtist }), {
      wrapper: createWrapper(createTestQueryClient()),
    });

    await waitFor(() => expect(result.current.isErrorAlbums).toBe(true));
    expect(result.current.albums).toEqual([]);
  });
});

describe('useArtistContent with no source to ask', () => {
  it('sends nothing and reports no failure', async () => {
    const queryClient = createTestQueryClient();

    const { result } = renderHook(() => useArtistContent({ sources: [] }), {
      wrapper: createWrapper(queryClient),
    });
    await act(async () => {
      await flushPromises();
    });

    expect(__http.requests).toHaveLength(0);
    expect(result.current.isLoading).toBe(false);
    expect(result.current.tracksFailure).toBeNull();
    expect(result.current.albumsFailure).toBeNull();
    expect(queryClient.getQueryState(detailKeys.artistContent('', '', ''))).toBeDefined();
  });
});

describe('useArtistContent caches per artist', () => {
  it('keys the cache by the first source and every known id', async () => {
    __http.reply(ARTIST_CONTENT_PATH, {
      status: 200,
      json: { top_tracks: servedList, albums: servedList },
    });
    const queryClient = createTestQueryClient();
    const sources = [
      { provider: 'spotify', external_id: 'artist-1', url: '' },
      { provider: 'applemusic', external_id: '42', url: '' },
    ];

    const { result } = renderHook(() => useArtistContent({ sources }), {
      wrapper: createWrapper(queryClient),
    });
    await waitFor(() => expect(result.current.isLoading).toBe(false));

    const key = detailKeys.artistContent('spotify', 'artist-1', 'spotify:artist-1,applemusic:42');
    expect(queryClient.getQueryState(key)?.status).toBe('success');
  });
});

describe('useArtistContent under caller control', () => {
  const spotifyArtist = [{ provider: 'spotify', external_id: 'artist-1', url: '' }];
  const servedPage = { status: 200, json: { top_tracks: servedList, albums: servedList } };

  it('sends nothing while the caller keeps it disabled', async () => {
    __http.reply(ARTIST_CONTENT_PATH, servedPage);
    renderHook(() => useArtistContent({ sources: spotifyArtist, enabled: false }), {
      wrapper: createWrapper(createTestQueryClient()),
    });
    await act(async () => {
      await flushPromises();
    });

    expect(__http.countFor(ARTIST_CONTENT_PATH)).toBe(0);
  });

  it('asks the server again when the caller retries', async () => {
    const requestsAfterRetry = 2;
    __http.reply(ARTIST_CONTENT_PATH, servedPage);
    const { result } = renderHook(() => useArtistContent({ sources: spotifyArtist }), {
      wrapper: createWrapper(createTestQueryClient()),
    });
    await waitFor(() => expect(__http.countFor(ARTIST_CONTENT_PATH)).toBe(1));

    act(() => result.current.refetch());

    await waitFor(() => expect(__http.countFor(ARTIST_CONTENT_PATH)).toBe(requestsAfterRetry));
  });
});
