import { asyncView, type AsyncView, countLabel } from '@shared/ui';
import type { DiscoverySearchResponse } from '@shared/catalog';

export type DiscoverView = 'loading' | 'empty-no-query' | 'results' | 'zero-results' | 'full-error';

export interface SearchCorrection {
  corrected: string;
  original: string;
}

export interface DiscoverHookState {
  query: string;
  isLoading: boolean;
  data: DiscoverySearchResponse | undefined;
  error: Error | null;
}

const DISCOVER_VIEW_FOR_ASYNC_VIEW: Record<AsyncView, DiscoverView> = {
  loading: 'loading',
  error: 'full-error',
  empty: 'zero-results',
  ready: 'results',
};

function asyncViewForState(state: DiscoverHookState): AsyncView {
  return asyncView({
    isLoading: state.isLoading && state.data === undefined,
    isError: state.error != null && state.data === undefined,
    isEmpty: state.data?.results.length === 0,
  });
}

export function viewForState(state: DiscoverHookState): DiscoverView {
  if (!state.query.trim()) return 'empty-no-query';
  return DISCOVER_VIEW_FOR_ASYNC_VIEW[asyncViewForState(state)];
}

const ASYNC_VIEW_FOR_DISCOVER_VIEW: Record<DiscoverView, AsyncView> = {
  loading: 'loading',
  'full-error': 'error',
  'empty-no-query': 'empty',
  results: 'ready',
  'zero-results': 'ready',
};

export function asyncViewForDiscoverView(view: DiscoverView): AsyncView {
  return ASYNC_VIEW_FOR_DISCOVER_VIEW[view];
}

export function resultsIncompleteForState(state: DiscoverHookState): boolean {
  const view = viewForState(state);
  return (view === 'results' || view === 'zero-results') && state.data?.partial === true;
}

export function correctionForResponse(
  response: DiscoverySearchResponse | undefined,
): SearchCorrection | null {
  const corrected = response?.corrected_query;
  const original = response?.original_query;
  if (corrected === undefined || corrected === '' || original === undefined || original === '') {
    return null;
  }
  return { corrected, original };
}

function resultsAnnouncement(view: DiscoverView, resultCount: number, suffix: string): string {
  if (view === 'zero-results') return `No matches${suffix}`;
  if (view === 'results') return `${resultCount} ${countLabel(resultCount, 'result')}${suffix}`;
  return '';
}

const INCOMPLETE_SUFFIX = '. Some results may be missing';

export type ResultsCompleteness = 'complete' | 'incomplete';

export function searchAnnouncement(
  view: DiscoverView,
  resultCount: number,
  completeness: ResultsCompleteness = 'complete',
): string {
  if (view === 'full-error') return 'Search failed';
  const suffix = completeness === 'incomplete' ? INCOMPLETE_SUFFIX : '';
  return resultsAnnouncement(view, resultCount, suffix);
}
