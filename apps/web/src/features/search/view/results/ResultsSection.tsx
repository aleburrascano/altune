import { kindPlural, noneFoundText, seeAllLabel } from '@features/search/core/display';
import type { Hit, HitKind } from '@features/search/core/hit';
import { unreleasedSearchOptions } from '@features/search/core/queries';
import type { HitSection, RelatedGroup, SearchPage } from '@features/search/core/resultPage';
import type { ResultsFilter } from '@features/search/core/resultsFilter';
import {
  filterOfKind,
  SECTION_PREVIEW_COUNT,
  seeAllOffered,
  UNRELEASED_PREVIEW_COUNT,
} from '@features/search/core/resultsFilter';
import type { FilteredKind, ProviderNotice, SearchView } from '@features/search/core/searchView';
import {
  announcement,
  completenessOf,
  correctionOf,
  layoutOf,
  resultsOf,
} from '@features/search/core/searchView';
import { FailedActionNotices } from '@features/search/view/FailedActionNotices';
import type { ListShape } from '@features/search/view/hit/List';
import { HitList } from '@features/search/view/hit/List';
import { WatchedRows } from '@features/search/view/hit/WatchedRows';
import { FilterChips } from '@features/search/view/results/FilterChips';
import { RelatedGroups } from '@features/search/view/results/RelatedGroups';
import { TopResult } from '@features/search/view/results/TopResult';
import { useImpressions } from '@features/search/view/results/useImpressions';
import type { NextPage } from '@features/search/view/results/useSearchPages';
import { useSearchPages } from '@features/search/view/results/useSearchPages';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import { UnreleasedList } from '@features/search/view/unreleased/List';
import { UnreleasedUnavailable } from '@features/search/view/unreleased/Unavailable';
import type { ResultTap } from '@features/search/view/useDiscoverySignals';
import {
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
import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';

const NO_GROUPS: readonly RelatedGroup[] = [];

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

interface CorrectionNoticeProps {
  first: SearchPage | undefined;
}

function CorrectionNotice({ first }: CorrectionNoticeProps) {
  const correction = correctionOf(first);
  if (correction === null) return null;
  return (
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
  );
}

interface ProviderNoticeBlockProps {
  notice: ProviderNotice;
}

function ProviderNoticeBlock({ notice }: ProviderNoticeBlockProps) {
  return (
    <div role="note" className="notice">
      {notice.partial && <p>{strings.search.results.partial.failed}</p>}
      {notice.notes.length > 0 && (
        <ul>
          {notice.notes.map((note) => (
            <li key={note}>{note}</li>
          ))}
        </ul>
      )}
    </div>
  );
}

interface OverviewProps {
  query: string;
  first: SearchPage | undefined;
  plainList: boolean;
  actions: RowActions;
  tap: ResultTap;
  onSeeAll: (filter: ResultsFilter) => void;
}

function Overview({ query, first, plainList, actions, tap, onSeeAll }: OverviewProps) {
  return (
    <>
      {first?.topResult != null && <TopResult hit={first.topResult} actions={actions} tap={tap} />}
      {plainList && first !== undefined && (
        <HitList hits={first.results} actions={actions} tap={tap} />
      )}
      {first?.sections.map((section) => (
        <SectionBlock
          key={section.kind}
          section={section}
          actions={actions}
          tap={tap}
          onSeeAll={onSeeAll}
        />
      ))}
      <RelatedGroups groups={first?.related ?? NO_GROUPS} actions={actions} />
      <UnreleasedBlock query={query} preview="preview" onSeeAll={onSeeAll} />
    </>
  );
}

interface KindResultsProps {
  kind: FilteredKind;
  hits: readonly Hit[];
  next: NextPage;
  actions: RowActions;
  tap: ResultTap;
}

function KindResults({ kind, hits, next, actions, tap }: KindResultsProps) {
  return (
    <section aria-label={kindPlural(kind)} className="section">
      {hits.length === 0 ? (
        <div className="empty">
          <p>{noneFoundText(kind)}</p>
        </div>
      ) : (
        <HitList hits={hits} actions={actions} tap={tap} shape={shapeOfKind(kind, 'cards')} />
      )}
      {next.failure !== null && (
        <p role="alert" className="notice alert">
          {next.failure}
        </p>
      )}
      {next.offered && (
        <div className="sx-more">
          <ActionButton
            action="discover.more.load"
            className="btn"
            disabled={next.fetching}
            onAct={next.load}
          >
            {next.label}
          </ActionButton>
        </div>
      )}
    </section>
  );
}

interface ResultsStatusProps {
  query: string;
  view: SearchView;
  pages: readonly SearchPage[];
  announceVisibly: boolean;
}

function ResultsStatus({ query, view, pages, announceVisibly }: ResultsStatusProps) {
  const first = pages[0];
  return (
    <>
      <p aria-live="polite" className={announceVisibly ? 'caption num' : 'sr-only'}>
        {announcement(view, first?.total ?? resultsOf(pages).length, completenessOf(first))}
      </p>
      {view === 'loading' && <Loading label={strings.search.results.loading.status} />}
      {view === 'empty' && (
        <div className="empty">
          <p>{strings.search.results.noMatch.empty({ query })}</p>
        </div>
      )}
    </>
  );
}

interface ResultsSectionProps {
  query: string;
}

export function ResultsSection({ query }: ResultsSectionProps) {
  const { pages, first, view, error, retry, next } = useSearchPages(query);
  const [filter, setFilter] = useState<ResultsFilter>('all');
  const searchId = first?.searchId ?? null;
  const { actions, failed, notice } = useRowActions(searchId);
  const impressions = useImpressions(first, query);
  const tap = useResultTap(first);
  useSearchEnd(searchId);
  const layout = layoutOf(view, filter, pages);

  if (view === 'error') {
    return (
      <RetryNotice
        text={strings.search.results.search.failed({
          reason: failureReason(failureKindOf(error)),
        })}
        action="discover.retry"
        error={error}
        onRetry={retry}
      />
    );
  }

  return (
    <WatchedRows watch={impressions}>
      <div className="sx-results">
        <ResultsStatus
          query={query}
          view={view}
          pages={pages}
          announceVisibly={layout.announceVisibly}
        />
        <CorrectionNotice first={first} />
        {layout.providerNotice !== null && <ProviderNoticeBlock notice={layout.providerNotice} />}
        {layout.chips && <FilterChips value={filter} onChange={setFilter} />}
        <ActionMessages failure={null} notice={notice} />
        <FailedActionNotices failed={failed} />
        {layout.overview && (
          <Overview
            query={query}
            first={first}
            plainList={layout.plainList}
            actions={actions}
            tap={tap}
            onSeeAll={setFilter}
          />
        )}
        {layout.kind !== null && (
          <KindResults
            kind={layout.kind}
            hits={layout.ofKind}
            next={next}
            actions={actions}
            tap={tap}
          />
        )}
        {layout.unreleasedFull && (
          <UnreleasedBlock query={query} preview="full" onSeeAll={setFilter} />
        )}
      </div>
    </WatchedRows>
  );
}
