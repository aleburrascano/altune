import { testAcquisition } from '@testing/fakes/download/testAcquisition';
import { act, renderHook, waitFor } from '@testing-library/react-native';
import { parseJson } from '@testing/typedDoubles';
import { ApiError } from '@shared/failure';
import { asTrackId, isFailed, isPending } from '@shared/catalog';
import type { CreateTrackRequest, TrackResponse, DiscoveryResult } from '@shared/catalog';
import {
  discoveryResultFactory,
  fixtureIdentityKey,
  trackResponseFactory,
} from '@testing/factories';
import type { SaveInput } from '@features/search/core/saveTrack';
import { discoveryKeys, libraryKeys } from '@shared/query';
import { runSignOutCleanups } from '@testing/testServices';
import { useSaveTrack, useTrackSave } from '@features/search/view/useSaveTrack';
import { ownedTrack } from '@features/search/core/ownedTrack';
import { createMemoryDetailPort } from '@testing/fakes/search/inMemoryDetailPort';
import type { DetailPort } from '@features/search/ports/detailPorts';
import { createPortWrapper, createTestQueryClient, signInTestUser } from '@testing/queryHarness';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';
import { flushPromises } from '@testing/flushPromises';
import { EVENT_ROUTES, isEventPath } from '@testing/eventRoutes';

beforeEach(() => {
  recordLogs();
});
const mockCreateTrack = jest.fn<Promise<TrackResponse>, [CreateTrackRequest]>();

function saveRequest(overrides: Partial<CreateTrackRequest> = {}): SaveInput {
  const body: CreateTrackRequest = {
    title: 'Idioteque',
    artist: 'Radiohead',
    album: null,
    duration_seconds: null,
    artwork_url: null,
    isrc: null,
    year: null,
    genre: null,
    album_artist: null,
    track_number: null,
    ...overrides,
  };
  return { body, identityKey: fixtureIdentityKey(body.title, body.artist) };
}

const mockRetryAcquisition = jest.fn<Promise<void>, [unknown]>();

const { __http } = require('@testing/doubles/fetch.js');

const EVENTS = EVENT_ROUTES;
const NOT_FOUND = 404;
const BAD_REQUEST = 400;
const UNPROCESSABLE = 422;
const SERVICE_UNAVAILABLE = 503;
const TWO_CALLS = 2;

function postedEventTypes(): string[] {
  const requests: { method: string; path: string; body: string }[] = __http.requests;
  return requests
    .filter((request) => request.method === 'POST' && isEventPath(request.path))
    .map((request) => {
      const event = parseJson<{ type: string }>(request.body);
      return event.type;
    });
}

beforeEach(async () => {
  await signInTestUser();
  __http.replyAll({ status: 204 });
});

describe('useSaveTrack', () => {
  function createWrapper(
    queryClient: ReturnType<typeof createTestQueryClient>,
    base: DetailPort = createMemoryDetailPort(),
  ) {
    const detail = {
      ...base,
      createTrack: (body: CreateTrackRequest) => mockCreateTrack(body),
    };
    return createPortWrapper(queryClient, { detail });
  }

  describe('seeding download meta', () => {
    function saved(): TrackResponse {
      return trackResponseFactory.build({
        id: asTrackId('server-1'),
        title: 'Idioteque',
        artist: 'Radiohead',
        album: null,
        duration_seconds: 300,
        added_at: '2024-01-01T00:00:00Z',
        acquisition_status: 'pending',
        artwork_url: 'https://cdn/idioteque.png',
        failure_reason: null,
        year: null,
        genre: null,
        track_number: null,
        album_artist: null,
        isrc: null,
        audio_ref: null,
      });
    }

    function setup() {
      return { wrapper: createWrapper(createTestQueryClient({ mutations: true })) };
    }

    beforeEach(() => {
      mockCreateTrack.mockReset();
      testAcquisition.trackStatus.getState().reset();
      testAcquisition.downloads.getState().reset();
    });

    afterEach(() => {
      testAcquisition.downloads.getState().reset();
    });

    describe('useSaveTrack — download meta', () => {
      it('remembers the real title/artist/artwork under the real id once the save lands', async () => {
        const { wrapper } = setup();
        mockCreateTrack.mockResolvedValue(saved());

        const { result } = renderHook(() => useSaveTrack(), { wrapper });
        await act(async () => {
          await result.current.mutateAsync(saveRequest());
        });

        testAcquisition.downloads.getState().start(asTrackId('server-1'));

        expect(testAcquisition.downloads.getState().entries['server-1']).toEqual({
          trackId: 'server-1',
          phase: 'finding',
          title: 'Idioteque',
          artist: 'Radiohead',
          artworkUrl: 'https://cdn/idioteque.png',
        });
      });

      it('remembers nothing when the save fails', async () => {
        const { wrapper } = setup();
        mockCreateTrack.mockRejectedValue(new Error('502 bad gateway'));

        const { result } = renderHook(() => useSaveTrack(), { wrapper });
        await act(async () => {
          await result.current.mutateAsync(saveRequest()).catch(() => undefined);
        });

        expect(testAcquisition.downloads.getState().remembered).toEqual({});
      });
    });
  });

  describe('invalidating derived caches', () => {
    function saved(): TrackResponse {
      return trackResponseFactory.build({
        id: asTrackId('server-1'),
        title: 'Idioteque',
        artist: 'Radiohead',
        album: null,
        duration_seconds: 300,
        added_at: '2024-01-01T00:00:00Z',
        acquisition_status: 'pending',
        artwork_url: null,
        failure_reason: null,
        year: null,
        genre: null,
        track_number: null,
        album_artist: null,
        isrc: null,
        audio_ref: null,
      });
    }

    const derivedKeys = [
      libraryKeys.albums('', 'recent'),
      libraryKeys.artists('', 'recent'),
      libraryKeys.summary,
      libraryKeys.lookup('idioteque'),
    ];

    const keysThatStayValid = [
      libraryKeys.featuring('radiohead'),
      libraryKeys.tracksAll('', 'recent'),
      discoveryKeys.history,
    ];

    const cachedKeys = [...derivedKeys, ...keysThatStayValid];

    function setup() {
      const queryClient = createTestQueryClient({ mutations: true });
      for (const key of cachedKeys) queryClient.setQueryData(key, { items: [], total: 0 });
      return { queryClient, wrapper: createWrapper(queryClient) };
    }

    function invalidatedKeys(
      queryClient: ReturnType<typeof createTestQueryClient>,
    ): readonly (readonly unknown[])[] {
      return cachedKeys.filter((key) => queryClient.getQueryState(key)?.isInvalidated === true);
    }

    beforeEach(() => {
      mockCreateTrack.mockReset();
      testAcquisition.trackStatus.getState().reset();
    });

    describe('useSaveTrack — derived caches', () => {
      it('invalidates nothing itself once the save lands: track_added_to_library refreshes the derived caches', async () => {
        const { queryClient, wrapper } = setup();
        mockCreateTrack.mockResolvedValue(saved());

        const { result } = renderHook(() => useSaveTrack(), { wrapper });
        await act(async () => {
          await result.current.mutateAsync(saveRequest());
        });

        expect(invalidatedKeys(queryClient)).toEqual([]);
      });

      it('invalidates nothing when the save fails', async () => {
        const { queryClient, wrapper } = setup();
        mockCreateTrack.mockRejectedValue(new Error('502 bad gateway'));

        const { result } = renderHook(() => useSaveTrack(), { wrapper });
        await act(async () => {
          await result.current.mutateAsync(saveRequest()).catch(() => undefined);
        });

        expect(invalidatedKeys(queryClient)).toEqual([]);
      });
    });
  });

  describe('logging a failed save', () => {
    beforeEach(() => {
      jest.clearAllMocks();
    });

    describe('useSaveTrack logs the reason a save failed', () => {
      it('logs the error message and track identity on save failure', async () => {
        mockCreateTrack.mockRejectedValue(new Error('502 bad gateway'));
        const detail = createMemoryDetailPort();

        const { result } = renderHook(() => useSaveTrack(), {
          wrapper: createWrapper(createTestQueryClient(), detail),
        });

        await act(async () => {
          await result.current.mutateAsync(saveRequest()).catch(() => {});
        });

        expect(detail.warnings).toContainEqual([
          '[detail] save track failed',
          expect.objectContaining({
            title: 'Idioteque',
            artist: 'Radiohead',
            error: '502 bad gateway',
          }),
        ]);
      });
    });
  });

  describe('a save in flight at sign-out', () => {
    it('leaves the status store and outbox untouched when it resolves afterwards', async () => {
      const queryClient = createTestQueryClient({ mutations: true });
      let resolveSave: ((track: TrackResponse) => void) | undefined;
      mockCreateTrack.mockReset();
      mockCreateTrack.mockReturnValue(
        new Promise<TrackResponse>((resolve) => {
          resolveSave = resolve;
        }),
      );
      testAcquisition.trackStatus.getState().reset();

      const { result } = renderHook(() => useSaveTrack(), {
        wrapper: createWrapper(queryClient),
      });
      let pendingSave: Promise<unknown> = Promise.resolve();
      act(() => {
        pendingSave = result.current.mutateAsync(saveRequest()).catch(() => undefined);
      });
      act(() => {
        runSignOutCleanups();
      });
      const statusesAfterSignOut = testAcquisition.trackStatus.getState().statuses;
      await act(async () => {
        resolveSave?.(
          trackResponseFactory.build({
            id: asTrackId('server-1'),
            title: 'Idioteque',
            artist: 'Radiohead',
            acquisition_status: 'pending',
          }),
        );
        await pendingSave;
        await flushPromises();
      });

      expect(testAcquisition.trackStatus.getState().statuses).toBe(statusesAfterSignOut);
      expect(postedEventTypes()).not.toContain('library_add');
    });
  });

  describe('two different tracks saving in flight together', () => {
    interface Settle {
      resolve: (track: TrackResponse) => void;
      reject: (error: Error) => void;
    }

    async function startBoth() {
      const settles: Record<string, Settle> = {};
      mockCreateTrack.mockReset();
      mockCreateTrack.mockImplementation((body) => {
        return new Promise<TrackResponse>((resolve, reject) => {
          settles[body.title] = { resolve, reject };
        });
      });
      testAcquisition.trackStatus.getState().reset();
      const queryClient = createTestQueryClient({ mutations: true });
      const { result } = renderHook(() => useSaveTrack(), { wrapper: createWrapper(queryClient) });
      await act(async () => {
        result.current.mutate(saveRequest({ title: 'Album', artist: 'Artist' }));
        result.current.mutate(saveRequest({ title: 'Hits', artist: 'Artist' }));
      });
      return settles;
    }

    function savedOn(title: string): TrackResponse {
      return trackResponseFactory.build({
        id: asTrackId(`server-${title}`),
        title,
        artist: 'Artist',
        acquisition_status: 'pending',
      });
    }

    function failedIds(): string[] {
      const { statuses } = testAcquisition.trackStatus.getState();
      return Object.entries(statuses)
        .filter(([, status]) => isFailed(status.acquisitionStatus))
        .map(([id]) => id);
    }

    it.each([
      ['rejected first', ['Album', 'Hits']],
      ['rejected last', ['Hits', 'Album']],
    ])('marks only the rejected save failed when it is %s', async (_label, order) => {
      const settles = await startBoth();
      const [first = '', second = ''] = order;

      await act(async () => {
        settles[first]!.reject(new Error('boom'));
      });
      await act(async () => {
        settles[second]!.resolve(savedOn(second));
      });

      expect(failedIds()).toHaveLength(1);
      expect(
        testAcquisition.trackStatus.getState().statuses[asTrackId(`server-${second}`)],
      ).toBeDefined();
    });

    it('keeps the survivor placeholder status while the other save fails', async () => {
      const settles = await startBoth();
      const pendingBefore = Object.keys(testAcquisition.trackStatus.getState().statuses);

      await act(async () => {
        settles['Album']!.reject(new Error('boom'));
      });

      expect(pendingBefore).toHaveLength(TWO_CALLS);
      expect(failedIds()).toHaveLength(1);
      const statuses = testAcquisition.trackStatus.getState().statuses;
      const survivors = Object.values(statuses).filter((status) =>
        isPending(status.acquisitionStatus),
      );
      expect(survivors).toHaveLength(1);
    });
  });

  describe('saving through the memory fake', () => {
    const request = saveRequest();

    function setup(port: DetailPort) {
      const wrapper = createPortWrapper(createTestQueryClient({ mutations: true }), {
        detail: port,
      });
      return renderHook(() => useSaveTrack(), { wrapper });
    }

    function trackCount(port: DetailPort): Promise<number> {
      return port.getTracks({ limit: 50, offset: 0 }).then((page) => page.items.length);
    }

    beforeEach(() => {
      testAcquisition.trackStatus.getState().reset();
    });

    it('puts the new track into the fake, which held none before', async () => {
      const port = createMemoryDetailPort();
      expect(await trackCount(port)).toBe(0);
      const { result } = setup(port);

      await act(async () => {
        await result.current.mutateAsync(request);
      });

      expect(await trackCount(port)).toBe(1);
    });

    it('adds the track once when the same result is saved twice', async () => {
      const port = createMemoryDetailPort();
      const { result } = setup(port);

      await act(async () => {
        await result.current.mutateAsync(request);
        await result.current.mutateAsync(request);
      });

      expect(await trackCount(port)).toBe(1);
    });

    it.each([
      [SERVICE_UNAVAILABLE, true],
      [NOT_FOUND, false],
    ])('reports a %i rejection as retryable=%s', async (status, retryable) => {
      const memory = createMemoryDetailPort();
      const port: DetailPort = {
        ...memory,
        createTrack: () => Promise.reject(new ApiError(status, `${status} failed`)),
      };
      const { result } = setup(port);

      await act(async () => {
        await result.current.mutateAsync(request).catch(() => undefined);
      });

      await waitFor(() => expect(result.current.failure).not.toBeNull());
      expect(result.current.failure?.isRetryable).toBe(retryable);
      expect(memory.warnings).toContainEqual([
        '[detail] save track failed',
        expect.objectContaining({ retryable }),
      ]);
    });
  });

  describe('useSaveTrack — terminal status delivered before the save response', () => {
    const serverId = asTrackId('server-race');

    function pendingResponse(): TrackResponse {
      return trackResponseFactory.build({
        id: serverId,
        title: 'Idioteque',
        artist: 'Radiohead',
        album: null,
        duration_seconds: 300,
        added_at: '2024-01-01T00:00:00Z',
        acquisition_status: 'pending',
        artwork_url: null,
        failure_reason: null,
        year: null,
        genre: null,
        track_number: null,
        album_artist: null,
        isrc: null,
        audio_ref: null,
      });
    }

    beforeEach(() => {
      mockCreateTrack.mockReset();
      testAcquisition.trackStatus.getState().reset();
    });

    it.each([
      ['ready', null],
      ['failed', 'no match'],
    ] as const)('keeps %s when the event beat a pending response', async (status, message) => {
      const queryClient = createTestQueryClient({ mutations: true });
      mockCreateTrack.mockImplementation(() => {
        testAcquisition.trackStatus
          .getState()
          .patch(
            serverId,
            status === 'ready'
              ? { acquisitionStatus: 'ready', failureMessage: null }
              : { acquisitionStatus: 'failed', failureMessage: message ?? 'no match' },
          );
        return Promise.resolve(pendingResponse());
      });

      const { result } = renderHook(() => useSaveTrack(), { wrapper: createWrapper(queryClient) });
      await act(async () => {
        await result.current.mutateAsync(saveRequest());
      });

      expect(testAcquisition.trackStatus.getState().statuses[serverId]).toEqual({
        acquisitionStatus: status,
        failureMessage: message,
      });
    });
  });
});

describe('useTrackSave', () => {
  let wrapper: ReturnType<typeof createPortWrapper>;

  beforeEach(() => {
    wrapper = createPortWrapper(createTestQueryClient({ mutations: true }), {
      detail: { ...createMemoryDetailPort(), createTrack: (body) => mockCreateTrack(body) },
      acquisition: { retryAcquisition: (trackId) => mockRetryAcquisition(trackId) },
    });
  });

  function track(subtitle: string | null = 'Radiohead'): DiscoveryResult {
    return discoveryResultFactory.build({
      kind: 'track',
      title: 'Idioteque',
      subtitle,
      image_url: null,
      confidence: 'high',
      sources: [],
      extras: {},
    });
  }

  beforeEach(() => {
    mockCreateTrack.mockReset();
    mockRetryAcquisition.mockReset();
    testAcquisition.trackStatus.getState().reset();
  });

  describe('useTrackSave state derivation', () => {
    it('is disabled with no failure when the track has no known artist', () => {
      const { result } = renderHook(() => useTrackSave(track(null), null), { wrapper });

      expect(result.current.state).toBe('disabled');
      expect(result.current.failure).toBeNull();
    });

    it('is add for an unowned, unattempted track', () => {
      const { result } = renderHook(() => useTrackSave(track(), null), { wrapper });

      expect(result.current.state).toBe('add');
    });

    it('is ready for a track already in the library', () => {
      const owned = ownedTrack(asTrackId('server-1'), 'ready', null);
      const { result } = renderHook(() => useTrackSave(track(), owned), { wrapper });

      expect(result.current.state).toBe('ready');
    });

    it('is saving while an owned acquisition is pending', () => {
      const owned = ownedTrack(asTrackId('server-1'), 'pending', null);
      const { result } = renderHook(() => useTrackSave(track(), owned), { wrapper });

      expect(result.current.state).toBe('saving');
    });

    it('is failed, with the remembered reason, for a track the server previously failed', () => {
      const owned = ownedTrack(asTrackId('server-1'), 'failed', 'network error');
      const { result } = renderHook(() => useTrackSave(track(), owned), { wrapper });

      expect(result.current.state).toBe('failed');
      expect(result.current.failure).toEqual({
        copy: { title: "Couldn't save this track", body: 'network error' },
        isRetryable: true,
      });
    });

    it('is saving once onSave dispatches a create for an unowned track', async () => {
      mockCreateTrack.mockReturnValue(new Promise(() => undefined));
      const { result } = renderHook(() => useTrackSave(track(), null), { wrapper });

      act(() => {
        result.current.onSave();
      });

      await waitFor(() => expect(result.current.state).toBe('saving'));
    });

    it('is failed for a retryable create error, saving from add', async () => {
      mockCreateTrack.mockRejectedValue(new ApiError(SERVICE_UNAVAILABLE, '503 unavailable'));
      const { result } = renderHook(() => useTrackSave(track(), null), { wrapper });

      act(() => {
        result.current.onSave();
      });

      await waitFor(() => expect(result.current.state).toBe('failed'));
      expect(result.current.failure).toEqual({
        copy: {
          title: "Couldn't save this track",
          body: 'Something went wrong on our end. Please try again.',
        },
        isRetryable: true,
        trackId: expect.anything(),
      });
    });

    it('is rejected, with no retry offered, for a permanent create refusal', async () => {
      mockCreateTrack.mockRejectedValue(new ApiError(BAD_REQUEST, '400 duplicate_track'));
      const { result } = renderHook(() => useTrackSave(track(), null), { wrapper });

      act(() => {
        result.current.onSave();
      });

      await waitFor(() => expect(result.current.state).toBe('rejected'));
    });
  });

  describe('useTrackSave onSave', () => {
    it('does not call the retry or create endpoints when the state is disabled', () => {
      const { result } = renderHook(() => useTrackSave(track(null), null), { wrapper });

      act(() => {
        result.current.onSave();
      });

      expect(mockCreateTrack).not.toHaveBeenCalled();
      expect(mockRetryAcquisition).not.toHaveBeenCalled();
    });

    it('does not re-dispatch a create for a permanently rejected track', async () => {
      mockCreateTrack.mockRejectedValue(new ApiError(BAD_REQUEST, '400 duplicate_track'));
      const { result } = renderHook(() => useTrackSave(track(), null), { wrapper });

      act(() => {
        result.current.onSave();
      });
      await waitFor(() => expect(result.current.state).toBe('rejected'));
      mockCreateTrack.mockClear();

      act(() => {
        result.current.onSave();
      });

      expect(mockCreateTrack).not.toHaveBeenCalled();
    });

    it('hits the retry endpoint with the owned trackId, never a create, for a failed owned track', async () => {
      mockRetryAcquisition.mockResolvedValue(undefined);
      const trackId = asTrackId('server-1');
      const owned = ownedTrack(trackId, 'failed', 'network error');
      const { result } = renderHook(() => useTrackSave(track(), owned), { wrapper });

      act(() => {
        result.current.onSave();
      });

      await waitFor(() => expect(mockRetryAcquisition).toHaveBeenCalledWith(trackId));
      expect(mockCreateTrack).not.toHaveBeenCalled();
    });
  });

  function savedTrack(): TrackResponse {
    return trackResponseFactory.build({
      id: asTrackId('srv-idioteque'),
      title: 'Idioteque',
      artist: 'Radiohead',
      album: null,
      duration_seconds: null,
      added_at: '2024-01-01T00:00:00Z',
      acquisition_status: 'pending',
      artwork_url: null,
      failure_reason: null,
      year: null,
      genre: null,
      track_number: null,
      album_artist: null,
      isrc: null,
      audio_ref: null,
    });
  }

  describe('useTrackSave repeated saves', () => {
    it('dispatches one create when onSave is called again while the first is saving', async () => {
      mockCreateTrack.mockReturnValue(new Promise(() => undefined));
      const { result } = renderHook(() => useTrackSave(track(), null), { wrapper });

      act(() => {
        result.current.onSave();
      });
      await waitFor(() => expect(result.current.state).toBe('saving'));
      act(() => {
        result.current.onSave();
      });

      expect(mockCreateTrack).toHaveBeenCalledTimes(1);
    });

    it('dispatches a second create on retry after a retryable failure, and clears the failure', async () => {
      mockCreateTrack.mockRejectedValueOnce(new ApiError(SERVICE_UNAVAILABLE, '503 unavailable'));
      mockCreateTrack.mockResolvedValueOnce(savedTrack());
      const { result } = renderHook(() => useTrackSave(track(), null), { wrapper });

      act(() => {
        result.current.onSave();
      });
      await waitFor(() => expect(result.current.state).toBe('failed'));
      act(() => {
        result.current.onSave();
      });

      await waitFor(() => expect(mockCreateTrack).toHaveBeenCalledTimes(TWO_CALLS));
      await waitFor(() => expect(result.current.failure).toBeNull());
      expect(result.current.state).not.toBe('failed');
    });

    it('never dispatches when a track with no known artist is saved repeatedly', () => {
      const { result } = renderHook(() => useTrackSave(track(''), null), { wrapper });

      act(() => {
        result.current.onSave();
        result.current.onSave();
      });

      expect(result.current.state).toBe('disabled');
      expect(mockCreateTrack).not.toHaveBeenCalled();
    });
  });

  describe('useTrackSave double tap', () => {
    it('issues exactly one create for two taps in one act', async () => {
      mockCreateTrack.mockReturnValue(new Promise(() => undefined));
      const { result } = renderHook(() => useTrackSave(track(), null), { wrapper });

      act(() => {
        result.current.onSave();
        result.current.onSave();
      });

      await waitFor(() => expect(result.current.state).toBe('saving'));
      expect(mockCreateTrack).toHaveBeenCalledTimes(1);
    });

    it('calls retryAcquisition once for two taps on a failed owned track', async () => {
      mockRetryAcquisition.mockReturnValue(new Promise(() => undefined));
      const owned = ownedTrack(asTrackId('server-1'), 'failed', 'network error');
      const { result } = renderHook(() => useTrackSave(track(), owned), { wrapper });

      act(() => {
        result.current.onSave();
        result.current.onSave();
      });

      await waitFor(() => expect(mockRetryAcquisition).toHaveBeenCalledTimes(1));
    });

    it('re-arms after a double-tapped create fails', async () => {
      mockCreateTrack.mockRejectedValue(new ApiError(SERVICE_UNAVAILABLE, '503 unavailable'));
      const { result } = renderHook(() => useTrackSave(track(), null), { wrapper });

      act(() => {
        result.current.onSave();
        result.current.onSave();
      });
      await waitFor(() => expect(result.current.state).toBe('failed'));
      await act(async () => {
        await Promise.resolve();
      });
      act(() => {
        result.current.onSave();
        result.current.onSave();
      });

      await waitFor(() => expect(mockCreateTrack).toHaveBeenCalledTimes(TWO_CALLS));
      await act(async () => {
        await Promise.resolve();
      });
      expect(mockCreateTrack).toHaveBeenCalledTimes(TWO_CALLS);
    });

    it('retries again after a double-tapped retry fails', async () => {
      mockRetryAcquisition.mockRejectedValue(new ApiError(SERVICE_UNAVAILABLE, '503 unavailable'));
      const trackId = asTrackId('server-1');
      const owned = ownedTrack(trackId, 'failed', 'network error');
      const { result } = renderHook(() => useTrackSave(track(), owned), { wrapper });

      act(() => {
        result.current.onSave();
        result.current.onSave();
      });
      await waitFor(() => expect(mockRetryAcquisition).toHaveBeenCalledTimes(1));
      await waitFor(() => expect(result.current.state).toBe('failed'));
      await act(async () => {
        await Promise.resolve();
      });

      act(() => {
        result.current.onSave();
      });

      await waitFor(() => expect(mockRetryAcquisition).toHaveBeenCalledTimes(TWO_CALLS));
    });

    it('dispatches a create again after building the create request throws', async () => {
      mockCreateTrack.mockReturnValue(new Promise(() => undefined));
      let reads = 0;
      const unreadable = {
        ...track(),
        extras: {
          get duration(): number {
            if (reads++ === 0) throw new Error('bad request build');
            return 0;
          },
        },
      };
      const { result } = renderHook(() => useTrackSave(unreadable, null), { wrapper });

      expect(() => result.current.onSave()).toThrow('bad request build');
      act(() => {
        result.current.onSave();
      });

      await waitFor(() => expect(mockCreateTrack).toHaveBeenCalledTimes(1));
    });

    it('still retries when the server refuses the retry telemetry', async () => {
      mockRetryAcquisition.mockReturnValue(new Promise(() => undefined));
      __http.reply(EVENTS, { status: 500 });
      const owned = ownedTrack(asTrackId('server-1'), 'failed', 'network error');
      const { result } = renderHook(() => useTrackSave(track(), owned), { wrapper });

      act(() => {
        result.current.onSave();
      });

      await waitFor(() => expect(mockRetryAcquisition).toHaveBeenCalledTimes(1));
    });
  });

  describe('useTrackSave remembered failures', () => {
    it('is rejected after a remount when the stored failure was not retryable', () => {
      const owned = ownedTrack(asTrackId('server-1'), 'failed', 'bad request', false);
      const { result } = renderHook(() => useTrackSave(track(), owned), { wrapper });

      expect(result.current.state).toBe('rejected');
      expect(result.current.failure?.isRetryable).toBe(false);
    });

    it('is failed after a remount when the stored failure was retryable', () => {
      const owned = ownedTrack(asTrackId('server-1'), 'failed', 'unavailable');
      const { result } = renderHook(() => useTrackSave(track(), owned), { wrapper });

      expect(result.current.state).toBe('failed');
      expect(result.current.failure?.isRetryable).toBe(true);
    });

    it('keeps the retryable flag in the store when a retry is rejected', async () => {
      mockRetryAcquisition.mockRejectedValue(new ApiError(UNPROCESSABLE, '422 unprocessable'));
      const trackId = asTrackId('server-1');
      const owned = ownedTrack(trackId, 'failed', 'network error');
      const { result } = renderHook(() => useTrackSave(track(), owned), { wrapper });

      act(() => {
        result.current.onSave();
      });

      await waitFor(() =>
        expect(testAcquisition.trackStatus.getState().statuses[trackId]).toMatchObject({
          acquisitionStatus: 'failed',
          retryable: false,
        }),
      );
    });
  });
});
