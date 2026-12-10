import React from 'react';
import { TestServices } from '@testing/test/services';
import { parseJson, recordedRequests } from '@testing/typedDoubles';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react-native';
import type { DiscoverySearchResponse } from '@shared/catalog';
import { useDiscoverLogic } from '@features/search/view/discover/useLogic';
import { TestDiscovery, memorySearchState } from '@features/search/__tests__/fakes';
import { httpDiscoverPort } from '@testing/test/api';
import { resultFixture } from '@features/search/__tests__/fixtures';
import { discoverySearchResponseFactory } from '@testing/factories';
import { signInTestUser } from '@testing/signInTestUser';
import { discoverEnv, type TestEnv } from '@features/search/__tests__/discoverEnv';
import { EVENT_ROUTES, isEventPath } from '@testing/eventRoutes';

const searchState = memorySearchState();
const { __http } = require('@testing/doubles/fetch.js');

let fake: TestEnv;

const SEARCH = 'GET /v1/discovery/search';
const SUGGEST = 'GET /v1/discovery/suggest';
const HISTORY_LIST = 'GET /v1/discovery/search-history';
const EVENTS = EVENT_ROUTES;

let queryClient: QueryClient;

interface WrapperProps {
  children: React.ReactNode;
}

function wrapper({ children }: WrapperProps) {
  return (
    <TestServices>
      <QueryClientProvider client={queryClient}>
        <TestDiscovery discover={httpDiscoverPort} searchState={searchState}>
          {children}
        </TestDiscovery>
      </QueryClientProvider>
    </TestServices>
  );
}

function searchResponse(partial: boolean): DiscoverySearchResponse {
  return discoverySearchResponseFactory.build({
    query: 'radiohead',
    query_norm: 'radiohead',
    search_id: 'search-1',
    results: [resultFixture()],
    providers: [
      { provider: 'spotify', status: 'ok', result_count: 1, latency_ms: 80 },
      { provider: 'deezer', status: partial ? 'timeout' : 'ok', result_count: 0, latency_ms: 3000 },
    ],
    partial,
  });
}

interface RecordedRequest {
  path: string;
  body: string;
}

interface RecordedEvent {
  type: string;
}

function degradedEvents(): RecordedEvent[] {
  return recordedRequests<RecordedRequest>()
    .filter((request) => isEventPath(request.path))
    .map((request) => parseJson<RecordedEvent>(request.body))
    .filter((event) => event.type === 'search_degraded');
}

beforeEach(async () => {
  fake = discoverEnv();
  queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  await signInTestUser();
  __http.reply(SUGGEST, { json: { suggestions: [] } });
  __http.reply(HISTORY_LIST, { json: { items: [] } });
  __http.reply(EVENTS, { status: 204 });
  searchState.set('radiohead', 'radiohead');
});

afterEach(() => {
  __http.reset();
  queryClient.clear();
  searchState.set('', '');
});

describe('useDiscoverLogic surfaces a partial (degraded) search to the UI and telemetry', () => {
  it('marks a partial response incomplete and records one search_degraded event', async () => {
    __http.reply(SEARCH, { json: searchResponse(true) });

    const { result, rerender } = renderHook(() => useDiscoverLogic(fake.env), { wrapper });

    await waitFor(() => expect(result.current.results.view).toBe('results'));
    expect(result.current.results.resultsIncomplete).toBe(true);
    await waitFor(() => expect(degradedEvents()).toHaveLength(1));
    expect(degradedEvents()[0]).toEqual({
      type: 'search_degraded',
      search_id: 'search-1',
      payload: {
        session_id: expect.any(String),
        result_count: 1,
        degraded_providers: [{ provider: 'deezer', status: 'timeout' }],
      },
    });

    rerender({});
    await waitFor(() => expect(queryClient.isFetching()).toBe(0));
    expect(degradedEvents()).toHaveLength(1);
  });

  it('reports a provider that only degrades on the second page', async () => {
    const healthyFirstPage = { ...searchResponse(false), has_more: true };
    const degradedSecondPage = { ...searchResponse(true), offset: 1 };
    __http.replyOnce(SEARCH, { json: healthyFirstPage });
    __http.reply(SEARCH, { json: degradedSecondPage });

    const { result } = renderHook(() => useDiscoverLogic(fake.env), { wrapper });

    await waitFor(() => expect(result.current.results.view).toBe('results'));
    expect(degradedEvents()).toHaveLength(0);

    act(() => {
      result.current.pagination.onEndReached();
    });

    await waitFor(() => expect(result.current.results.resultsIncomplete).toBe(true));
    await waitFor(() => expect(degradedEvents()).toHaveLength(1));
    expect(degradedEvents()[0]).toEqual({
      type: 'search_degraded',
      search_id: 'search-1',
      payload: {
        session_id: expect.any(String),
        result_count: 2,
        degraded_providers: [{ provider: 'deezer', status: 'timeout' }],
      },
    });
  });

  it('leaves a healthy response complete and records no search_degraded event', async () => {
    __http.reply(SEARCH, { json: searchResponse(false) });

    const { result } = renderHook(() => useDiscoverLogic(fake.env), { wrapper });

    await waitFor(() => expect(result.current.results.view).toBe('results'));
    await waitFor(() => expect(queryClient.isFetching()).toBe(0));
    expect(result.current.results.resultsIncomplete).toBe(false);
    expect(degradedEvents()).toHaveLength(0);
  });
});
