import type { ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';
import { AsyncSection, type AsyncSectionProps, useAnnounceChange } from '@shared/ui';
import { BlendedSection } from '@features/search/view/BlendedSection';
import {
  DiscoverFullError,
  DiscoverSkeleton,
  DiscoverZeroResults,
} from '@features/search/view/discover/BodyStates';
import { FilterChips } from '@features/search/view/FilterChips';
import { FilteredResults } from '@features/search/view/FilteredResults';
import { UnreleasedAllHits } from '@features/search/view/unreleased/AllHits';
import { UnreleasedSection } from '@features/search/view/unreleased/Section';
import { IncompleteResultsBanner, RefreshFailedNotice } from '@features/search/view/ResultNotices';
import { RecentSearches } from '@features/search/view/RecentSearches';
import { searchAnnouncement, asyncViewForDiscoverView } from '@features/search/core/discoverView';
import type { ResultsCommonProps } from '@features/search/view/ResultsList';
import type { DiscoveryKind } from '@shared/catalog';
import type { ResultRowModel } from '@features/search/core/resultRow';
import type { ResultSectionModel } from '@features/search/core/discoverResults';
import type { UnreleasedHitModel } from '@features/search/view/unreleasedRows';
import type {
  HistorySlice,
  PaginationSlice,
  ResultsSlice,
} from '@features/search/view/discover/useLogic';

type SlotBuilders = Pick<AsyncSectionProps, 'skeleton' | 'error' | 'empty'>;

type ResultsProps = Omit<
  ResultsSlice,
  'searchData' | 'unreleased' | 'resultsIncomplete' | 'searchError' | 'refreshFailed'
> & {
  unreleased?: readonly UnreleasedHitModel[] | undefined;
  resultsIncomplete?: boolean | undefined;
  searchError?: unknown;
  refreshFailed?: boolean | undefined;
};

type PaginationProps = Pick<PaginationSlice, 'onEndReached' | 'isFetchingNextPage'> &
  Partial<Pick<PaginationSlice, 'nextPageFailed' | 'onRetryNextPage'>>;

type HistoryProps = Pick<HistorySlice, 'items' | 'onTap' | 'onClear'> &
  Partial<Pick<HistorySlice, 'failed' | 'clearFailed' | 'onRetry'>>;

interface DiscoverBodyProps {
  results: ResultsProps;
  pagination: PaginationProps;
  history: HistoryProps;
}

function paginationCommon(pagination: PaginationProps) {
  return {
    onEndReached: pagination.onEndReached,
    isFetchingNextPage: pagination.isFetchingNextPage,
    nextPageFailed: pagination.nextPageFailed,
    onRetryNextPage: pagination.onRetryNextPage,
  };
}

function resultsCommon(results: ResultsProps) {
  return {
    impression: results.impression,
    onRefresh: results.onRefresh,
    isRefreshing: results.isRefreshing,
    correction: results.correction,
    onSearchOriginal: results.onSearchOriginal,
  };
}

function commonFor({ results, pagination }: DiscoverBodyProps): ResultsCommonProps {
  return { ...resultsCommon(results), ...paginationCommon(pagination) };
}

function slotsFor(props: DiscoverBodyProps): SlotBuilders {
  const { results, history } = props;
  return {
    skeleton: () => <DiscoverSkeleton />,
    error: () => <DiscoverFullError error={results.searchError} onRetry={results.onRetry} />,
    empty: () => (
      <RecentSearches
        historyItems={history.items}
        onHistoryTap={history.onTap}
        onClearHistory={history.onClear}
        clearHistoryFailed={history.clearFailed}
        historyFailed={history.failed}
        onRetryHistory={history.onRetry}
      />
    ),
  };
}

const NO_HITS: readonly UnreleasedHitModel[] = [];
const NO_ROWS: readonly ResultRowModel[] = [];
const NO_SECTIONS: readonly ResultSectionModel[] = [];

function hitsOf(props: DiscoverBodyProps): readonly UnreleasedHitModel[] {
  return props.results.unreleased ?? NO_HITS;
}

function BlendedResults(props: DiscoverBodyProps): ReactElement {
  const { model, setFilter } = props.results;
  return (
    <BlendedSection
      footerExtra={<UnreleasedSection hits={hitsOf(props)} />}
      sections={model?.sections ?? NO_SECTIONS}
      topResult={model?.topResult}
      onSeeAll={setFilter}
      common={commonFor(props)}
    />
  );
}

type KindResultsProps = DiscoverBodyProps & { kind: DiscoveryKind };

function KindResults(props: KindResultsProps): ReactElement {
  const items = props.results.model?.rowsByKind[props.kind] ?? NO_ROWS;
  return <FilteredResults kind={props.kind} items={items} common={commonFor(props)} />;
}

function ResultsContent(props: DiscoverBodyProps): ReactElement {
  const { filter } = props.results;
  if (filter === 'all') return <BlendedResults {...props} />;
  if (filter === 'unreleased') return <UnreleasedAllHits hits={hitsOf(props)} />;
  return <KindResults {...props} kind={filter} />;
}

function ResultsBody(props: DiscoverBodyProps): ReactElement {
  const { results } = props;
  return (
    <View testID="discover-results" style={styles.results}>
      <FilterChips
        active={results.filter}
        onSelect={results.setFilter}
        showUnreleased={hitsOf(props).length > 0}
      />
      <IncompleteResultsBanner visible={results.resultsIncomplete} />
      <RefreshFailedNotice visible={results.refreshFailed} />
      <ResultsContent {...props} />
    </View>
  );
}

function ReadyBody(props: DiscoverBodyProps): ReactElement {
  const { results } = props;
  if (results.view !== 'zero-results' || hitsOf(props).length > 0) {
    return <ResultsBody {...props} />;
  }
  return (
    <DiscoverZeroResults
      filter={results.filter}
      onFilterChange={results.setFilter}
      resultsIncomplete={results.resultsIncomplete}
    />
  );
}

export function DiscoverBody(props: DiscoverBodyProps): ReactElement {
  const { view, model, resultsIncomplete } = props.results;
  const count = model?.count ?? 0;
  const completeness = resultsIncomplete === true ? 'incomplete' : 'complete';
  useAnnounceChange(searchAnnouncement(view, count, completeness));
  return (
    <AsyncSection view={asyncViewForDiscoverView(view)} {...slotsFor(props)}>
      <ReadyBody {...props} />
    </AsyncSection>
  );
}

const styles = StyleSheet.create({
  results: { flex: 1 },
});
