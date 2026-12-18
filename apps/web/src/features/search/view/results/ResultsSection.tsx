import { kindPlural, noneFoundText, seeAllLabel } from '@features/search/core/display';
import type { Hit, HitKind } from '@features/search/core/hit';
import { searchResultsOptions, unreleasedSearchOptions } from '@features/search/core/queries';
import type { HitSection, RelatedGroup, SearchPage } from '@features/search/core/resultPage';
import type { ResultsFilter } from '@features/search/core/resultsFilter';
import {
  filterOfKind,
  SECTION_PREVIEW_COUNT,
  seeAllOffered,
  UNRELEASED_PREVIEW_COUNT,
} from '@features/search/core/resultsFilter';
import {
  announcement,
  completenessOf,
  correctionOf,
  ofKind,
  providerNotes,
  resultsOf,
  viewOf,
} from '@features/search/core/searchView';
import { FailedActionNotices } from '@features/search/view/FailedActionNotices';
import type { ListShape } from '@features/search/view/hit/List';
import { HitList } from '@features/search/view/hit/List';
import { FilterChips } from '@features/search/view/results/FilterChips';
import { RelatedGroups } from '@features/search/view/results/RelatedGroups';
import { TopResult } from '@features/search/view/results/TopResult';
import { useImpressions } from '@features/search/view/results/useImpressions';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import { UnreleasedList } from '@features/search/view/unreleased/List';
import { UnreleasedUnavailable } from '@features/search/view/unreleased/Unavailable';
import type { ResultTap } from '@features/search/view/useDiscoverySignals';
import {
  useNextPageEvents,
  useReportDegradedSearch,
  useReportQueryFailure,
  useResultTap,
  useSearchEnd,
} from '@features/search/view/useDiscoverySignals';
import type { RowActions } from '@features/search/view/useRowActions';
import { useRowActions } from '@features/search/view/useRowActions';
import { strings } from '@generated/strings';
import { ActionButton, ActionLink } from '@shared/actions';
import { failureKindOf } from '@shared/failure';
import { searchPath } from '@shared/routes';
import { ActionMessages, failureReason, Loading, RetryNotice } from '@shared/ui';
import { useInfiniteQuery, useQuery } from '@tanstack/react-query';
import { useState } from 'react';

const NO_PAGES: readonly SearchPage[] = [];
const NO_GROUPS: readonly RelatedGroup[] = [];
const NO_HITS: readonly Hit[] = [];

interface SectionBlockProps {
  section: HitSection;
  actions: RowActions;
  tap: ResultTap;
  onSeeAll: (filter: ResultsFilter) => void;
}

function shapeOfKind(kind: HitKind, grid: ListShape): ListShape {
  return kind === 'album' || kind === 'artist' ? grid : 'rows';
}

function SectionBlock({ section, actions, tap, onSeeAll }: SectionBlockProps) {
  const filter = filterOfKind(section.kind);
  const title = kindPlural(section.kind);
  const seeAll = seeAllLabel(section.kind);
  return (
    <section aria-label={title} className="section">
      <div className="section-head">
        <h2 className="section-title">{title}</h2>
        {filter !== null && seeAll !== null && seeAllOffered(section) && (
          <ActionButton
            action="discover.filter.select"
            className="link"
            aria-label={seeAll}
            onAct={() => {
              onSeeAll(filter);
            }}
          >
            {strings.search.seeAll.action}
          </ActionButton>
        )}
      </div>
      <HitList
        hits={section.items.slice(0, SECTION_PREVIEW_COUNT)}
        actions={actions}
        tap={tap}
        shape={shapeOfKind(section.kind, 'rail')}
      />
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
  if (unreleased.isError) {
    return (
      <UnreleasedUnavailable
        error={unreleased.error}
        action="discover.retry"
        onRetry={() => {
          void unreleased.refetch();
        }}
      />
    );
  }
  if (unreleased.isPending) return <Loading label={strings.search.unreleased.looking.status} />;
  const hits = unreleased.data;
  if (hits.length === 0) {
    return preview === 'full' ? (
      <div className="empty">
        <p>{strings.search.unreleased.empty}</p>
      </div>
    ) : null;
  }
  if (preview === 'full') return <UnreleasedList hits={hits} artistName={null} titleLevel="h2" />;
  return (
    <section aria-label={strings.search.unreleased.title} className="section">
      <div className="section-head">
        <h2 className="section-title">{strings.search.unreleased.title}</h2>
        {hits.length > UNRELEASED_PREVIEW_COUNT && (
          <ActionButton
            action="discover.filter.select"
            className="link"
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
  const results = useInfiniteQuery(searchResultsOptions(search, query));
  const [filter, setFilter] = useState<ResultsFilter>('all');
  const pages = results.data?.pages ?? NO_PAGES;
  const scrolled = useNextPageEvents(pages.length, pages[0]?.searchId ?? null);
  const first = pages[0];
  const { actions, failed, notice } = useRowActions(first?.searchId ?? null);
  const impressions = useImpressions(first, query, filter);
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
  const notes = providerNotes(first);
  const kind = filter === 'all' || filter === 'unreleased' ? null : filter;
  const ofFilter = kind === null ? NO_HITS : ofKind(all, kind);

  if (view === 'error') {
    return (
      <RetryNotice
        text={strings.search.results.search.failed({
          reason: failureReason(failureKindOf(results.error)),
        })}
        action="discover.retry"
        error={results.error}
        onRetry={() => {
          void results.refetch();
        }}
      />
    );
  }

  return (
    <div ref={impressions} className="sx-results">
      <p
        aria-live="polite"
        className={view === 'results' && filter === 'all' ? 'caption num' : 'sr-only'}
      >
        {announcement(view, first?.total ?? all.length, completenessOf(first))}
      </p>
      {view === 'loading' && <Loading label={strings.search.results.loading.status} />}
      {view === 'empty' && (
        <div className="empty">
          <p>{strings.search.results.noMatch.empty({ query })}</p>
        </div>
      )}
      {correction !== null && (
        <p className="notice">
          {strings.search.results.corrected.status({ query: correction.corrected })}
          <ActionLink
            action="discover.original.search"
            to={searchPath(correction.original)}
            className="link"
          >
            {strings.search.results.original.action({ query: correction.original })}
          </ActionLink>
        </p>
      )}
      {view === 'results' && (first?.partial === true || notes.length > 0) && (
        <div role="note" className="notice">
          {first?.partial === true && <p>{strings.search.results.partial.failed}</p>}
          {notes.length > 0 && (
            <ul>
              {notes.map((note) => (
                <li key={note}>{note}</li>
              ))}
            </ul>
          )}
        </div>
      )}
      {view !== 'loading' && <FilterChips value={filter} onChange={setFilter} />}
      <ActionMessages failure={null} notice={notice} />
      <FailedActionNotices failed={failed} />
      {view !== 'loading' && filter === 'all' && (
        <>
          {first?.topResult != null && (
            <TopResult hit={first.topResult} actions={actions} tap={tap} />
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
          <RelatedGroups groups={first?.related ?? NO_GROUPS} actions={actions} />
          <UnreleasedBlock query={query} preview="preview" onSeeAll={setFilter} />
        </>
      )}
      {kind !== null && (
        <section aria-label={kindPlural(kind)} className="section">
          {ofFilter.length === 0 ? (
            <div className="empty">
              <p>{noneFoundText(kind)}</p>
            </div>
          ) : (
            <HitList
              hits={ofFilter}
              actions={actions}
              tap={tap}
              shape={shapeOfKind(kind, 'cards')}
            />
          )}
          {results.isFetchNextPageError && (
            <p role="alert" className="notice alert">
              {strings.search.load.failed({ reason: failureReason(failureKindOf(results.error)) })}
            </p>
          )}
          {(results.hasNextPage || results.isFetchNextPageError) && (
            <div className="sx-more">
              <ActionButton
                action="discover.more.load"
                className="btn"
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
            </div>
          )}
        </section>
      )}
      {filter === 'unreleased' && (
        <UnreleasedBlock query={query} preview="full" onSeeAll={setFilter} />
      )}
    </div>
  );
}
