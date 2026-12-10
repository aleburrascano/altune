import { type Dispatch, type SetStateAction } from 'react';

import { useDebouncedSearch } from '@features/search/view/useDebouncedSearch';
import { useDiscoverSearch } from '@features/search/view/useDiscoverSearch';
import { useUnreleasedSearch } from '@features/search/view/useUnreleasedSearch';
import { isSearchableQuery, normalizeQuery } from '@features/search/core/searchPaging';
import {
  SEARCH_DEBOUNCE_MS,
  useAutocompleteSuggestions,
  useSuggestionVisibility,
  visibleSuggestions,
} from '@features/search/view/useSuggestions';
import {
  useImpressionLogger,
  type ImpressionHandlers,
} from '@features/search/view/useImpressionLogger';
import {
  useDiscoverClearSearchHistory,
  useRecordSearchHistory,
  useSearchHistory,
} from '@features/search/view/useSearchHistory';
import { useResultsFilter } from '@features/search/view/useResultsFilter';
import type { DiscoverEnv } from '@features/search/view/screenEnv';
import { useResultTap } from '@features/search/view/useResultTap';
import { toUnreleasedHit, type UnreleasedHitModel } from '@features/search/view/unreleasedRows';
import { useDegradedSearchTelemetry } from '@features/search/view/useDegradedSearchTelemetry';
import {
  correctionForResponse,
  resultsIncompleteForState,
  viewForState,
} from '@features/search/core/discoverView';
import {
  toDiscoverResultsModel,
  type DiscoverResultsModel,
} from '@features/search/core/discoverResults';
import {
  toHistoryEntries,
  toSuggestionRows,
  type HistoryEntry,
  type SuggestionRow,
} from '@features/search/core/searchLists';
import type { DiscoverySearchResponse, SearchHistoryItem } from '@shared/catalog';
import type { DiscoverView, SearchCorrection } from '@features/search/core/discoverView';
import type { ResultsFilter } from '@features/search/view/useResultsFilter';

export interface ResultsSlice {
  view: DiscoverView;
  searchData: DiscoverySearchResponse | undefined;
  model: DiscoverResultsModel | undefined;
  resultsIncomplete: boolean;
  searchError: unknown;
  onRetry: () => void;
  filter: ResultsFilter;
  setFilter: Dispatch<SetStateAction<ResultsFilter>>;
  impression: ImpressionHandlers;
  unreleased: readonly UnreleasedHitModel[];
  correction: SearchCorrection | null;
  onSearchOriginal: () => void;
  onRefresh: () => void;
  isRefreshing: boolean;
  refreshFailed: boolean;
}

export interface PaginationSlice {
  onEndReached: () => void;
  isFetchingNextPage: boolean;
  nextPageFailed: boolean;
  onRetryNextPage: () => void;
}

export interface HistorySlice {
  items: readonly HistoryEntry[];
  failed: boolean;
  clearFailed: boolean;
  onTap: (query: string) => void;
  onRetry: () => void;
  onClear: () => void;
}

export interface DiscoverLogic {
  inputValue: string;
  pending: boolean;
  onChangeText: (text: string) => void;
  onSubmit: () => void;
  onClear: () => void;
  isFocused: boolean;
  setIsFocused: Dispatch<SetStateAction<boolean>>;
  showSuggestions: boolean;
  suggestionItems: readonly SuggestionRow[];
  onSuggestionSelect: (text: string) => void;
  results: ResultsSlice;
  pagination: PaginationSlice;
  history: HistorySlice;
}

interface HistoryParts {
  history: ReturnType<typeof useSearchHistory>;
  clearHistory: ReturnType<typeof useDiscoverClearSearchHistory>;
  onSuggestionSelect: (text: string) => void;
}

type HistoryStatus = Pick<HistorySlice, 'items' | 'failed' | 'clearFailed'>;
type HistoryActions = Pick<HistorySlice, 'onTap' | 'onRetry' | 'onClear'>;

const NO_HISTORY_ITEMS: readonly SearchHistoryItem[] = [];

function historyStatus({ history, clearHistory }: HistoryParts): HistoryStatus {
  return {
    items: toHistoryEntries(history.data?.items ?? NO_HISTORY_ITEMS),
    failed: history.error !== null && history.data === undefined,
    clearFailed: clearHistory.error !== null,
  };
}

function historyActions(parts: HistoryParts): HistoryActions {
  return {
    onTap: (query: string): void => parts.onSuggestionSelect(query),
    onRetry: (): void => parts.history.refetch(),
    onClear: parts.clearHistory.clear,
  };
}

function historySlice(parts: HistoryParts): HistorySlice {
  return { ...historyStatus(parts), ...historyActions(parts) };
}

export function useDiscoverLogic(env: DiscoverEnv): DiscoverLogic {
  const recordSearch = useRecordSearchHistory();
  const search = useDebouncedSearch({
    debounceMs: SEARCH_DEBOUNCE_MS,
    onExplicitCommit: recordSearch,
  });
  const {
    data: searchData,
    isLoading: isSearching,
    isRefreshing,
    error: searchError,
    refetch,
    fetchNextPage,
    hasNextPage,
    isFetchingNextPage,
    isFetchNextPageError,
    refreshFailed,
    isShowingPrevious,
  } = useDiscoverSearch(search.committedQuery);
  const suggestionVisibility = useSuggestionVisibility(search);
  const suggestionDisplay = suggestionVisibility.canShowSuggestions ? 'shown' : 'hidden';
  const suggestions = useAutocompleteSuggestions(search.inputValue, suggestionDisplay);
  const suggestionItems = visibleSuggestions(suggestionDisplay, suggestions.data);
  const unreleased = useUnreleasedSearch(search.committedQuery);
  const history = useSearchHistory();
  const impression = useImpressionLogger(searchData);
  const { filter, setFilter } = useResultsFilter(search.committedQuery);
  const clearHistory = useDiscoverClearSearchHistory();
  const onResultTap = useResultTap(searchData, env);
  const hookState = {
    query: search.committedQuery,
    isLoading: isSearching,
    data: searchData,
    error: searchError,
  };
  const resultsIncomplete = resultsIncompleteForState(hookState);
  const correction = correctionForResponse(searchData);
  const trimmedInput = normalizeQuery(search.inputValue);
  const isSearchPending =
    (isSearchableQuery(trimmedInput) && trimmedInput !== search.committedQuery) ||
    isShowingPrevious;
  useDegradedSearchTelemetry(resultsIncomplete ? searchData : undefined);

  function onRetry(): void {
    refetch();
  }

  return {
    inputValue: search.inputValue,
    pending: isSearchPending,
    onChangeText: suggestionVisibility.onChangeText,
    onSubmit: suggestionVisibility.onSubmit,
    onClear: search.onClear,
    isFocused: suggestionVisibility.isFocused,
    setIsFocused: suggestionVisibility.setIsFocused,
    showSuggestions: suggestionItems.length > 0,
    suggestionItems: toSuggestionRows(suggestionItems),
    onSuggestionSelect: suggestionVisibility.onSuggestionSelect,
    results: {
      view: viewForState(hookState),
      searchData,
      model: searchData === undefined ? undefined : toDiscoverResultsModel(searchData, onResultTap),
      resultsIncomplete,
      searchError,
      onRetry,
      filter,
      setFilter,
      impression,
      unreleased: unreleased.map(toUnreleasedHit),
      correction,
      onSearchOriginal: () => {
        if (correction != null) search.setQuery(correction.original);
      },
      onRefresh: onRetry,
      isRefreshing,
      refreshFailed,
    },
    pagination: {
      onEndReached: () => {
        if (hasNextPage && !isFetchingNextPage && !isFetchNextPageError && !isRefreshing) {
          void fetchNextPage({ cancelRefetch: false });
        }
      },
      isFetchingNextPage,
      nextPageFailed: isFetchNextPageError,
      onRetryNextPage: () => {
        if (!isFetchingNextPage && !isRefreshing) void fetchNextPage({ cancelRefetch: false });
      },
    },
    history: historySlice({
      history,
      clearHistory,
      onSuggestionSelect: suggestionVisibility.onSuggestionSelect,
    }),
  };
}
