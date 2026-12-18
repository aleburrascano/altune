import { searchResultsOptions } from '@features/search/core/queries';
import type { SearchPage } from '@features/search/core/resultPage';
import type { SearchView } from '@features/search/core/searchView';
import { viewOf } from '@features/search/core/searchView';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import {
  useNextPageEvents,
  useReportDegradedSearch,
  useReportQueryFailure,
} from '@features/search/view/useDiscoverySignals';
import { strings } from '@generated/strings';
import { failureKindOf } from '@shared/failure';
import { failureReason } from '@shared/ui';
import { useInfiniteQuery } from '@tanstack/react-query';

const NO_PAGES: readonly SearchPage[] = [];

export interface NextPage {
  readonly offered: boolean;
  readonly fetching: boolean;
  readonly failure: string | null;
  readonly label: string;
  readonly load: () => void;
}

export interface SearchPages {
  readonly pages: readonly SearchPage[];
  readonly first: SearchPage | undefined;
  readonly view: SearchView;
  readonly error: unknown;
  readonly retry: () => void;
  readonly next: NextPage;
}

type NextPageState = 'ready' | 'fetching' | 'failed';

function loadMoreLabel(state: NextPageState): string {
  switch (state) {
    case 'fetching':
      return strings.search.loadMore.loading.status;
    case 'failed':
      return strings.search.loadMore.retry.action;
    case 'ready':
      return strings.library.loadMore.action;
  }
}

interface NextPageQuery {
  readonly isFetchingNextPage: boolean;
  readonly isFetchNextPageError: boolean;
}

function nextPageStateOf(query: NextPageQuery): NextPageState {
  if (query.isFetchingNextPage) return 'fetching';
  return query.isFetchNextPageError ? 'failed' : 'ready';
}

export function useSearchPages(query: string): SearchPages {
  const { search } = useSearchPorts();
  const results = useInfiniteQuery(searchResultsOptions(search, query));
  const pages = results.data?.pages ?? NO_PAGES;
  const first = pages[0];
  const scrolled = useNextPageEvents(pages.length, first?.searchId ?? null);
  useReportQueryFailure(results.error, 'search');
  const view = viewOf({
    query,
    pending: results.isPending,
    failed: results.isError,
    pages: results.data?.pages,
  });
  useReportDegradedSearch(view === 'results' || view === 'empty' ? first : undefined);
  const failed = results.isFetchNextPageError;
  return {
    pages,
    first,
    view,
    error: results.error,
    retry: () => {
      void results.refetch();
    },
    next: {
      offered: results.hasNextPage || failed,
      fetching: results.isFetchingNextPage,
      failure: failed
        ? strings.search.load.failed({ reason: failureReason(failureKindOf(results.error)) })
        : null,
      label: loadMoreLabel(nextPageStateOf(results)),
      load: () => {
        scrolled.begin();
        void results.fetchNextPage();
      },
    },
  };
}
