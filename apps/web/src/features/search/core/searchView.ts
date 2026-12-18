import type { Hit, HitKind } from '@features/search/core/hit';
import { providerNote } from '@features/search/core/providers';
import type { SearchPage } from '@features/search/core/resultPage';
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
