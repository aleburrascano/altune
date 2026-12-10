import { QueryClient } from '@tanstack/react-query';
import type { WireSchemas } from '@shared/wire';
import { parseJson, recordedRequests } from '@testing/typedDoubles';
import { act, renderHook, waitFor } from '@testing-library/react-native';

import { useImpressionLogger } from '@features/search/view/useImpressionLogger';
import { resultFixture } from '@features/search/__tests__/fixtures';
import { discoverySearchResponseFactory } from '@testing/factories';
import { makeWrapper } from '@testing/makeWrapper';
import { signInTestUser } from '@testing/signInTestUser';

import type { ViewToken } from 'react-native';
import type { DiscoverySearchResponse } from '@shared/catalog';
import { flushPromises } from '@testing/flushPromises';
import { EVENT_ROUTES, isEventPath } from '@testing/eventRoutes';

const { __http } = require('@testing/doubles/fetch.js');

const EVENTS = EVENT_ROUTES;
const TWO_EVENTS = 2;
const HALFWAY_PERCENT = 50;

interface RecordedRequest {
  path: string;
  body: string;
}

type RecordedEvent = Pick<WireSchemas['DiscoveryEventRequest'], 'search_id'> & {
  type: string;
  payload: Record<string, unknown>;
};

function sentEvents(): RecordedEvent[] {
  return recordedRequests<RecordedRequest>()
    .filter((request) => isEventPath(request.path))
    .map((request) => parseJson<RecordedEvent>(request.body));
}

async function settle(): Promise<void> {
  await act(async () => {
    await flushPromises();
  });
}

let queryClient: QueryClient;
let wrapper: ReturnType<typeof makeWrapper>;

function responseFixture(
  overrides: Partial<DiscoverySearchResponse> = {},
): DiscoverySearchResponse {
  const defaults = discoverySearchResponseFactory.build({
    query: 'radiohead',
    query_norm: 'radiohead',
    search_id: 'search-1',
    results: [resultFixture()],
  });
  return { ...defaults, ...overrides };
}

const visible: ViewToken[] = [{ item: {}, key: 'k', index: 0, isViewable: true }];

beforeEach(async () => {
  queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  wrapper = makeWrapper(queryClient);
  await signInTestUser();
  __http.reply(EVENTS, { status: 204 });
});

afterEach(() => {
  __http.reset();
  queryClient.clear();
});

describe('useImpressionLogger emits a results_shown event once per search', () => {
  it('reports an item viewable only once it crosses the halfway visibility threshold', async () => {
    const { result } = renderHook(() => useImpressionLogger(responseFixture()), { wrapper });

    expect(result.current.viewabilityConfig.itemVisiblePercentThreshold).toBe(HALFWAY_PERCENT);
  });

  it('records the shown results with the search identity and projected rows', async () => {
    const { result } = renderHook(() => useImpressionLogger(responseFixture()), { wrapper });

    act(() => result.current.onViewableItemsChanged({ viewableItems: visible }));

    await waitFor(() => expect(sentEvents()).toHaveLength(1));
    expect(sentEvents()[0]).toEqual({
      type: 'results_shown',
      search_id: 'search-1',
      payload: {
        session_id: expect.any(String),
        results: [
          { result_signature: 'sig', position: 0, provider: 'spotify', confidence: 'high' },
        ],
      },
    });
  });

  it('does not emit twice for the same search when items become viewable again', async () => {
    const { result } = renderHook(() => useImpressionLogger(responseFixture()), { wrapper });

    act(() => result.current.onViewableItemsChanged({ viewableItems: visible }));
    act(() => result.current.onViewableItemsChanged({ viewableItems: visible }));

    await waitFor(() => expect(sentEvents()).toHaveLength(1));
    await settle();
    expect(sentEvents()).toHaveLength(1);
  });

  it('emits again once a new search produces a different search id', async () => {
    const { result, rerender } = renderHook(
      (props: DiscoverySearchResponse) => useImpressionLogger(props),
      { initialProps: responseFixture({ search_id: 'search-1' }), wrapper },
    );

    act(() => result.current.onViewableItemsChanged({ viewableItems: visible }));
    rerender(responseFixture({ search_id: 'search-2' }));
    act(() => result.current.onViewableItemsChanged({ viewableItems: visible }));

    await waitFor(() => expect(sentEvents()).toHaveLength(TWO_EVENTS));
  });

  it('does not emit when there is no search id', async () => {
    const { result } = renderHook(
      () => useImpressionLogger(responseFixture({ search_id: undefined })),
      { wrapper },
    );

    act(() => result.current.onViewableItemsChanged({ viewableItems: visible }));

    await settle();
    expect(sentEvents()).toEqual([]);
  });

  it('does not emit when nothing is viewable', async () => {
    const { result } = renderHook(() => useImpressionLogger(responseFixture()), { wrapper });

    act(() => result.current.onViewableItemsChanged({ viewableItems: [] }));

    await settle();
    expect(sentEvents()).toEqual([]);
  });

  it('does not emit when there are no results to report', async () => {
    const { result } = renderHook(
      () => useImpressionLogger(responseFixture({ results: [], total: 0 })),
      { wrapper },
    );

    act(() => result.current.onViewableItemsChanged({ viewableItems: visible }));

    await settle();
    expect(sentEvents()).toEqual([]);
  });

  it('does nothing when there is no search data at all', async () => {
    const { result } = renderHook(() => useImpressionLogger(undefined), { wrapper });

    act(() => result.current.onViewableItemsChanged({ viewableItems: visible }));

    await settle();
    expect(sentEvents()).toEqual([]);
  });
});
