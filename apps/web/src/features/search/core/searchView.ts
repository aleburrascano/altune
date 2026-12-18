import type { Hit, HitKind } from '@features/search/core/hit';
import { providerNote } from '@features/search/core/providers';
import type { SearchPage } from '@features/search/core/resultPage';
import type { ResultsFilter } from '@features/search/core/resultsFilter';
import { isSearchableQuery } from '@features/search/core/searchQuery';
import { strings } from '@generated/strings';

export type SearchView = 'idle' | 'loading' | 'error' | 'empty' | 'results';

export interface ViewInput {
  readonly query: string;
  readonly pending: boolean;
  readonly failed: boolean;
  readonly pages: readonly SearchPage[] | undefined;
}

export function viewOf({ query, pending, failed, pages }: ViewInput): SearchView {
  if (!isSearchableQuery(query)) return 'idle';
  if (pages === undefined) return failed ? 'error' : 'loading';
  if (pending && pages.length === 0) return 'loading';
  return pages.some((page) => page.results.length > 0) ? 'results' : 'empty';
}

export interface Correction {
  readonly corrected: string;
  readonly original: string;
}

export function correctionOf(page: SearchPage | undefined): Correction | null {
  const corrected = page?.correctedQuery ?? null;
  const original = page?.originalQuery ?? null;
  if (corrected === null || corrected === '' || original === null || original === '') return null;
  return { corrected, original };
}

export function resultsOf(pages: readonly SearchPage[]): readonly Hit[] {
  return pages.flatMap((page) => page.results);
}

export function ofKind(hits: readonly Hit[], kind: HitKind): readonly Hit[] {
  return hits.filter((hit) => hit.kind === kind);
}

export function providerNotes(page: SearchPage | undefined): readonly string[] {
  if (page === undefined) return NO_NOTES;
  return page.providers.map(providerNote).filter((note) => note !== null);
}

const NO_NOTES: readonly string[] = [];

export type Completeness = 'complete' | 'incomplete';

export function completenessOf(page: SearchPage | undefined): Completeness {
  return page?.partial === true ? 'incomplete' : 'complete';
}

export function announcement(view: SearchView, count: number, completeness: Completeness): string {
  switch (view) {
    case 'idle':
    case 'loading':
      return '';
    case 'error':
      return strings.search.results.announcement.failed;
    case 'empty':
      return strings.search.results.none.status;
    case 'results':
      return completeness === 'incomplete'
        ? strings.search.results.partial.count({ count })
        : strings.search.results.count({ count });
  }
}

export type FilteredKind = Exclude<ResultsFilter, 'all' | 'unreleased'>;

export interface ProviderNotice {
  readonly partial: boolean;
  readonly notes: readonly string[];
}

export interface ResultsLayout {
  readonly announceVisibly: boolean;
  readonly chips: boolean;
  readonly overview: boolean;
  readonly plainList: boolean;
  readonly kind: FilteredKind | null;
  readonly ofKind: readonly Hit[];
  readonly unreleasedFull: boolean;
  readonly providerNotice: ProviderNotice | null;
}

const NO_HITS: readonly Hit[] = [];

function providerNoticeOf(view: SearchView, first: SearchPage | undefined): ProviderNotice | null {
  const partial = first?.partial === true;
  const notes = providerNotes(first);
  return view === 'results' && (partial || notes.length > 0) ? { partial, notes } : null;
}

function kindOfFilter(filter: ResultsFilter): FilteredKind | null {
  return filter === 'all' || filter === 'unreleased' ? null : filter;
}

export function layoutOf(
  view: SearchView,
  filter: ResultsFilter,
  pages: readonly SearchPage[],
): ResultsLayout {
  const first = pages[0];
  const kind = kindOfFilter(filter);
  const overview = view !== 'loading' && filter === 'all';
  return {
    announceVisibly: view === 'results' && filter === 'all',
    chips: view !== 'loading',
    overview,
    plainList:
      overview && first !== undefined && first.sections.length === 0 && first.topResult === null,
    kind,
    ofKind: kind === null ? NO_HITS : ofKind(resultsOf(pages), kind),
    unreleasedFull: filter === 'unreleased',
    providerNotice: providerNoticeOf(view, first),
  };
}
