import { kindPlural, noneFoundText, seeAllLabel } from '@features/search/core/display';
import type { HitSection, SearchPage } from '@features/search/core/hit';
import { searchResultsOptions, unreleasedSearchOptions } from '@features/search/core/queries';
import type { ResultsFilter } from '@features/search/core/resultsFilter';
import {
  filterOfKind,
  SECTION_PREVIEW_COUNT,
  seeAllOffered,
  UNRELEASED_PREVIEW_COUNT,
} from '@features/search/core/resultsFilter';
import { searchPath } from '@features/search/core/routes';
import {
  announcement,
  completenessOf,
  correctionOf,
  ofKind,
  resultsOf,
  viewOf,
} from '@features/search/core/searchView';
import { FilterChips } from '@features/search/view/FilterChips';
import { HitList } from '@features/search/view/hit/List';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import { UnreleasedList } from '@features/search/view/unreleased/List';
import type { ResultTap } from '@features/search/view/useDiscoverySignals';
import {
  useNextPageEvents,
  useReportDegradedSearch,
  useReportQueryFailure,
  useResultTap,
  useSearchEnd,
} from '@features/search/view/useDiscoverySignals';
import { useImpressions } from '@features/search/view/useImpressions';
import type { RowActions } from '@features/search/view/useRowActions';
import { useRowActions } from '@features/search/view/useRowActions';
import { strings } from '@generated/strings';
import { ActionButton, usePerformAction } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { ActionMessages, failureReason, Loading, RetryNotice } from '@shared/ui';
import { useInfiniteQuery, useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { Link } from 'react-router-dom';

const NO_PAGES: readonly SearchPage[] = [];

interface SectionBlockProps {
  section: HitSection;
  actions: RowActions;
  tap: ResultTap;
  onSeeAll: (filter: ResultsFilter) => void;
}

function SectionBlock({ section, actions, tap, onSeeAll }: SectionBlockProps) {
  const filter = filterOfKind(section.kind);
  const title = kindPlural(section.kind);
  const seeAll = seeAllLabel(section.kind);
  return (
    <section aria-label={title} className="grid gap-2">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 className="section-title">{title}</h2>
        {filter !== null && seeAll !== null && seeAllOffered(section) && (
          <ActionButton
            action="discover.filter.select"
            className="button"
            aria-label={seeAll}
            onAct={() => {
              onSeeAll(filter);
            }}
          >
            {strings.search.seeAll.action}
          </ActionButton>
        )}
      </div>
      <HitList hits={section.items.slice(0, SECTION_PREVIEW_COUNT)} actions={actions} tap={tap} />
    </section>
  );
}

interface UnreleasedBlockProps {
  query: string;
  preview: 'preview' | 'full';
  onSeeAll: (filter: ResultsFilter) => void;
}

function UnreleasedBlock({ query, preview, onSeeAll }: UnreleasedBlockProps) {
  const { search } = useSearchPorts();
  const unreleased = useQuery(unreleasedSearchOptions(search, query));
  useReportQueryFailure(unreleased.error, 'unreleased_search');
  if (unreleased.isError)
    return <p className="muted">{strings.search.unreleased.unavailable.failed}</p>;
  if (unreleased.isPending) return <Loading label={strings.search.unreleased.looking.status} />;
  const hits = unreleased.data;
  if (hits.length === 0) {
    return preview === 'full' ? <p className="muted">{strings.search.unreleased.empty}</p> : null;
  }
  if (preview === 'full') return <UnreleasedList hits={hits} artistName={null} />;
  return (
    <section aria-label={strings.search.unreleased.title} className="grid gap-2">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 className="section-title">{strings.search.unreleased.title}</h2>
        {hits.length > UNRELEASED_PREVIEW_COUNT && (
          <ActionButton
            action="discover.filter.select"
            className="button"
            aria-label={strings.search.unreleased.seeAll.label}
            onAct={() => {
              onSeeAll('unreleased');
            }}
          >
            {strings.search.seeAll.action}
          </ActionButton>
        )}
      </div>
      <UnreleasedList hits={hits.slice(0, UNRELEASED_PREVIEW_COUNT)} artistName={null} />
    </section>
  );
}

interface NextPageState {
  readonly fetching: boolean;
  readonly failed: boolean;
}

function loadMoreLabel({ fetching, failed }: NextPageState): string {
  if (fetching) return strings.search.loadMore.loading.status;
  return failed ? strings.search.loadMore.retry.action : strings.library.loadMore.action;
}

interface ResultsSectionProps {
  query: string;
}

export function ResultsSection({ query }: ResultsSectionProps) {
  const { search } = useSearchPorts();
  const perform = usePerformAction();
  const results = useInfiniteQuery(searchResultsOptions(search, query));
  const [filter, setFilter] = useState<ResultsFilter>('all');
  const pages = results.data?.pages ?? NO_PAGES;
  const scrolled = useNextPageEvents(pages.length, pages[0]?.searchId ?? null);
  const first = pages[0];
  const { actions, failure, notice } = useRowActions(first?.searchId ?? null);
  const impressions = useImpressions(first, query);
  const tap = useResultTap(first);
  useSearchEnd(first?.searchId ?? null);
  const view = viewOf({
    query,
    pending: results.isPending,
    failed: results.isError,
    pages: results.data?.pages,
  });
  useReportQueryFailure(results.error, 'search');
  useReportDegradedSearch(view === 'results' || view === 'empty' ? first : undefined);
  const all = resultsOf(pages);
  const correction = correctionOf(first);
  const kind = filter === 'all' || filter === 'unreleased' ? null : filter;

  if (view === 'error') {
    return (
      <RetryNotice
        text={strings.search.results.search.failed({
          reason: failureReason(failureKindOf(results.error)),
        })}
        onRetry={() => {
          perform('discover.retry');
          void results.refetch();
        }}
      />
    );
  }

  return (
    <div ref={impressions} className="grid gap-4">
      <p aria-live="polite" className="sr-only">
        {announcement(view, all.length, completenessOf(first))}
      </p>
      {view === 'loading' && <Loading label={strings.search.results.loading.status} />}
      {view === 'empty' && <p>{strings.search.results.noMatch.empty({ query })}</p>}
      {correction !== null && (
        <p className="notice">
          {strings.search.results.corrected.status({ query: correction.corrected })}
          <Link to={searchPath(correction.original)}>
            {strings.search.results.original.action({ query: correction.original })}
          </Link>
        </p>
      )}
      {view === 'results' && first?.partial === true && (
        <p role="note" className="muted">
          {strings.search.results.partial.failed}
        </p>
      )}
      {view !== 'loading' && <FilterChips value={filter} onChange={setFilter} />}
      <ActionMessages failure={failure} notice={notice} />
      {view !== 'loading' && filter === 'all' && (
        <>
          {first?.topResult != null && (
            <section aria-label={strings.search.results.top.title} className="grid gap-2">
              <h2 className="section-title">{strings.search.results.top.title}</h2>
              <HitList hits={[first.topResult]} actions={actions} tap={tap} />
            </section>
          )}
          {first !== undefined && first.sections.length === 0 && first.topResult === null && (
            <HitList hits={first.results} actions={actions} tap={tap} />
          )}
          {first?.sections.map((section) => (
            <SectionBlock
              key={section.kind}
              section={section}
              actions={actions}
              tap={tap}
              onSeeAll={setFilter}
            />
          ))}
          <UnreleasedBlock query={query} preview="preview" onSeeAll={setFilter} />
        </>
      )}
      {kind !== null && (
        <section aria-label={kindPlural(kind)} className="grid gap-2">
          {ofKind(all, kind).length === 0 ? (
            <p className="muted">{noneFoundText(kind)}</p>
          ) : (
            <HitList hits={ofKind(all, kind)} actions={actions} tap={tap} />
          )}
          {results.isFetchNextPageError && (
            <p role="alert" className="alert">
              {strings.search.load.failed({ reason: failureReason(failureKindOf(results.error)) })}
            </p>
          )}
          {(results.hasNextPage || results.isFetchNextPageError) && (
            <ActionButton
              action="discover.more.load"
              className="button"
              disabled={results.isFetchingNextPage}
              onAct={() => {
                scrolled.begin();
                void results.fetchNextPage();
              }}
            >
              {loadMoreLabel({
                fetching: results.isFetchingNextPage,
                failed: results.isFetchNextPageError,
              })}
            </ActionButton>
          )}
        </section>
      )}
      {filter === 'unreleased' && (
        <UnreleasedBlock query={query} preview="full" onSeeAll={setFilter} />
      )}
    </div>
  );
}
