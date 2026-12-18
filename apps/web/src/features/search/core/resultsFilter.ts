import type { HitKind } from '@features/search/core/hit';
import type { HitSection } from '@features/search/core/resultPage';
import { strings } from '@generated/strings';

export type ResultsFilter = 'all' | 'track' | 'album' | 'artist' | 'unreleased';

export interface FilterChip {
  readonly value: ResultsFilter;
  readonly label: string;
}

export const RESULT_FILTERS: readonly FilterChip[] = [
  { value: 'all', label: strings.search.filter.all.title },
  { value: 'track', label: strings.library.chip.tracks.title },
  { value: 'album', label: strings.library.chip.albums.title },
  { value: 'artist', label: strings.library.chip.artists.title },
  { value: 'unreleased', label: strings.search.unreleased.title },
];

export const SECTION_PREVIEW_COUNT = 5;

export const UNRELEASED_PREVIEW_COUNT = 3;

export function filterOfKind(kind: HitKind): ResultsFilter | null {
  return kind === 'other' || kind === 'playlist' ? null : kind;
}

export function seeAllOffered(section: HitSection): boolean {
  return (
    filterOfKind(section.kind) !== null &&
    (section.hasMore || section.items.length > SECTION_PREVIEW_COUNT)
  );
}
