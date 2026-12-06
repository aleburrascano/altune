import { TestServices } from '@testing/testServices';
import { parseJson, recordedRequests, unvalidatedTrackId } from '@testing/typedDoubles';
import { TestPlaybackPorts } from '@testing/fakes/playback/TestPlaybackPorts';
import { failureFromWire } from '@testing/fakes/download/inMemoryAcquisitionPort';
import { testLibraryAcquisition, testAcquisition } from '@testing/fakes/download/testAcquisition';
import { TestAcquisitionProvider } from '@testing/fakes/download/TestAcquisitionProvider';
import { act, fireEvent, render, renderHook, screen, waitFor } from '@testing-library/react-native';
import {
  type TrackResponse,
  type ListTracksResponse,
  type PlaylistDetailResponse,
  asTrackId,
  type TrackId,
} from '@shared/catalog';
import { trackResponseFactory } from '@testing/factories';
import { useReacquireTrack, useRetryAcquisition } from '@features/library/view/useRetryAcquisition';
import { TracksList } from '@features/library/view/TracksList';
import { toTrackRow } from '@features/library/core/libraryRows';
import { LibraryProvider } from '@features/library/view/LibraryProvider';
import {
  setup,
  track,
  playlist,
  PLAYLIST_KEY,
  deferred,
  libraryOf,
  signOutThenLoadUserB,
  userBLibrary,
  page,
  TRACKS_KEY,
  pagedIds,
} from '@features/library/__tests__/trackMutationFixtures';
import { createMemoryLibraryPort } from '@testing/fakes/library/inMemoryLibraryPort';
import {
  ApiError,
  HTTP_SERVER_ERROR_STATUS,
  HTTP_UNAUTHORIZED,
  NetworkError,
  RETRY_TAIL,
} from '@shared/failure';
import { testOffline, libraryPinned } from '@testing/fakes/offline/testOffline';
import type { ReactNode } from 'react';
import { QueryClientProvider, type InfiniteData } from '@tanstack/react-query';
import type { LibraryPort } from '@features/library/ports/ports';
import { signInTestUser } from '@testing/signInTestUser';
import { warmUpFirstRender } from '@testing/warmUpFirstRender';
import { flushPromises } from '@testing/flushPromises';
import { EVENT_ROUTES, isEventPath } from '@testing/eventRoutes';
import { libraryPlaylists } from '@testing/fakes/mobile/playlistBridges';

const { pinnedStore } = testOffline;

const NOT_FOUND_STATUS = 404;
const CONFLICT_STATUS = 409;
const FORBIDDEN_STATUS = 403;
const GONE_STATUS = 410;
const SERVICE_UNAVAILABLE_STATUS = 503;
const SIGN_IN_ATTEMPTS = 2;

interface FailedTracksListProps {
  readonly tracks: TrackResponse[];
}

interface WrapperProps {
  readonly children: ReactNode;
}

const { __http } = require('@testing/doubles/fetch.js');

const TELEMETRY_ROUTE = EVENT_ROUTES;
const HTTP_ACCEPTED = 202;

describe('useOneRunPerTrack', () => {
  const mockRetryAcquisition = jest.fn<Promise<void>, [TrackId]>();

  const mockReacquireTrack = jest.fn<Promise<void>, [TrackId]>();

  const ports = {
    library: { reacquireTrack: mockReacquireTrack },
    acquisition: { retryAcquisition: mockRetryAcquisition },
  };

  function failedTrack(id: string): TrackResponse {
    return trackResponseFactory.build({
      id: asTrackId(id),
      title: `Track ${id}`,
      artist: 'An Artist',
      album: null,
      duration_seconds: 180,
      added_at: '2026-01-01T00:00:00Z',
      acquisition_status: 'failed',
      artwork_url: null,
      failure_reason: 'no_source',
      failure_message: 'No source found',
      year: null,
      genre: null,
      track_number: null,
      album_artist: null,
      isrc: null,
    });
  }

  function FailedTracksList({ tracks }: FailedTracksListProps) {
    const retry = useRetryAcquisition();
    return (
      <TracksList
        tracks={tracks.map(toTrackRow)}
        emptyLabel=""
        refresh={{ refreshing: false, onRefresh: jest.fn() }}
        onPlay={jest.fn()}
        onPress={jest.fn()}
        onMore={jest.fn()}
        onRetry={(trackId) => retry.mutate(trackId)}
        isRetrying={retry.isInFlight}
        isPlaying={() => false}
      />
    );
  }

  warmUpFirstRender(async () => {
    const { wrapper } = setup(ports);
    render(<FailedTracksList tracks={[failedTrack('warm-up')]} />, { wrapper });
    await screen.findByTestId('library-row-retry-warm-up');
  });

  function retryButton(id: string) {
    return screen.queryByTestId(`library-row-retry-${id}`);
  }

  function retriedIds(): TrackId[] {
    return mockRetryAcquisition.mock.calls.map(([id]) => id);
  }

  function tapRetry(id: string): void {
    const button = retryButton(id);
    if (button === null) return;
    fireEvent.press(button);
  }

  async function rowsCatchUp(): Promise<void> {
    await act(async () => {
      await flushPromises();
    });
  }

  beforeEach(() => {
    mockRetryAcquisition.mockReset();
    mockReacquireTrack.mockReset();
    mockRetryAcquisition.mockReturnValue(new Promise(() => undefined));
    mockReacquireTrack.mockReturnValue(new Promise(() => undefined));
  });

  describe('retry acquisition — a row in flight does not speak for the others', () => {
    it('sends no second retry for a track whose first retry is still in flight', async () => {
      const { wrapper } = setup(ports);
      render(<FailedTracksList tracks={[failedTrack('a'), failedTrack('b')]} />, { wrapper });

      tapRetry('a');
      tapRetry('b');
      await rowsCatchUp();
      tapRetry('a');
      await rowsCatchUp();

      expect(retriedIds()).toEqual(['a', 'b']);
    });

    it('keeps both tapped rows showing their own retry in progress', async () => {
      const { wrapper } = setup(ports);
      render(<FailedTracksList tracks={[failedTrack('a'), failedTrack('b')]} />, { wrapper });

      tapRetry('a');
      tapRetry('b');

      await waitFor(() => {
        expect(screen.getByTestId('library-row-retrying-a')).toBeTruthy();
        expect(screen.getByTestId('library-row-retrying-b')).toBeTruthy();
      });
    });

    it('offers retry again on the row whose request landed, and only on that row', async () => {
      const { wrapper } = setup(ports);
      let firstRetryLands!: () => void;
      mockRetryAcquisition.mockImplementationOnce(
        () => new Promise((resolve) => (firstRetryLands = () => resolve())),
      );
      render(<FailedTracksList tracks={[failedTrack('a'), failedTrack('b')]} />, { wrapper });

      tapRetry('a');
      tapRetry('b');
      await rowsCatchUp();
      firstRetryLands();

      await waitFor(() => expect(retryButton('a')).not.toBeNull());
      expect(retryButton('b')).toBeNull();
    });
  });

  describe('track mutations — one run per track id, whatever the taps do', () => {
    it('starts one retry per id when several taps land before any row re-renders', async () => {
      const { wrapper } = setup(ports);
      const { result } = renderHook(() => useRetryAcquisition(), { wrapper });

      act(() => {
        result.current.mutate(asTrackId('a'));
        result.current.mutate(asTrackId('a'));
        result.current.mutate(asTrackId('b'));
      });
      await rowsCatchUp();

      expect(retriedIds()).toEqual(['a', 'b']);
    });

    it('reports every re-acquiring track as in flight, not just the last one started', async () => {
      const { wrapper } = setup(ports);
      const { result } = renderHook(() => useReacquireTrack(), { wrapper });

      act(() => {
        result.current.mutate(asTrackId('a'));
        result.current.mutate(asTrackId('b'));
      });

      await waitFor(() => expect(result.current.isInFlight(asTrackId('a'))).toBe(true));
      expect(result.current.isInFlight(asTrackId('b'))).toBe(true);
      expect(result.current.isInFlight(asTrackId('c'))).toBe(false);
    });
  });
});

describe('useReacquireTrack', () => {
  const mockDeleteTrack = jest.fn<Promise<void>, [TrackId, AbortSignal?]>();

  const mockRetryAcquisition = jest.fn<Promise<void>, [TrackId]>();

  const mockReacquireTrack = jest.fn<Promise<void>, [TrackId]>();

  const warn = jest.fn<void, [string, Record<string, unknown>]>();

  const ports = {
    library: {
      deleteTrack: mockDeleteTrack,
      reacquireTrack: mockReacquireTrack,
      warn,
    },
    acquisition: { retryAcquisition: mockRetryAcquisition },
  };

  beforeEach(() => {
    mockDeleteTrack.mockReset();
    mockRetryAcquisition.mockReset();
    mockReacquireTrack.mockReset();
    testAcquisition.trackStatus.getState().reset();
    pinnedStore.setState({ entries: {}, queue: [], isWorking: false });
    warn.mockReset();
  });

  describe('useReacquireTrack — a started re-acquisition is a whole pending state', () => {
    it('drops any failure text instead of patching the status alone (#933)', async () => {
      const { queryClient, wrapper } = setup(ports);
      queryClient.setQueryData(
        PLAYLIST_KEY,
        playlist([
          track('t1', {
            acquisition_status: 'failed',
            failure_reason: 'no source',
            failure_message: 'No source found',
          }),
        ]),
      );
      mockReacquireTrack.mockResolvedValue(undefined);

      const { result } = renderHook(() => useReacquireTrack(), { wrapper });
      act(() => result.current.mutate(asTrackId('t1')));
      await waitFor(() => expect(result.current.isSuccess).toBe(true));

      expect(
        queryClient.getQueryData<PlaylistDetailResponse>(PLAYLIST_KEY)!.tracks[0],
      ).toMatchObject({
        acquisition_status: 'pending',
        failure_reason: null,
        failure_message: null,
      });
    });
  });

  describe('useReacquireTrack — failure diagnostics and copy', () => {
    it('logs the failure with the track id and endpoint, and alerts with the shared tail', async () => {
      const { queryClient, wrapper, dialogs } = setup(ports);
      queryClient.setQueryData(PLAYLIST_KEY, playlist([track('t1')]));
      const error = new ApiError(CONFLICT_STATUS, 'conflict');
      mockReacquireTrack.mockRejectedValue(error);

      const { result } = renderHook(() => useReacquireTrack(), { wrapper });
      act(() => result.current.mutate(asTrackId('t1')));
      await waitFor(() => expect(result.current.isError).toBe(true));

      expect(warn).toHaveBeenCalledWith('[library] re-acquire track failed', {
        trackId: 't1',
        endpoint: 'POST /v1/tracks/t1/reacquire',
        status: 409,
        failure: 'unknown',
      });
      expect(dialogs.shown()).toEqual([
        [
          'Re-acquire failed',
          `Could not start a re-acquisition. Your current audio is unchanged. ${RETRY_TAIL}`,
        ],
      ]);
      expect(
        queryClient.getQueryData<PlaylistDetailResponse>(PLAYLIST_KEY)!.tracks[0]!
          .acquisition_status,
      ).toBe('ready');
    });
  });

  describe('track mutation hooks — respond to the failure class, not one generic path', () => {
    const vanished = ['Track not found', 'This track is no longer in your library.'] as const;

    it('a re-acquire refused for auth asks to sign in; one answered 410 drops the track', async () => {
      const { queryClient, wrapper, dialogs } = setup(ports);
      queryClient.setQueryData(PLAYLIST_KEY, playlist([track('t1'), track('t2')]));
      mockReacquireTrack.mockRejectedValueOnce(new ApiError(FORBIDDEN_STATUS, 'forbidden'));
      mockReacquireTrack.mockRejectedValueOnce(new ApiError(GONE_STATUS, 'gone'));

      const { result } = renderHook(() => useReacquireTrack(), { wrapper });
      for (let attempt = 1; attempt <= SIGN_IN_ATTEMPTS; attempt++) {
        act(() => result.current.mutate(asTrackId('t1')));
        await waitFor(() => {
          expect(dialogs.alerts).toHaveLength(attempt);
          expect(result.current.isInFlight(asTrackId('t1'))).toBe(false);
        });
      }

      const detail = queryClient.getQueryData<PlaylistDetailResponse>(PLAYLIST_KEY)!;
      expect(detail.tracks.map((t) => t.id)).toEqual(['t2']);
      expect(dialogs.shown()).toEqual([
        [
          'Re-acquire failed',
          'Could not start a re-acquisition. Your current audio is unchanged. Sign in again, then retry.',
        ],
        vanished,
      ]);
    });
  });

  describe('track mutations that settle after sign-out leave the next user untouched (#2729)', () => {
    it("useReacquireTrack: a re-acquire answering after sign-out does not mark user B's track pending", async () => {
      const { queryClient, wrapper } = setup(ports);
      const request = deferred();
      mockReacquireTrack.mockReturnValue(request.promise);
      const { result } = renderHook(() => useReacquireTrack(), { wrapper });
      act(() => result.current.mutate(asTrackId('a1')));
      await waitFor(() => expect(mockReacquireTrack).toHaveBeenCalledWith(asTrackId('a1')));

      signOutThenLoadUserB(queryClient, [track('a1'), track('b1')]);
      await act(async () => request.resolve());
      await waitFor(() => expect(result.current.isSuccess).toBe(true));

      expect(userBLibrary(queryClient)).toEqual(libraryOf([track('a1'), track('b1')]));
    });

    it("useReacquireTrack: a not-found answer after sign-out drops nothing from user B's library and does not alert", async () => {
      const { queryClient, wrapper, dialogs } = setup(ports);
      const request = deferred();
      mockReacquireTrack.mockReturnValue(request.promise);
      const { result } = renderHook(() => useReacquireTrack(), { wrapper });
      act(() => result.current.mutate(asTrackId('a1')));
      await waitFor(() => expect(mockReacquireTrack).toHaveBeenCalledWith(asTrackId('a1')));

      signOutThenLoadUserB(queryClient, [track('a1'), track('b1')]);
      await act(async () => request.reject(new ApiError(NOT_FOUND_STATUS, 'not found')));
      await waitFor(() => expect(result.current.isError).toBe(true));

      expect(userBLibrary(queryClient)).toEqual(libraryOf([track('a1'), track('b1')]));
      expect(dialogs.alerts).toEqual([]);
    });
  });

  describe('useReacquireTrack — a re-acquire that never reaches the API (#3027)', () => {
    it('asks to try again, not to sign in, and leaves the track as it was', async () => {
      const { queryClient, wrapper, dialogs } = setup(ports);
      queryClient.setQueryData(PLAYLIST_KEY, playlist([track('t1')]));
      mockReacquireTrack.mockRejectedValue(new NetworkError('transport', 'offline'));

      const { result } = renderHook(() => useReacquireTrack(), { wrapper });
      act(() => result.current.mutate(asTrackId('t1')));
      await waitFor(() => expect(result.current.isError).toBe(true));

      expect(dialogs.shown()).toEqual([
        [
          'Re-acquire failed',
          'Could not start a re-acquisition. Your current audio is unchanged. Please try again.',
        ],
      ]);
      expect(
        queryClient.getQueryData<PlaylistDetailResponse>(PLAYLIST_KEY)!.tracks[0]!
          .acquisition_status,
      ).toBe('ready');
    });
  });

  describe('useReacquireTrack — re-acquires through the library port it is given (#1132)', () => {
    function portWrapper(queryClient: ReturnType<typeof setup>['queryClient'], port: LibraryPort) {
      return function Wrapper({ children }: WrapperProps) {
        return (
          <TestServices>
            <QueryClientProvider client={queryClient}>
              <TestAcquisitionProvider>
                <TestPlaybackPorts>
                  <LibraryProvider
                    acquisition={testLibraryAcquisition}
                    playlists={libraryPlaylists()}
                    offline={libraryPinned}
                    port={port}
                  >
                    {children}
                  </LibraryProvider>
                </TestPlaybackPorts>
              </TestAcquisitionProvider>
            </QueryClientProvider>
          </TestServices>
        );
      };
    }

    it('asks the provided port to re-acquire, marks the track pending and never calls the HTTP client', async () => {
      const { queryClient } = setup(ports);
      const memory = createMemoryLibraryPort({ tracks: [track('t1')] });
      const asked: string[] = [];
      const port: LibraryPort = {
        ...memory,
        reacquireTrack: (id) => {
          asked.push(id);
          return memory.reacquireTrack(id);
        },
      };
      queryClient.setQueryData(
        PLAYLIST_KEY,
        playlist([track('t1', { acquisition_status: 'failed' })]),
      );

      const { result } = renderHook(() => useReacquireTrack(), {
        wrapper: portWrapper(queryClient, port),
      });
      act(() => result.current.mutate(asTrackId('t1')));
      await waitFor(() => expect(result.current.isSuccess).toBe(true));

      expect(asked).toEqual(['t1']);
      expect(
        queryClient.getQueryData<PlaylistDetailResponse>(PLAYLIST_KEY)!.tracks[0]!
          .acquisition_status,
      ).toBe('pending');
      expect(mockReacquireTrack).not.toHaveBeenCalled();
    });

    it('alerts and leaves the track as it was when the port refuses the re-acquire', async () => {
      const { queryClient, dialogs } = setup(ports);
      const port: LibraryPort = {
        ...createMemoryLibraryPort({ tracks: [track('t1')], showFailure: dialogs.showFailure }),
        reacquireTrack: () => Promise.reject(new ApiError(CONFLICT_STATUS, 'conflict')),
      };
      queryClient.setQueryData(PLAYLIST_KEY, playlist([track('t1')]));

      const { result } = renderHook(() => useReacquireTrack(), {
        wrapper: portWrapper(queryClient, port),
      });
      act(() => result.current.mutate(asTrackId('t1')));
      await waitFor(() => expect(result.current.isError).toBe(true));

      expect(dialogs.shown()).toEqual([
        [
          'Re-acquire failed',
          `Could not start a re-acquisition. Your current audio is unchanged. ${RETRY_TAIL}`,
        ],
      ]);
      expect(
        queryClient.getQueryData<PlaylistDetailResponse>(PLAYLIST_KEY)!.tracks[0]!
          .acquisition_status,
      ).toBe('ready');
      expect(mockReacquireTrack).not.toHaveBeenCalled();
    });
  });
});

describe('useRetryAcquisition', () => {
  const mockDeleteTrack = jest.fn<Promise<void>, [TrackId, AbortSignal?]>();

  const mockRetryAcquisition = jest.fn<Promise<void>, [TrackId]>();

  const mockReacquireTrack = jest.fn<Promise<void>, [TrackId]>();

  const warn = jest.fn<void, [string, Record<string, unknown>]>();

  const ports = {
    library: {
      deleteTrack: mockDeleteTrack,
      reacquireTrack: mockReacquireTrack,
      warn,
    },
    acquisition: { retryAcquisition: mockRetryAcquisition },
  };

  function payloadsFor(action: string): Record<string, unknown>[] {
    return recordedRequests<{ path: string; body: string }>()
      .filter((request) => isEventPath(request.path))
      .map((request) => {
        const { payload } = parseJson<{ payload: Record<string, unknown> }>(request.body);
        delete payload['session_id'];
        return payload;
      })
      .filter((payload) => payload['action'] === action);
  }

  beforeEach(() => {
    mockDeleteTrack.mockReset();
    mockRetryAcquisition.mockReset();
    mockReacquireTrack.mockReset();
    testAcquisition.trackStatus.getState().reset();
    pinnedStore.setState({ entries: {}, queue: [], isWorking: false });
    warn.mockReset();
  });

  describe('useRetryAcquisition — a failed retry does not strand the track in fake pending', () => {
    it('restores the prior failed status and failure reason in every cache', async () => {
      const { queryClient, wrapper } = setup(ports);
      const failed = track('t1', { acquisition_status: 'failed', failure_reason: 'no source' });
      queryClient.setQueryData(TRACKS_KEY, { pages: [page([failed])], pageParams: [0] });
      queryClient.setQueryData(PLAYLIST_KEY, playlist([failed]));
      let reject!: (e: Error) => void;
      mockRetryAcquisition.mockReturnValue(new Promise((_, r) => (reject = r)));

      const { result } = renderHook(() => useRetryAcquisition(), { wrapper });
      act(() => result.current.mutate(asTrackId('t1')));

      await waitFor(() =>
        expect(
          queryClient.getQueryData<PlaylistDetailResponse>(PLAYLIST_KEY)!.tracks[0]!
            .acquisition_status,
        ).toBe('pending'),
      );
      await act(async () => reject(new ApiError(SERVICE_UNAVAILABLE_STATUS, 'unavailable')));
      await waitFor(() => expect(result.current.isError).toBe(true));

      const detail = queryClient.getQueryData<PlaylistDetailResponse>(PLAYLIST_KEY)!.tracks[0]!;
      expect(detail.acquisition_status).toBe('failed');
      expect(detail.failure_reason).toBe('no source');
      const paged = queryClient.getQueryData<InfiniteData<ListTracksResponse>>(TRACKS_KEY)!;
      expect(paged.pages[0]!.items[0]!.acquisition_status).toBe('failed');
      expect(paged.pages[0]!.items[0]!.failure_reason).toBe('no source');
    });

    it('clears the failure text while pending and restores all of it on rollback (#933)', async () => {
      const { queryClient, wrapper } = setup(ports);
      const failed = track('t1', {
        acquisition_status: 'failed',
        failure_reason: 'no source',
        failure_message: 'No source found',
      });
      queryClient.setQueryData(PLAYLIST_KEY, playlist([failed]));
      let reject!: (e: Error) => void;
      mockRetryAcquisition.mockReturnValue(new Promise((_, r) => (reject = r)));
      function cached() {
        return queryClient.getQueryData<PlaylistDetailResponse>(PLAYLIST_KEY)!.tracks[0]!;
      }

      const { result } = renderHook(() => useRetryAcquisition(), { wrapper });
      act(() => result.current.mutate(asTrackId('t1')));
      await waitFor(() => expect(cached().acquisition_status).toBe('pending'));
      expect(cached().failure_reason).toBeNull();
      expect(cached().failure_message).toBeNull();

      await act(async () => reject(new ApiError(SERVICE_UNAVAILABLE_STATUS, 'unavailable')));
      await waitFor(() => expect(result.current.isError).toBe(true));

      expect(cached()).toMatchObject({
        acquisition_status: 'failed',
        failure_reason: 'no source',
        failure_message: 'No source found',
      });
    });

    it('does not overwrite a status a server event already moved past pending', async () => {
      const { queryClient, wrapper } = setup(ports);
      queryClient.setQueryData(
        PLAYLIST_KEY,
        playlist([track('t1', { acquisition_status: 'failed' })]),
      );
      let reject!: (e: Error) => void;
      mockRetryAcquisition.mockReturnValue(new Promise((_, r) => (reject = r)));

      const { result } = renderHook(() => useRetryAcquisition(), { wrapper });
      act(() => result.current.mutate(asTrackId('t1')));
      await waitFor(() => expect(mockRetryAcquisition).toHaveBeenCalledTimes(1));
      queryClient.setQueryData(
        PLAYLIST_KEY,
        playlist([track('t1', { acquisition_status: 'ready' })]),
      );
      await act(async () => reject(new Error('boom')));
      await waitFor(() => expect(result.current.isError).toBe(true));

      expect(
        queryClient.getQueryData<PlaylistDetailResponse>(PLAYLIST_KEY)!.tracks[0]!
          .acquisition_status,
      ).toBe('ready');
    });

    it('logs the failure with the track id and endpoint, and alerts with the shared tail', async () => {
      const { wrapper, dialogs } = setup(ports);
      const error = new ApiError(HTTP_SERVER_ERROR_STATUS, 'internal');
      mockRetryAcquisition.mockRejectedValue(failureFromWire(error));

      const { result } = renderHook(() => useRetryAcquisition(), { wrapper });
      act(() => result.current.mutate(asTrackId('t1')));
      await waitFor(() => expect(result.current.isError).toBe(true));

      expect(warn).toHaveBeenCalledWith('[library] retry acquisition failed', {
        trackId: 't1',
        endpoint: 'POST /v1/tracks/t1/retry',
        status: 500,
        failure: 'server',
      });
      expect(dialogs.shown()).toEqual([
        ['Retry failed', `Could not restart acquisition. ${RETRY_TAIL}`],
      ]);
    });
  });

  describe('track mutation hooks — respond to the failure class, not one generic path', () => {
    const vanished = ['Track not found', 'This track is no longer in your library.'] as const;

    it('a retry answered 404 drops the vanished track instead of restoring it as failed', async () => {
      const { queryClient, wrapper, dialogs } = setup(ports);
      queryClient.setQueryData(TRACKS_KEY, {
        pages: [page([track('t1', { acquisition_status: 'failed' }), track('t2')])],
        pageParams: [0],
      });
      testAcquisition.trackStatus
        .getState()
        .patch(asTrackId('t1'), { acquisitionStatus: 'failed', failureMessage: 'no source' });
      mockRetryAcquisition.mockRejectedValue(
        failureFromWire(new ApiError(NOT_FOUND_STATUS, 'not found')),
      );

      const { result } = renderHook(() => useRetryAcquisition(), { wrapper });
      act(() => result.current.mutate(asTrackId('t1')));
      await waitFor(() => expect(result.current.isError).toBe(true));

      expect(pagedIds(queryClient)).toEqual(['t2']);
      expect(testAcquisition.trackStatus.getState().statuses['t1']).toBeUndefined();
      expect(dialogs.shown()).toEqual([vanished]);
    });

    it('a retry refused for auth asks to sign in instead of a plain retry', async () => {
      const { wrapper, dialogs } = setup(ports);
      mockRetryAcquisition.mockRejectedValue(
        failureFromWire(new ApiError(HTTP_UNAUTHORIZED, 'unauthorized')),
      );

      const { result } = renderHook(() => useRetryAcquisition(), { wrapper });
      act(() => result.current.mutate(asTrackId('t1')));
      await waitFor(() => expect(result.current.isError).toBe(true));

      expect(dialogs.shown()).toEqual([
        ['Retry failed', 'Could not restart acquisition. Sign in again, then retry.'],
      ]);
    });
  });

  describe('track mutations that settle after sign-out leave the next user untouched (#2729)', () => {
    it("useRetryAcquisition: a retry failing after sign-out rolls nothing back into user B's cache and does not alert", async () => {
      const { queryClient, wrapper, dialogs } = setup(ports);
      queryClient.setQueryData(
        TRACKS_KEY,
        libraryOf([track('a1', { acquisition_status: 'failed' })]),
      );
      const request = deferred();
      mockRetryAcquisition.mockReturnValue(request.promise);
      const { result } = renderHook(() => useRetryAcquisition(), { wrapper });
      act(() => result.current.mutate(asTrackId('a1')));
      await waitFor(() => expect(mockRetryAcquisition).toHaveBeenCalledTimes(1));

      const userBTracks = [track('a1', { acquisition_status: 'pending' }), track('b1')];
      signOutThenLoadUserB(queryClient, userBTracks);
      await act(async () => request.reject(new ApiError(HTTP_SERVER_ERROR_STATUS, 'internal')));
      await waitFor(() => expect(result.current.isError).toBe(true));

      expect(userBLibrary(queryClient)).toEqual(libraryOf(userBTracks));
      expect(dialogs.alerts).toEqual([]);
    });
  });

  describe('useRetryAcquisition — retry_tapped and retry_request telemetry', () => {
    beforeEach(async () => {
      await signInTestUser();
      __http.reply(TELEMETRY_ROUTE, { status: HTTP_ACCEPTED });
    });

    it('records retry_tapped with the given entry point, then a sent and succeeded retry_request', async () => {
      const { wrapper } = setup(ports);
      mockRetryAcquisition.mockResolvedValue(undefined);
      const { result } = renderHook(() => useRetryAcquisition('playlist'), { wrapper });

      act(() => result.current.mutate(asTrackId('a')));
      await waitFor(() => expect(result.current.isSuccess).toBe(true));

      await waitFor(() =>
        expect(payloadsFor('retry_tapped')).toEqual([
          { track_id: 'a', action: 'retry_tapped', entry_point: 'playlist' },
        ]),
      );
      await waitFor(() =>
        expect(payloadsFor('retry_request')).toEqual([
          { track_id: 'a', action: 'retry_request', entry_point: 'playlist', outcome: 'sent' },
          {
            track_id: 'a',
            action: 'retry_request',
            entry_point: 'playlist',
            outcome: 'succeeded',
          },
        ]),
      );
    });

    it('has no entry point in the payload when none is given', async () => {
      const { wrapper } = setup(ports);
      mockRetryAcquisition.mockResolvedValue(undefined);
      const { result } = renderHook(() => useRetryAcquisition(), { wrapper });

      act(() => result.current.mutate(asTrackId('a')));
      await waitFor(() => expect(result.current.isSuccess).toBe(true));

      await waitFor(() =>
        expect(payloadsFor('retry_tapped')).toEqual([{ track_id: 'a', action: 'retry_tapped' }]),
      );
    });

    it('records a failed retry_request with the status once the request rejects', async () => {
      const { wrapper } = setup(ports);
      mockRetryAcquisition.mockRejectedValue(
        failureFromWire(new ApiError(HTTP_SERVER_ERROR_STATUS, 'internal')),
      );
      const { result } = renderHook(() => useRetryAcquisition('featuring'), { wrapper });

      act(() => result.current.mutate(asTrackId('a')));
      await waitFor(() => expect(result.current.isError).toBe(true));

      await waitFor(() =>
        expect(payloadsFor('retry_request')).toEqual([
          { track_id: 'a', action: 'retry_request', entry_point: 'featuring', outcome: 'sent' },
          {
            track_id: 'a',
            action: 'retry_request',
            entry_point: 'featuring',
            outcome: 'failed',
            status: 500,
          },
        ]),
      );
    });

    it('records a skipped retry_request for a second tap while the first is still in flight', async () => {
      const { wrapper } = setup(ports);
      mockRetryAcquisition.mockReturnValue(new Promise(() => undefined));
      const { result } = renderHook(() => useRetryAcquisition('library_row'), { wrapper });

      act(() => result.current.mutate(asTrackId('a')));
      await waitFor(() => expect(result.current.isInFlight(asTrackId('a'))).toBe(true));
      act(() => result.current.mutate(asTrackId('a')));

      expect(mockRetryAcquisition).toHaveBeenCalledTimes(1);
      await waitFor(() =>
        expect(payloadsFor('retry_request')).toEqual([
          {
            track_id: 'a',
            action: 'retry_request',
            entry_point: 'library_row',
            outcome: 'sent',
          },
          {
            track_id: 'a',
            action: 'retry_request',
            entry_point: 'library_row',
            outcome: 'skipped',
            reason: 'already_running',
          },
        ]),
      );
    });

    it('records a skipped retry_request for an unsafe id without ever sending the request', async () => {
      const { wrapper } = setup(ports);
      const { result } = renderHook(() => useRetryAcquisition('playlist'), { wrapper });
      const unsafeId = unvalidatedTrackId('../etc/passwd');

      act(() => result.current.mutate(unsafeId));

      expect(mockRetryAcquisition).not.toHaveBeenCalled();
      await waitFor(() =>
        expect(payloadsFor('retry_request')).toEqual([
          {
            track_id: unsafeId,
            action: 'retry_request',
            entry_point: 'playlist',
            outcome: 'skipped',
            reason: 'unsafe_id',
          },
        ]),
      );
    });
  });
});
