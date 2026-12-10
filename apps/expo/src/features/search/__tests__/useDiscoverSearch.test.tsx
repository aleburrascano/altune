import React from 'react';
import { TestServices } from '@testing/test/services';
import { installFetch, instanceOrFail, parseJson, recordedRequests } from '@testing/typedDoubles';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react-native';

import { NetworkError, CORRELATION_HEADER } from '@shared/apiClient';
import { transientRetryOptions } from '@testing/transientRetryOptions';
import type { DiscoverySearchResponse } from '@shared/catalog';
import {
  MAX_SEARCH_OFFSET,
  MAX_SEARCH_PAGES,
  SEARCH_PAGE_SIZE,
} from '@features/search/core/searchPaging';
import { useDebouncedSearch } from '@features/search/view/useDebouncedSearch';
import { useDiscoverSearch } from '@features/search/view/discover/useSearch';
import { TestDiscovery, memorySearchState } from '@features/search/__tests__/fakes';
import { httpDiscoverPort } from '@testing/test/api';
import { resultFixture } from '@features/search/__tests__/fixtures';
import { discoverySearchResponseFactory } from '@testing/factories';
import { signInTestUser } from '@testing/signInTestUser';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';
import { EVENT_ROUTES, isEventPath } from '@testing/eventRoutes';

const searchState = memorySearchState();
const { __http, fakeFetch } = require('@testing/doubles/fetch.js');

const SEARCH = 'GET /v1/discovery/search';
const EVENTS = EVENT_ROUTES;
const TWO_REQUESTS = 2;
const LOADED_PAGE_COUNT = 3;

interface QueryProps {
  q: string;
}
const THIRD_PAGE_OFFSET = SEARCH_PAGE_SIZE + SEARCH_PAGE_SIZE;

interface SentRequest {
  path: string;
  query: string;
  headers: Record<string, string>;
}

function searchRequests(): SentRequest[] {
  return recordedRequests<SentRequest>().filter(
    (request) => request.path === '/v1/discovery/search',
  );
}

function paramsOf(request: SentRequest | undefined): URLSearchParams {
  return new URLSearchParams(request?.query);
}

function offsetOf(request: SentRequest | undefined): number {
  return Number(paramsOf(request).get('offset') ?? 0);
}

function savedFlags(): boolean[] {
  return searchRequests().map((request) => paramsOf(request).get('save_history') !== 'false');
}

function servePages(...pages: DiscoverySearchResponse[]): void {
  for (const page of pages) __http.replyOnce(SEARCH, { json: page });
}

function serveEndlessPages(count: number): void {
  servePages(...Array.from({ length: count }, (_, index) => endlessPage(index * SEARCH_PAGE_SIZE)));
}

function holdSearchesUntilReleased(): () => void {
  let release: (() => void) | undefined;
  const gate = new Promise<void>((resolve) => {
    release = resolve;
  });
  installFetch((url: string, init?: RequestInit) => gate.then(() => fakeFetch(url, init)));
  return function releaseSearches(): void {
    release?.();
  };
}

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

function endlessPage(offset: number): DiscoverySearchResponse {
  return discoverySearchResponseFactory.build({
    query: 'radiohead',
    query_norm: 'radiohead',
    search_id: 'search-1',
    results: Array.from({ length: SEARCH_PAGE_SIZE }, (_, index) =>
      resultFixture({ title: `result-${offset + index}` }),
    ),
    providers: [
      { provider: 'spotify', status: 'ok', result_count: SEARCH_PAGE_SIZE, latency_ms: 80 },
    ],
    total: 10_000,
    offset,
    has_more: true,
  });
}

type SearchHook = ReturnType<typeof useDiscoverSearch>;

interface SearchHookRef {
  current: SearchHook;
}

function resultCount(result: SearchHookRef) {
  return result.current.data?.results.length ?? 0;
}

async function fetchWhileOffered(result: SearchHookRef, rounds: number) {
  for (let round = 0; round < rounds && result.current.hasNextPage; round += 1) {
    const before = resultCount(result);
    await act(async () => {
      await result.current.fetchNextPage();
    });
    await waitFor(() => expect(resultCount(result)).toBeGreaterThan(before));
  }
}

async function renderWithFirstPage() {
  const rendered = renderHook(() => useDiscoverSearch('radiohead'), { wrapper });
  await waitFor(() => expect(resultCount(rendered.result)).toBe(SEARCH_PAGE_SIZE));
  await waitFor(() => expect(queryClient.isFetching()).toBe(0));
  return rendered;
}

beforeEach(async () => {
  queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  recordLogs();
  await signInTestUser();
  __http.reply(EVENTS, { status: 204 });
  serveEndlessPages(MAX_SEARCH_PAGES + 1);
});

afterEach(() => {
  queryClient.clear();
  global.fetch = fakeFetch;
  jest.restoreAllMocks();
});

describe('useDiscoverSearch merges its pages once and retains a bounded number of them', () => {
  it('returns the same merged results on a re-render that fetched nothing', async () => {
    const { result, rerender } = await renderWithFirstPage();
    const merged = result.current.data;

    rerender({});

    expect(result.current.data).toBe(merged);
    expect(result.current.data?.results).toBe(merged?.results);
  });

  it('returns a newly merged list once a page actually arrives', async () => {
    const { result } = await renderWithFirstPage();
    const firstPageOnly = result.current.data?.results;

    await fetchWhileOffered(result, 1);

    expect(result.current.data?.results).not.toBe(firstPageOnly);
    expect(result.current.data?.results).toHaveLength(SEARCH_PAGE_SIZE * TWO_REQUESTS);
  });

  it('stops fetching at the server offset ceiling however long the server says results run', async () => {
    const { result } = await renderWithFirstPage();
    const lastAllowedPage = MAX_SEARCH_OFFSET / SEARCH_PAGE_SIZE + 1;

    await fetchWhileOffered(result, MAX_SEARCH_PAGES + 1);

    expect(result.current.hasNextPage).toBe(false);
    expect(result.current.isFetchNextPageError).toBe(false);
    expect(searchRequests()).toHaveLength(lastAllowedPage);
    const offsets = searchRequests().map(offsetOf);
    expect(Math.max(...offsets)).toBe(MAX_SEARCH_OFFSET);
    expect(result.current.data?.results).toHaveLength(SEARCH_PAGE_SIZE * lastAllowedPage);
  });

  it('keeps the oldest page at the cap rather than dropping it', async () => {
    const { result } = await renderWithFirstPage();

    await fetchWhileOffered(result, MAX_SEARCH_PAGES + 1);

    expect(result.current.data?.results[0]?.title).toBe('result-0');
    expect(result.current.data?.offset).toBe(0);
  });
});

describe('useDiscoverSearch refresh', () => {
  function page(offset: number): DiscoverySearchResponse {
    return discoverySearchResponseFactory.build({
      query: 'radiohead',
      query_norm: 'radiohead',
      search_id: 'search-1',
      results: Array.from({ length: SEARCH_PAGE_SIZE }, (_, index) =>
        resultFixture({ title: `result-${offset + index}` }),
      ),
      providers: [
        { provider: 'spotify', status: 'ok', result_count: SEARCH_PAGE_SIZE, latency_ms: 80 },
      ],
      total: 10_000,
      offset,
      has_more: true,
    });
  }

  beforeEach(() => {
    __http.reset();
    servePages(page(0), page(SEARCH_PAGE_SIZE), page(THIRD_PAGE_OFFSET));
  });

  it('reports isRefreshing during a refetch of loaded data and refetches only page 1', async () => {
    const { result } = renderHook(() => useDiscoverSearch('radiohead'), { wrapper });
    for (let loaded = 1; loaded <= LOADED_PAGE_COUNT; loaded += 1) {
      await waitFor(() =>
        expect(result.current.data?.results.length).toBe(SEARCH_PAGE_SIZE * loaded),
      );
      await waitFor(() => expect(queryClient.isFetching()).toBe(0));
      if (loaded < LOADED_PAGE_COUNT) {
        await act(async () => {
          await result.current.fetchNextPage();
        });
      }
    }
    expect(result.current.isRefreshing).toBe(false);

    const sentBefore = searchRequests().length;
    __http.reply(SEARCH, { json: page(0) });
    const release = holdSearchesUntilReleased();
    act(() => {
      result.current.refetch();
    });
    await waitFor(() => expect(result.current.isRefreshing).toBe(true));
    await act(async () => {
      release();
    });
    await waitFor(() => expect(result.current.isRefreshing).toBe(false));

    const refreshRequests = searchRequests().slice(sentBefore);
    expect(refreshRequests).toHaveLength(1);
    expect(offsetOf(refreshRequests[0])).toBe(0);
    expect(result.current.data?.results).toHaveLength(SEARCH_PAGE_SIZE);
  });
});

describe('held-slate paging', () => {
  function page(offset: number, searchId: string): DiscoverySearchResponse {
    return discoverySearchResponseFactory.build({
      query: 'q',
      query_norm: 'q',
      search_id: searchId,
      results: Array.from({ length: SEARCH_PAGE_SIZE }, () => resultFixture()),
      total: 100,
      offset,
      has_more: true,
    });
  }

  beforeEach(() => {
    __http.reset();
  });

  it('sends page 1 search_id on the page 2 request, not a fresh search', async () => {
    servePages(page(0, 'search-1'), page(SEARCH_PAGE_SIZE, 'search-1'));
    const { result } = renderHook(() => useDiscoverSearch('q'), { wrapper });
    await waitFor(() => expect(result.current.data?.search_id).toEqual(expect.any(String)));

    await act(async () => {
      await result.current.fetchNextPage();
    });

    await waitFor(() => expect(searchRequests()).toHaveLength(TWO_REQUESTS));
    expect(offsetOf(searchRequests()[1])).toBe(SEARCH_PAGE_SIZE);
    expect(paramsOf(searchRequests()[1]).get('search_id')).toBe('search-1');
    await waitFor(() =>
      expect(result.current.data?.results).toHaveLength(SEARCH_PAGE_SIZE + SEARCH_PAGE_SIZE),
    );
  });

  it('sends no search_id on the first page', async () => {
    servePages(page(0, 'search-1'));
    const { result } = renderHook(() => useDiscoverSearch('q'), { wrapper });
    await waitFor(() => expect(result.current.data?.search_id).toEqual(expect.any(String)));

    expect(searchRequests()).toHaveLength(1);
    expect(paramsOf(searchRequests()[0]).has('search_id')).toBe(false);
  });
});

describe('held slate belongs to its query', () => {
  function pageFor(title: string, searchId: string): DiscoverySearchResponse {
    return {
      ...endlessPage(0),
      search_id: searchId,
      results: [resultFixture({ title })],
      has_more: false,
    };
  }

  async function startSlowRefresh() {
    __http.reset();
    servePages(pageFor('old-row', 'old-search'));
    const rendered = renderHook(({ q }: QueryProps) => useDiscoverSearch(q), {
      wrapper,
      initialProps: { q: 'old' },
    });
    await waitFor(() => expect(resultCount(rendered.result)).toBe(1));
    await waitFor(() => expect(queryClient.isFetching()).toBe(0));
    __http.hang(SEARCH);
    act(() => {
      rendered.result.current.refetch();
    });
    await waitFor(() => expect(rendered.result.current.isRefreshing).toBe(true));
    return rendered;
  }

  it('shows the old rows only as marked previous results once a new query commits mid-refresh', async () => {
    const { result, rerender } = await startSlowRefresh();

    rerender({ q: 'new' });

    expect(result.current.isShowingPrevious).toBe(true);
    expect(result.current.hasNextPage).toBe(false);
  });
});

describe('next page failure', () => {
  function page(offset: number): DiscoverySearchResponse {
    return discoverySearchResponseFactory.build({
      query: 'q',
      query_norm: 'q',
      search_id: 's',
      results: Array.from({ length: SEARCH_PAGE_SIZE }, () => resultFixture()),
      total: 100,
      offset,
      has_more: true,
    });
  }

  beforeEach(() => {
    __http.reset();
  });

  it('flags a rejected page 2 while keeping page 1', async () => {
    servePages(page(0));
    __http.reply(SEARCH, { status: 502, json: { detail: 'bad gateway' } });
    const { result } = renderHook(() => useDiscoverSearch('q'), { wrapper });
    await waitFor(() => expect(result.current.data?.search_id).toEqual(expect.any(String)));
    await act(async () => {
      await result.current.fetchNextPage();
    });
    await waitFor(() => expect(result.current.isFetchNextPageError).toBe(true));
    expect(result.current.data?.results).toHaveLength(SEARCH_PAGE_SIZE);
  });
});

describe('discover query failures emit a search_failed telemetry event tagged with its source', () => {
  function failureEvents() {
    return recordedRequests<{ path: string; body: string }>()
      .filter((request) => isEventPath(request.path))
      .map((request) =>
        parseJson<{ type: string; payload?: Record<string, unknown> }>(request.body),
      )
      .filter((event) => event.type === 'search_failed');
  }

  beforeEach(() => {
    __http.reset();
    __http.reply(SEARCH, { status: 503, json: { detail: 'unavailable' } });
    __http.reply(EVENTS, { status: 204 });
  });

  it('a failed search fires search_failed with source search and the HTTP status', async () => {
    const { result } = renderHook(() => useDiscoverSearch('radiohead'), { wrapper });

    await waitFor(() => expect(result.current.error).not.toBeNull());
    await waitFor(() => expect(failureEvents()).toHaveLength(1));

    expect(failureEvents()[0]).toEqual({
      type: 'search_failed',
      payload: {
        source: 'search',
        status: 503,
        correlationId: expect.any(String),
        session_id: expect.any(String),
      },
    });
  });

  it("a failed search reports the request's correlation id, so the event matches the server log", async () => {
    const { result } = renderHook(() => useDiscoverSearch('radiohead'), { wrapper });

    await waitFor(() => expect(result.current.error).not.toBeNull());
    await waitFor(() => expect(failureEvents()).toHaveLength(1));

    const failedRequest = searchRequests().at(-1);
    expect(failedRequest?.headers[CORRELATION_HEADER]).toEqual(expect.any(String));
    expect(failureEvents()[0]?.payload).toEqual({
      source: 'search',
      status: 503,
      correlationId: failedRequest?.headers[CORRELATION_HEADER],
      session_id: expect.any(String),
    });
  });
});

describe('a search backend that never answers reaches the error state quickly', () => {
  const HUNG_BACKEND_BUDGET_MS = 40_000;

  beforeEach(() => {
    jest.useFakeTimers();
    queryClient = new QueryClient({
      defaultOptions: { queries: { ...transientRetryOptions }, mutations: { retry: false } },
    });
    __http.reset();
    __http.hang(SEARCH);
  });

  afterEach(() => {
    queryClient.clear();
    jest.useRealTimers();
  });

  it('sets error once a single retry of a timed-out request has failed', async () => {
    const { result } = renderHook(() => useDiscoverSearch('ab'), { wrapper });

    await act(async () => {
      await jest.advanceTimersByTimeAsync(HUNG_BACKEND_BUDGET_MS);
    });

    expect(result.current.error).toBeInstanceOf(NetworkError);
    expect(instanceOrFail(result.current.error, NetworkError).failure).toBe('timeout');
    expect(searchRequests()).toHaveLength(TWO_REQUESTS);
  });
});

describe('useDiscoverSearch history saving', () => {
  function singlePage(): DiscoverySearchResponse {
    return discoverySearchResponseFactory.build({
      query: 'radiohead',
      query_norm: 'radiohead',
      search_id: 'search-1',
      results: [resultFixture()],
    });
  }

  beforeEach(() => {
    __http.reset();
  });

  it('never asks the search endpoint to save history, on load, refresh or retry', async () => {
    queryClient = new QueryClient({
      defaultOptions: { queries: { retryDelay: 0 }, mutations: { retry: false } },
    });
    __http.replyOnce(SEARCH, { status: 503, json: { detail: 'unavailable' } });
    __http.reply(SEARCH, { json: singlePage() });
    const { result } = renderHook(() => useDiscoverSearch('radiohead'), { wrapper });
    await waitFor(() => expect(result.current.data?.search_id).toEqual(expect.any(String)));

    await act(async () => {
      await result.current.refetch();
    });

    expect(savedFlags()).toEqual([false, false, false]);
  });
});

describe('useDiscoverSearch retries only what the shared classifier calls transient', () => {
  beforeEach(() => {
    queryClient = new QueryClient({
      defaultOptions: { queries: { retryDelay: 0 }, mutations: { retry: false } },
    });
    __http.reset();
  });

  it('does not re-send a search the server rejected with a 400', async () => {
    __http.reply(SEARCH, { status: 400, json: { detail: 'bad query' } });
    const { result } = renderHook(() => useDiscoverSearch('radiohead'), { wrapper });

    await waitFor(() => expect(result.current.error).not.toBeNull());
    await waitFor(() => expect(queryClient.isFetching()).toBe(0));

    expect(searchRequests()).toHaveLength(1);
  });

  it('retries a 503 once, then surfaces the error', async () => {
    __http.reply(SEARCH, { status: 503, json: { detail: 'unavailable' } });
    const { result } = renderHook(() => useDiscoverSearch('radiohead'), { wrapper });

    await waitFor(() => expect(result.current.error).not.toBeNull());

    expect(searchRequests()).toHaveLength(TWO_REQUESTS);
  });
});

describe('re-typing the submitted query does not re-send the search', () => {
  const DEBOUNCE_MS = 300;

  function useSearchScreen() {
    const search = useDebouncedSearch({ debounceMs: DEBOUNCE_MS });
    const results = useDiscoverSearch(search.committedQuery);
    return { search, results };
  }

  function page(): DiscoverySearchResponse {
    return { ...endlessPage(0), results: [resultFixture()], has_more: false };
  }

  async function flush(ms: number): Promise<void> {
    await act(async () => {
      await jest.advanceTimersByTimeAsync(ms);
    });
  }

  beforeEach(() => {
    jest.useFakeTimers();
    searchState.set('', '');
    __http.reset();
    __http.reply(SEARCH, { json: page() });
  });

  afterEach(() => {
    queryClient.clear();
    jest.useRealTimers();
  });

  it('sends one search when "ab" is submitted and then typed again', async () => {
    const { result } = renderHook(useSearchScreen, { wrapper });
    act(() => result.current.search.onChangeText('ab'));
    act(() => result.current.search.onSubmit());
    await flush(0);

    act(() => result.current.search.onChangeText('ab'));
    await flush(DEBOUNCE_MS);

    expect(savedFlags()).toEqual([false]);
    expect(result.current.results.isLoading).toBe(false);
  });
});
