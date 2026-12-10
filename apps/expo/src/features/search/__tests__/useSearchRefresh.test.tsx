import React from 'react';
import { recordedRequests } from '@testing/typedDoubles';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react-native';
import type { DiscoverySearchResponse } from '@shared/catalog';
import { useDiscoverSearch } from '@features/search/view/discover/useSearch';
import { useRefreshFromFirstPage } from '@features/search/view/useSearchRefresh';
import { TestDiscovery, memorySearchState } from '@features/search/__tests__/fakes';
import { httpDiscoverPort } from '@testing/test/api';
import { resultFixture } from '@features/search/__tests__/fixtures';
import { discoverySearchResponseFactory } from '@testing/factories';
import { signInTestUser } from '@testing/signInTestUser';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';
import { EVENT_ROUTES } from '@testing/eventRoutes';

const searchState = memorySearchState();
const { __http } = require('@testing/doubles/fetch.js');

const SEARCH = 'GET /v1/discovery/search';
const EVENTS = EVENT_ROUTES;

interface SentRequest {
  path: string;
  query: string;
}

const SECOND_PAGE_OFFSET = 3;
const TWO_PAGES_AND_A_RESTART = 3;
const RESTART_AND_ITS_RETRY = 4;

function searchRequests(): SentRequest[] {
  return recordedRequests<SentRequest>().filter(
    (request) => request.path === '/v1/discovery/search',
  );
}

function servePages(...pages: DiscoverySearchResponse[]): void {
  for (const page of pages) __http.replyOnce(SEARCH, { json: page });
}
let queryClient: QueryClient;

interface WrapperProps {
  children: React.ReactNode;
}

function wrapper({ children }: WrapperProps) {
  return (
    <QueryClientProvider client={queryClient}>
      <TestDiscovery discover={httpDiscoverPort} searchState={searchState}>
        {children}
      </TestDiscovery>
    </QueryClientProvider>
  );
}

function pageOf(offset: number, searchId: string, titles: string[]): DiscoverySearchResponse {
  return discoverySearchResponseFactory.build({
    query: 'q',
    query_norm: 'q',
    search_id: searchId,
    results: titles.map((title) => resultFixture({ title })),
    total: 9,
    offset,
    has_more: true,
  });
}

const RETRY_WINDOW_MS = 200;

beforeEach(async () => {
  jest.useFakeTimers();
  queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  recordLogs();
  await signInTestUser();
  __http.reply(EVENTS, { status: 204 });
});

afterEach(() => {
  queryClient.clear();
  jest.restoreAllMocks();
  jest.useRealTimers();
});

describe('held-slate expiry', () => {
  it('restarts from page 1 instead of stitching a fresh ranking onto old pages', async () => {
    servePages(
      pageOf(0, 'search-1', ['A1', 'A2', 'A3']),
      pageOf(SECOND_PAGE_OFFSET, 'search-2', ['B1', 'B2', 'B3']),
      pageOf(0, 'search-3', ['C1', 'C2', 'C3']),
    );
    const { result } = renderHook(() => useDiscoverSearch('q'), { wrapper });
    await waitFor(() =>
      expect(result.current.data?.results.map((r) => r.title)).toEqual(['A1', 'A2', 'A3']),
    );

    await act(async () => {
      await result.current.fetchNextPage();
    });

    await waitFor(() => expect(searchRequests()).toHaveLength(TWO_PAGES_AND_A_RESTART));
    await waitFor(() =>
      expect(result.current.data?.results.map((r) => r.title)).toEqual(['C1', 'C2', 'C3']),
    );

    const titles = result.current.data?.results.map((r) => r.title);
    expect(titles).toBeDefined();
    expect(new Set(titles).size).toBe(titles?.length);
    expect(titles).not.toEqual(expect.arrayContaining(['A1', 'B1']));
    expect(new URLSearchParams(searchRequests()[1]?.query).get('search_id')).toBe('search-1');
    expect(new URLSearchParams(searchRequests()[2]?.query).has('search_id')).toBe(false);
    expect(new URLSearchParams(searchRequests()[2]?.query).has('offset')).toBe(false);
  });
});

describe('held-slate expiry when the restart fails', () => {
  it('restarts once and keeps showing only the pages from the original search', async () => {
    servePages(
      pageOf(0, 'search-1', ['A1', 'A2', 'A3']),
      pageOf(SECOND_PAGE_OFFSET, 'search-2', ['B1', 'B2', 'B3']),
    );
    __http.reply(SEARCH, { status: 503, json: { detail: 'search unavailable' } });
    const { result } = renderHook(() => useDiscoverSearch('q'), { wrapper });
    await waitFor(() =>
      expect(result.current.data?.results.map((r) => r.title)).toEqual(['A1', 'A2', 'A3']),
    );

    await act(async () => {
      await result.current.fetchNextPage();
    });
    await waitFor(() => expect(result.current.refreshFailed).toBe(true));
    await act(async () => {
      await jest.advanceTimersByTimeAsync(RETRY_WINDOW_MS);
    });

    expect(searchRequests()).toHaveLength(RESTART_AND_ITS_RETRY);
    expect(result.current.data?.results.map((r) => r.title)).toEqual(['A1', 'A2', 'A3']);
  });
});

const queryKey = ['discovery', 'search', 'q', true];

function pagesOf(title: string) {
  return { pages: [{ results: [{ title }] }], pageParams: [{ offset: 0 }] };
}

describe('useRefreshFromFirstPage', () => {
  it('leaves no held slate when the refetch rejects', async () => {
    const queryClient = new QueryClient();
    queryClient.setQueryData(queryKey, pagesOf('old-row'));
    function localWrapper({ children }: WrapperProps) {
      return (
        <QueryClientProvider client={queryClient}>
          <TestDiscovery discover={httpDiscoverPort} searchState={searchState}>
            {children}
          </TestDiscovery>
        </QueryClientProvider>
      );
    }
    const refetch = jest.fn().mockRejectedValue(new Error('offline'));
    const { result } = renderHook(() => useRefreshFromFirstPage(queryKey, refetch), {
      wrapper: localWrapper,
    });

    await act(async () => {
      await result.current.refresh().catch(() => undefined);
    });

    expect(result.current.held).toBeUndefined();
  });
});
