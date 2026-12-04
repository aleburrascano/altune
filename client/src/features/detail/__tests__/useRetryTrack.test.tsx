import { testAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import { parseJson, recordedRequests } from '@testing/typedDoubles';
import { act, renderHook, waitFor } from '@testing-library/react-native';
import { asTrackId } from '@shared/catalog';
import { runSignOutCleanups } from '@testing/testServices';

import { useRetryTrack } from '@features/detail/view/useRetryTrack';
import {
  createMemoryDetailPort,
  type RecordingDetailPort,
} from '@testing/fakes/detail/inMemoryDetailPort';
import { createPortWrapper, createTestQueryClient, signInTestUser } from '@testing/queryHarness';
import { isEventPath } from '@testing/eventRoutes';

const { __http } = require('@testing/doubles/fetch.js');

interface PostedEvent {
  type: string;
  payload: Record<string, unknown>;
}

function postedEvents(): PostedEvent[] {
  return recordedRequests<{ method: string; path: string; body: string }>()
    .filter((request) => request.method === 'POST' && isEventPath(request.path))
    .map((request) => parseJson<PostedEvent>(request.body));
}

const mockRetryAcquisition = jest.fn<Promise<void>, [unknown]>();

let wrapper: ReturnType<typeof createPortWrapper>;
let detail: RecordingDetailPort;

beforeEach(() => {
  detail = createMemoryDetailPort();
  wrapper = createPortWrapper(createTestQueryClient({ mutations: true }), {
    detail,
    acquisition: { retryAcquisition: (trackId) => mockRetryAcquisition(trackId) },
  });
});

const RETRY_EVENT_COUNT = 3;
const TRACK_ID = asTrackId('server-1');

beforeEach(async () => {
  await signInTestUser();
  __http.replyAll({ status: 204 });
  mockRetryAcquisition.mockReset();
  testAcquisition.trackStatus.getState().reset();
});

describe('useRetryTrack', () => {
  it('posts to the retry endpoint with the given trackId, never a create', async () => {
    mockRetryAcquisition.mockResolvedValue(undefined);
    const { result } = renderHook(() => useRetryTrack('detail'), { wrapper });

    await act(async () => {
      result.current.mutate(TRACK_ID);
    });

    expect(mockRetryAcquisition).toHaveBeenCalledWith(TRACK_ID);
  });

  it('marks the track pending immediately, before the retry settles', () => {
    mockRetryAcquisition.mockReturnValue(new Promise(() => undefined));
    const { result } = renderHook(() => useRetryTrack('detail'), { wrapper });

    act(() => {
      result.current.mutate(TRACK_ID);
    });

    expect(testAcquisition.trackStatus.getState().statuses[TRACK_ID]).toEqual({
      acquisitionStatus: 'pending',
      failureMessage: null,
    });
  });

  it('marks the track failed again, with the new reason, when the retry itself fails', async () => {
    mockRetryAcquisition.mockRejectedValue(new Error('502 bad gateway'));
    const { result } = renderHook(() => useRetryTrack('detail'), { wrapper });

    await act(async () => {
      result.current.mutate(TRACK_ID);
      await waitFor(() => expect(result.current.isPending).toBe(false));
    });

    expect(testAcquisition.trackStatus.getState().statuses[TRACK_ID]).toEqual({
      acquisitionStatus: 'failed',
      failureMessage: '502 bad gateway',
      retryable: false,
    });
    expect(detail.warnings).toEqual([
      ['[detail] retry track failed', { trackId: TRACK_ID, error: '502 bad gateway' }],
    ]);
  });

  it('writes nothing to the status store when the retry fails after a sign-out', async () => {
    let rejectRetry!: (e: Error) => void;
    mockRetryAcquisition.mockReturnValue(
      new Promise<void>((_, reject) => {
        rejectRetry = reject;
      }),
    );
    const { result } = renderHook(() => useRetryTrack('detail'), { wrapper });

    act(() => {
      result.current.mutate(TRACK_ID);
    });
    await waitFor(() => expect(mockRetryAcquisition).toHaveBeenCalled());
    runSignOutCleanups();
    await act(async () => rejectRetry(new Error('502 bad gateway')));
    await waitFor(() => expect(result.current.isPending).toBe(false));

    expect(testAcquisition.trackStatus.getState().statuses[TRACK_ID]).toBeUndefined();
  });

  it('records the tap, the sent request and its success, all tagged with the entry point', async () => {
    mockRetryAcquisition.mockResolvedValue(undefined);
    const { result } = renderHook(() => useRetryTrack('detail'), { wrapper });

    await act(async () => {
      result.current.mutate(TRACK_ID);
    });
    await waitFor(() => expect(result.current.isPending).toBe(false));

    await waitFor(() => expect(postedEvents().length).toBeGreaterThanOrEqual(RETRY_EVENT_COUNT));
    const retryEvents = postedEvents()
      .map(({ payload: { session_id: _sessionId, ...payload } }) => payload)
      .filter(
        (payload) => payload.action !== 'status_changed' && payload.entry_point !== undefined,
      );
    expect(retryEvents).toEqual([
      { track_id: TRACK_ID, action: 'retry_tapped', entry_point: 'detail' },
      { track_id: TRACK_ID, action: 'retry_request', entry_point: 'detail', outcome: 'sent' },
      { track_id: TRACK_ID, action: 'retry_request', entry_point: 'detail', outcome: 'succeeded' },
    ]);
  });

  it('records a failed retry_request when the retry itself fails', async () => {
    mockRetryAcquisition.mockRejectedValue(new Error('network down'));
    const { result } = renderHook(() => useRetryTrack('album_row'), { wrapper });

    await act(async () => {
      result.current.mutate(TRACK_ID);
    });
    await waitFor(() => expect(result.current.isPending).toBe(false));

    await waitFor(() =>
      expect(postedEvents()).toContainEqual({
        type: 'acquisition_ui',
        event_id: expect.any(String),
        client_occurred_at: expect.any(String),
        payload: {
          track_id: TRACK_ID,
          action: 'retry_request',
          entry_point: 'album_row',
          outcome: 'failed',
          session_id: expect.any(String),
        },
      }),
    );
    expect(detail.warnings).toEqual([
      ['[detail] retry track failed', { trackId: TRACK_ID, error: 'network down' }],
    ]);
  });
});
