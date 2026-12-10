import { QueryClient } from '@tanstack/react-query';

import { act, renderHook } from '@testing-library/react-native';
import { isRetryable } from '@shared/failure';
import type { DiscoverySource } from '@shared/catalog';

import { httpDetailPort } from '@testing/test/api';
import { useAlbumTracks } from '@features/search/view/album/useTracks';
import { useArtistContent } from '@features/search/view/artist/useContent';
import { useRelatedTracks } from '@features/search/view/related/useTracks';
import { createPortWrapper, signInTestUser } from '@testing/queryHarness';
import type { DetailPort } from '@features/search/ports/detailPorts';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';

beforeEach(() => {
  recordLogs();
});
const { __http } = require('@testing/doubles/fetch.js');

const MAX_RETRIES = 5;
const RETRY_WINDOW_MS = 60_000;
const quietDetailPort: DetailPort = { ...httpDetailPort, warn: () => undefined };

function createWrapper(client: QueryClient) {
  return createPortWrapper(client, { detail: quietDetailPort });
}

describe('useContentFetchRetry', () => {
  function appQueryClient() {
    return new QueryClient({
      defaultOptions: {
        queries: {
          retry: (failureCount, error) => isRetryable(error) && failureCount < MAX_RETRIES,
        },
      },
    });
  }

  const ALBUM_PATH = 'GET /v1/discovery/albums/spotify/album-1/tracks';

  const ARTIST_PATH = 'GET /v1/discovery/artists/spotify/artist-1/content';

  const RELATED_PATH = 'GET /v1/discovery/tracks/soundcloud/sc-1/related';

  const artistSources: DiscoverySource[] = [
    { provider: 'spotify', external_id: 'artist-1', url: 'https://x' },
  ];

  const trackSources: DiscoverySource[] = [
    { provider: 'soundcloud', external_id: 'sc-1', url: 'https://x' },
  ];

  const hooks = [
    {
      name: 'useAlbumTracks',
      path: ALBUM_PATH,
      use: () => useAlbumTracks({ provider: 'spotify', externalId: 'album-1' }).isError,
      useFailure: () => useAlbumTracks({ provider: 'spotify', externalId: 'album-1' }).failure,
    },
    {
      name: 'useArtistContent',
      path: ARTIST_PATH,
      use: () => useArtistContent({ sources: artistSources }).tracksFailure !== null,
      useFailure: () => useArtistContent({ sources: artistSources }).tracksFailure,
    },
    {
      name: 'useRelatedTracks',
      path: RELATED_PATH,
      use: () => useRelatedTracks({ sources: trackSources }).isError,
      useFailure: () => useRelatedTracks({ sources: trackSources }).failure,
    },
  ];

  const settledFailures = [
    { status: 503, code: 'discovery.provider_circuit_open' },
    { status: 502, code: 'discovery.provider_error' },
    { status: 504, code: 'discovery.provider_timeout' },
    { status: 503, code: 'discovery.provider_rate_limited' },
  ];

  async function renderWithPastBackoff<T>(use: () => T): Promise<T> {
    const queryClient = appQueryClient();
    const { result, unmount } = renderHook(use, { wrapper: createWrapper(queryClient) });
    await act(async () => {
      await jest.advanceTimersByTimeAsync(RETRY_WINDOW_MS);
    });
    const state = result.current;
    unmount();
    queryClient.clear();
    return state;
  }

  beforeEach(async () => {
    jest.useFakeTimers();
    await signInTestUser();
  });

  afterEach(() => {
    jest.useRealTimers();
  });

  describe.each(hooks)('$name fails fast on a settled content failure', ({ path, use }) => {
    it.each(settledFailures)('shows the error after one request for $status $code', async (f) => {
      __http.reply(path, { status: f.status, json: { status: 'error', code: f.code } });

      const isError = await renderWithPastBackoff(use);

      expect(isError).toBe(true);
      expect(__http.countFor(path)).toBe(1);
    });

    it('still retries a 5xx without a discovery code', async () => {
      __http.replyOnce(path, { status: 500, json: { code: 'internal' } });
      __http.reply(path, { status: 500, json: { code: 'internal' } });

      await renderWithPastBackoff(use);

      expect(__http.countFor(path)).toBeGreaterThan(1);
    });
  });

  describe.each(hooks)('$name reports why the content fetch failed', ({ path, useFailure }) => {
    it.each(settledFailures)('classifies $status $code as settled', async (f) => {
      __http.reply(path, { status: f.status, json: { status: 'error', code: f.code } });

      expect(await renderWithPastBackoff(useFailure)).toBe('settled');
    });

    it('classifies an unreachable server as transient', async () => {
      __http.fail(path);

      expect(await renderWithPastBackoff(useFailure)).toBe('transient');
    });
  });
});
